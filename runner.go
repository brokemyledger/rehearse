package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type capped struct {
	buf       bytes.Buffer
	truncated bool
}

func (b *capped) Write(p []byte) (int, error) {
	n := len(p)
	take := min(n, 65536-b.buf.Len())
	b.truncated = b.truncated || take < n
	b.buf.Write(p[:take])
	return n, nil
}
func command(ctx context.Context, args []string, placeholder, value string) (string, error) {
	argv := make([]string, len(args))
	for i, arg := range args {
		argv[i] = strings.ReplaceAll(arg, placeholder, value)
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Env = []string{}
	for _, v := range os.Environ() {
		name, _, _ := strings.Cut(v, "=")
		switch {
		case name == "ROBLOX_UNIVERSE_ID" || name == "ROBLOX_PLACE_ID" || name == "ROBLOX_API_KEY" ||
			name == "OP_SERVICE_ACCOUNT_TOKEN" || name == "OP_CONNECT_TOKEN" || name == "OP_CONNECT_HOST" ||
			name == "GITHUB_TOKEN" || name == "GH_TOKEN" ||
			strings.HasPrefix(name, "OP_SESSION_"):
			continue
		}
		cmd.Env = append(cmd.Env, v)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	var output capped
	cmd.Stdout = &output
	cmd.Stderr = &output
	e := cmd.Run()
	if ctx.Err() != nil {
		e = ctx.Err()
	}
	return strings.TrimRight(output.buf.String(), "\r\n"), e
}
func (a *app) seconds(s suite) int {
	if a.timeout != 0 {
		return a.timeout
	}
	if s.Timeout != 0 {
		return s.Timeout
	}
	return 90
}
func deadline(ctx context.Context, seconds int) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
}
func (a *app) build(ctx context.Context, c config) ([]byte, error) {
	path := c.Build.Place
	if path == "" {
		dir, e := os.MkdirTemp("", "rehearse-")
		if e != nil {
			return nil, e
		}
		defer os.RemoveAll(dir)
		path = filepath.Join(dir, "test.rbxl")
		log, e := command(ctx, c.Build.Command, "{output}", path)
		if e != nil {
			return nil, fmt.Errorf("build: %w\n%s", e, log)
		}
		if a.verbose {
			a.note("OK", log)
		}
	}
	data, e := os.ReadFile(path)
	if e == nil && len(data) == 0 {
		e = errors.New("empty place file")
	}
	return data, e
}
func (a *app) execute(ctx context.Context, c config) (code int, err error) {
	r := cloud{place: c.Roblox.Place, universe: c.Roblox.Universe, runID: rand.Text(), interval: time.Second, client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	defer func() {
		if r.server != "" {
			clean, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			e := r.stop(clean)
			ok := e == nil
			a.Stopped = &ok
			if ok {
				a.note("OK", "Stopped Team Test")
			} else {
				code = 4
				err = errors.Join(err, fmt.Errorf("could not stop %s: %w", r.server, e))
			}
		}
		for i, t := range a.Tests {
			switch t.Status {
			case "passed":
				a.Summary.Passed++
			case "failed":
				a.Summary.Failed++
			default:
				a.Tests[i].Status = "skipped"
				a.Summary.Skipped++
			}
		}
		if !a.json {
			fmt.Printf("%d passed, %d failed, %d skipped\n", a.Summary.Passed, a.Summary.Failed, a.Summary.Skipped)
		}
	}()
	for i := range a.Tests {
		t := &a.Tests[i]
		s := c.settings(t.Environment)
		if ctx.Err() != nil {
			return 130, ctx.Err()
		}
		if t.Environment != "local" && r.revision == 0 {
			if e := c.validateRemote(); e != nil {
				return 2, e
			}
			if e := a.resolveCredentials(ctx, c); e != nil {
				return 3, e
			}
			r.key = a.key
			op, cancel := deadline(ctx, a.seconds(suite{}))
			data, e := a.build(op, c)
			cancel()
			if e != nil {
				return 3, e
			}
			a.note("OK", "Built or loaded test place")
			op, cancel = deadline(ctx, a.seconds(suite{}))
			e = r.save(op, data)
			cancel()
			if e != nil {
				return 4, e
			}
			a.Revision = r.revision
			a.note("OK", fmt.Sprintf("Saved unpublished revision %d", r.revision))
		}
		if t.Environment == "server" && r.server == "" {
			op, cancel := deadline(ctx, a.seconds(s))
			e := r.start(op)
			cancel()
			if e != nil {
				return 4, e
			}
			a.note("OK", "Started Team Test")
		}
		a.note("RUN", t.File)
		start := time.Now()

		var e error
		var log string
		failureCode := 1
		if t.Environment == "local" {
			test, cancel := deadline(ctx, a.seconds(s))
			log, e = command(test, s.Command, "{file}", t.File)
			cancel()
			var exit *exec.ExitError
			if e != nil && !errors.As(e, &exit) && !errors.Is(e, context.DeadlineExceeded) {
				failureCode = 3
			}
		} else {
			var source []byte
			source, e = os.ReadFile(t.File)
			if e == nil {
				e = r.test(ctx, string(source), a.seconds(s), a.verbose, &log)
			}
			if e != nil && !errors.Is(e, testFailure) {
				failureCode = 4
			}
		}
		if errors.Is(e, context.DeadlineExceeded) {
			e = fmt.Errorf("%s test timed out after %ds", t.Environment, a.seconds(s))
		}
		t.Duration = time.Since(start).Milliseconds()
		if a.verbose || e != nil {
			t.Log = log
			if log != "" && !a.json {
				if e != nil {
					fmt.Fprintln(os.Stderr, log)
				} else {
					fmt.Println(log)
				}
			}
		}
		if e != nil {
			t.Error = e.Error()
			t.Status = "failed"
			a.note("FAIL", t.File+": "+t.Error)
			if !a.keep || failureCode != 1 {
				return failureCode, fmt.Errorf("%s: %w", t.File, e)
			}
		} else {
			t.Status = "passed"
			a.note("PASS", fmt.Sprintf("%s (%dms)", t.File, t.Duration))
		}
	}
	for _, t := range a.Tests {
		if t.Status == "failed" {
			return 1, testFailure
		}
	}
	return 0, nil
}
