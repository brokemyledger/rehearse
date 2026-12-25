package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unicode"
)

var errMissingKey = errors.New("missing ROBLOX_API_KEY; run rehearse auth")
var errMissingOP = errors.New(`1Password CLI ("op") not found on PATH; install it from https://developer.1password.com/docs/cli/get-started/ or set ROBLOX_API_KEY`)

var opErrorPrefix = regexp.MustCompile(`^\[ERROR\]\s+(?:\d{4}/\d{2}/\d{2}\s+\d{2}:\d{2}:\d{2}\s+)?`)

func validateKey(key string) error {
	for _, r := range key {
		if r < 33 || r > 126 {
			return errors.New("invalid API key")
		}
	}
	return nil
}

func isTTY(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func opRead(ctx context.Context, reference string, allowInteractive bool) (string, error) {
	if _, err := exec.LookPath("op"); err != nil {
		return "", errMissingOP
	}
	cmd := exec.CommandContext(ctx, "op", "read", "--no-newline", "--", reference)
	interactive := allowInteractive && isTTY(os.Stdin) && isTTY(os.Stderr) &&
		strings.TrimSpace(os.Getenv("OP_SERVICE_ACCOUNT_TOKEN")) == "" &&
		strings.TrimSpace(os.Getenv("OP_CONNECT_TOKEN")) == ""
	if interactive {
		cmd.Stdin = os.Stdin
		// Send SIGINT first so op can restore terminal echo before WaitDelay escalates to SIGKILL.
		cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	} else {
		// Detach from /dev/tty so non-interactive runs fail fast instead of hanging on CLI prompts.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	}
	cmd.WaitDelay = time.Second
	var stdout, stderr capped
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if errors.Is(ctx.Err(), context.Canceled) {
		return "", ctx.Err()
	}
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", errors.New(`1Password credential retrieval timed out; approve the 1Password prompt, run "op signin", or set OP_SERVICE_ACCOUNT_TOKEN`)
		}
		return "", classifyOPError(reference, stderr.buf.String(), err)
	}
	if stdout.truncated {
		return "", fmt.Errorf("invalid API key from 1Password secret %q", reference)
	}
	key := strings.TrimSpace(stdout.buf.String())
	if key == "" {
		return "", fmt.Errorf("1Password secret %q is empty; check [auth] reference or set ROBLOX_API_KEY", reference)
	}
	if validateKey(key) != nil {
		return "", fmt.Errorf("invalid API key from 1Password secret %q", reference)
	}
	return key, nil
}

func classifyOPError(reference, stderr string, err error) error {
	clean := strings.ToValidUTF8(stderr, "")
	detail := opErrorDetail(clean)
	detailLower := strings.ToLower(detail)
	cleanLower := strings.ToLower(clean)
	switch {
	case containsAny(detailLower, "isn't a vault", "isn't an item", "isn't a section", "isn't a field", "could not find", "not found", "does not have", "more than one", "ambiguous", "permission", "forbidden", "access denied"):
		if detail != "" {
			return fmt.Errorf("1Password secret %q is inaccessible: %s; check [auth] reference and vault permissions", reference, detail)
		}
		return fmt.Errorf("1Password secret %q is inaccessible; check [auth] reference and vault permissions", reference)
	case containsAny(detailLower, "multiple accounts", "specify the account", "--account", "more than one account"):
		return errors.New("1Password authentication failed: multiple accounts configured; set OP_ACCOUNT to select one or set ROBLOX_API_KEY")
	case containsAny(detailLower, "decodesacredentials", "service account token", "op_service_account_token", "op_connect_token", "invalid token"):
		return errors.New("1Password authentication failed: invalid service account or Connect token; check OP_SERVICE_ACCOUNT_TOKEN or set ROBLOX_API_KEY")
	case strings.Contains(cleanLower, "no accounts configured") || containsAny(detailLower, "not signed in", "not currently signed in", "sign in", "signin", "session expired", "unauthorized", "authentication", "biometric", "cannot connect to 1password", "1password app", "account is locked", "error initializing client"):
		return errors.New(`1Password authentication failed; unlock the 1Password app, run "op signin", set OP_SERVICE_ACCOUNT_TOKEN, or set ROBLOX_API_KEY`)
	default:
		if detail != "" {
			return fmt.Errorf("1Password CLI failed for %q: %s", reference, detail)
		}
		return fmt.Errorf("1Password CLI failed for %q: %w", reference, err)
	}
}

func opErrorDetail(stderr string) string {
	var picked string
	for line := range strings.SplitSeq(stderr, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[ERROR]") {
			picked = line
		} else if picked == "" {
			picked = line
		}
	}
	if picked == "" {
		return ""
	}
	picked = opErrorPrefix.ReplaceAllString(picked, "")
	if idx := strings.Index(picked, "': "); strings.HasPrefix(picked, "could not read secret '") && idx != -1 {
		picked = picked[idx+3:]
	}
	picked = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, picked)
	picked = strings.TrimSpace(picked)
	if len(picked) > 240 {
		picked = strings.ToValidUTF8(picked[:240], "") + "..."
	}
	return picked
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
