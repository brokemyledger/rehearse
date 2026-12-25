package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func installFakeOP(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "op")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func TestAuthConfigValidation(t *testing.T) {
	valid := []string{
		"",
		"[auth]\n",
		"[auth]\nprovider = \"1password\"\nreference = \"op://Vault/Item/credential\"\n",
		"[auth]\nprovider = \"1password\"\nreference = \"op://Team Vault/Roblox Test/API Keys/api key\"\n",
		"[auth]\nprovider = \"1password\"\nreference = \"op://vault_1/item-2/field.3\"\n",
	}
	for _, content := range valid {
		t.Run("valid", func(t *testing.T) {
			t.Chdir(t.TempDir())
			put(t, "rehearse.toml", content)
			if _, err := load(""); err != nil {
				t.Fatalf("unexpected error for %q: %v", content, err)
			}
		})
	}

	invalid := []struct {
		name, content, want string
	}{
		{"unknown key", "[auth]\nprovider = \"1password\"\nreference = \"op://V/I/f\"\naccount = \"x\"\n", "auth.account"},
		{"missing provider", "[auth]\nreference = \"op://Vault/Item/credential\"\n", "provider"},
		{"unsupported provider", "[auth]\nprovider = \"aws\"\nreference = \"op://Vault/Item/credential\"\n", "unsupported [auth] provider"},
		{"missing reference", "[auth]\nprovider = \"1password\"\n", "set [auth] reference"},
		{"missing scheme", "[auth]\nprovider = \"1password\"\nreference = \"Vault/Item/credential\"\n", "invalid [auth] reference"},
		{"flag injection", "[auth]\nprovider = \"1password\"\nreference = \"--out-file=/tmp/leak\"\n", "invalid [auth] reference"},
		{"too few segments", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault/Item\"\n", "invalid [auth] reference"},
		{"too many segments", "[auth]\nprovider = \"1password\"\nreference = \"op://V/I/S/F/Extra\"\n", "invalid [auth] reference"},
		{"empty segment", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault//credential\"\n", "invalid [auth] reference"},
		{"whitespace segment", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault/ /credential\"\n", "invalid [auth] reference"},
		{"leading space", "[auth]\nprovider = \"1password\"\nreference = \" op://Vault/Item/credential\"\n", "invalid [auth] reference"},
		{"query param", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault/Item/credential?attribute=otp\"\n", "invalid [auth] reference"},
		{"fragment", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault/Item/credential#x\"\n", "invalid [auth] reference"},
		{"control char", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault/Item/cred\\n\"\n", "invalid [auth] reference"},
		{"c1 control char", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault/Item/cred\u009b\"\n", "invalid [auth] reference"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			put(t, "rehearse.toml", tc.content)
			_, err := load("")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestResolveCredentialsPrecedence(t *testing.T) {
	c := config{Auth: authConfig{Provider: "1password", Reference: "op://Team Vault/Roblox Test/credential"}}

	t.Run("env key overrides 1password", func(t *testing.T) {
		sentinel := filepath.Join(t.TempDir(), "called")
		installFakeOP(t, "touch "+sentinel+"\nprintf op-key")
		t.Setenv("ROBLOX_API_KEY", "explicit-env-key")
		var a app
		if err := a.resolveCredentials(t.Context(), c); err != nil {
			t.Fatal(err)
		}
		if a.key != "explicit-env-key" {
			t.Fatalf("got key %q", a.key)
		}
		if exists(sentinel) {
			t.Fatal("op was invoked despite explicit ROBLOX_API_KEY")
		}
	})

	t.Run("env-file key overrides 1password", func(t *testing.T) {
		t.Chdir(t.TempDir())
		sentinel := filepath.Join(t.TempDir(), "called")
		installFakeOP(t, "touch "+sentinel+"\nprintf op-key")
		t.Setenv("ROBLOX_API_KEY", "shell-key")
		put(t, "private.env", "ROBLOX_API_KEY=env-file-key\n")
		a := app{options: options{env: "private.env"}}
		if err := a.resolveCredentials(t.Context(), c); err != nil {
			t.Fatal(err)
		}
		if a.key != "env-file-key" {
			t.Fatalf("got key %q", a.key)
		}
		if exists(sentinel) {
			t.Fatal("op was invoked despite --env-file ROBLOX_API_KEY")
		}
	})

	t.Run("env-file without key uses 1password without falling back to shell", func(t *testing.T) {
		t.Chdir(t.TempDir())
		installFakeOP(t, "printf op-secret-key")
		t.Setenv("ROBLOX_API_KEY", "shell-key")
		put(t, "ids.env", "ROBLOX_UNIVERSE_ID=11\nROBLOX_PLACE_ID=22\n")
		a := app{options: options{env: "ids.env", json: true}}
		if err := a.resolveCredentials(t.Context(), c); err != nil {
			t.Fatal(err)
		}
		if a.key != "op-secret-key" {
			t.Fatalf("got key %q", a.key)
		}
		// Without [auth], --env-file without key must still fail instead of using shell env.
		a2 := app{options: options{env: "ids.env"}}
		if err := a2.resolveCredentials(t.Context(), config{}); !errors.Is(err, errMissingKey) {
			t.Fatalf("expected missing key error, got %v", err)
		}
	})

	t.Run("invalid explicit key does not fall back to 1password", func(t *testing.T) {
		sentinel := filepath.Join(t.TempDir(), "called")
		installFakeOP(t, "touch "+sentinel+"\nprintf op-key")
		t.Setenv("ROBLOX_API_KEY", "bad key with spaces")
		var a app
		if err := a.resolveCredentials(t.Context(), c); err == nil || !strings.Contains(err.Error(), "invalid API key") {
			t.Fatalf("expected invalid API key, got %v", err)
		}
		if exists(sentinel) {
			t.Fatal("op was invoked despite invalid explicit key")
		}
	})

	t.Run("op read receives exact arguments and preserves op env", func(t *testing.T) {
		argsFile := filepath.Join(t.TempDir(), "args")
		envFile := filepath.Join(t.TempDir(), "env")
		installFakeOP(t, `printf '%s\n' "$@" > "`+argsFile+`"
printf '%s|%s' "$OP_SERVICE_ACCOUNT_TOKEN" "$OP_ACCOUNT" > "`+envFile+`"
printf 'resolved-key'`)
		t.Setenv("ROBLOX_API_KEY", "")
		t.Setenv("OP_SERVICE_ACCOUNT_TOKEN", "ops_test_token")
		t.Setenv("OP_ACCOUNT", "my.1password.com")
		a := app{options: options{json: true}}
		if err := a.resolveCredentials(t.Context(), c); err != nil {
			t.Fatal(err)
		}
		if a.key != "resolved-key" {
			t.Fatalf("got key %q", a.key)
		}
		argsBytes, err := os.ReadFile(argsFile)
		if err != nil {
			t.Fatal(err)
		}
		wantArgs := "read\n--no-newline\n--\nop://Team Vault/Roblox Test/credential\n"
		if string(argsBytes) != wantArgs {
			t.Fatalf("got args %q, want %q", string(argsBytes), wantArgs)
		}
		envBytes, err := os.ReadFile(envFile)
		if err != nil {
			t.Fatal(err)
		}
		if string(envBytes) != "ops_test_token|my.1password.com" {
			t.Fatalf("got env %q", string(envBytes))
		}
	})
}

func TestOPReadErrors(t *testing.T) {
	ref := "op://Vault/Item/credential"

	t.Run("missing op CLI", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		_, err := opRead(t.Context(), ref, false)
		if !errors.Is(err, errMissingOP) {
			t.Fatalf("got %v, want errMissingOP", err)
		}
	})

	cases := []struct {
		name, script, want, forbid string
	}{
		{
			name:   "not signed in",
			script: `echo "No accounts configured for use with 1Password CLI." >&2; exit 1`,
			want:   "1Password authentication failed",
		},
		{
			name:   "multiple accounts",
			script: `echo "[ERROR] 2026/12/25 12:00:00 multiple accounts found; use --account" >&2; exit 1`,
			want:   "OP_ACCOUNT",
		},
		{
			name:   "invalid service account token",
			script: `echo "[ERROR] 2026/12/25 12:00:00 could not read secret: Validation: (failed to session.DecodeSACredentials)" >&2; exit 1`,
			want:   "OP_SERVICE_ACCOUNT_TOKEN",
		},
		{
			name:   "missing vault",
			script: `echo "[ERROR] 2026/12/25 12:00:00 could not read secret 'op://Vault/Item/credential': could not get item Vault/Item: \"Vault\" isn't a vault in this account." >&2; exit 1`,
			want:   "is inaccessible",
		},
		{
			name:   "missing field",
			script: `echo "[ERROR] 2026/12/25 12:00:00 could not find field 'credential' in item 'Item'" >&2; exit 1`,
			want:   "is inaccessible",
		},
		{
			name:   "vault named Service Accounts is classified as inaccessible",
			script: `echo "[ERROR] 2026/12/25 12:00:00 could not read secret 'op://Service Accounts/Roblox Authentication/credential': could not get item Service Accounts/Roblox Authentication: \"Service Accounts\" isn't a vault in this account." >&2; exit 1`,
			want:   "is inaccessible",
		},
		{
			name:   "service account vault permission error preserves detail",
			script: `echo "[ERROR] 2026/12/25 12:00:00 could not read secret 'op://Vault/Item/credential': service account does not have permission to access vault" >&2; exit 1`,
			want:   "does not have permission",
		},
		{
			name:   "control chars stripped from op error detail",
			script: `printf '[ERROR] 2026/12/25 12:00:00 \033[31mcould not find\033[0m item\n' >&2; exit 1`,
			want:   "is inaccessible",
			forbid: "\x1b",
		},
		{
			name:   "empty secret",
			script: `printf '   \n'`,
			want:   "is empty",
		},
		{
			name:   "multiline invalid secret never echoed",
			script: `printf 'super-secret-line1\nsuper-secret-line2'`,
			want:   "invalid API key from 1Password",
			forbid: "super-secret",
		},
		{
			name:   "oversized secret rejected without echo",
			script: `head -c 70000 /dev/zero | tr '\0' 'A'`,
			want:   "invalid API key from 1Password",
			forbid: "AAAA",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			installFakeOP(t, tc.script)
			_, err := opRead(t.Context(), ref, false)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want substring %q", err, tc.want)
			}
			if tc.forbid != "" && strings.Contains(err.Error(), tc.forbid) {
				t.Fatalf("error leaked secret: %v", err)
			}
		})
	}

	t.Run("timeout", func(t *testing.T) {
		installFakeOP(t, "sleep 10")
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		_, err := opRead(ctx, ref, false)
		if err == nil || !strings.Contains(err.Error(), "timed out") {
			t.Fatalf("got %v, want timeout error", err)
		}
	})

	t.Run("canceled", func(t *testing.T) {
		installFakeOP(t, "sleep 10")
		ctx, cancel := context.WithCancel(t.Context())
		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()
		_, err := opRead(ctx, ref, false)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	})
}

func TestDoctorWith1Password(t *testing.T) {
	const cfg = `[roblox]
universe = 11
place = 22

[auth]
provider = "1password"
reference = "op://Vault/Item/credential"

[build]
place = "test.rbxl"
`
	t.Run("remote doctor validates without executing op", func(t *testing.T) {
		t.Chdir(t.TempDir())
		sentinel := filepath.Join(t.TempDir(), "op-executed")
		installFakeOP(t, "touch "+sentinel+"\nexit 99")
		put(t, "rehearse.toml", cfg)
		put(t, "test.rbxl", "place")
		if err := os.MkdirAll("tests/engine", 0755); err != nil {
			t.Fatal(err)
		}
		put(t, "tests/engine/Check.luau", "return true")
		t.Setenv("ROBLOX_API_KEY", "")
		var a app
		a.json = true
		code, err := a.run(t.Context(), "doctor")
		if code != 0 || err != nil {
			t.Fatalf("code=%d err=%v msgs=%v", code, err, a.Messages)
		}
		if exists(sentinel) {
			t.Fatal("doctor executed op")
		}
		joined := strings.Join(a.Messages, "\n")
		if !strings.Contains(joined, "1Password auth configured") || !strings.Contains(joined, "secret not retrieved") {
			t.Fatalf("unexpected messages: %v", a.Messages)
		}
	})

	t.Run("remote doctor fails exit 3 when op missing and no explicit key", func(t *testing.T) {
		t.Chdir(t.TempDir())
		put(t, "rehearse.toml", cfg)
		put(t, "test.rbxl", "place")
		if err := os.MkdirAll("tests/engine", 0755); err != nil {
			t.Fatal(err)
		}
		put(t, "tests/engine/Check.luau", "return true")
		t.Setenv("ROBLOX_API_KEY", "")
		t.Setenv("PATH", t.TempDir())
		var a app
		a.json = true
		code, err := a.run(t.Context(), "doctor")
		if code != 3 || !errors.Is(err, errMissingOP) {
			t.Fatalf("code=%d err=%v", code, err)
		}
	})

	t.Run("remote doctor passes with warning when explicit key overrides missing op", func(t *testing.T) {
		t.Chdir(t.TempDir())
		put(t, "rehearse.toml", cfg)
		put(t, "test.rbxl", "place")
		if err := os.MkdirAll("tests/engine", 0755); err != nil {
			t.Fatal(err)
		}
		put(t, "tests/engine/Check.luau", "return true")
		t.Setenv("ROBLOX_API_KEY", "explicit-key")
		t.Setenv("PATH", t.TempDir())
		var a app
		a.json = true
		code, err := a.run(t.Context(), "doctor")
		if code != 0 || err != nil {
			t.Fatalf("code=%d err=%v msgs=%v", code, err, a.Messages)
		}
		joined := strings.Join(a.Messages, "\n")
		if !strings.Contains(joined, "overrides 1Password auth") || !strings.Contains(joined, "WARN") {
			t.Fatalf("unexpected messages: %v", a.Messages)
		}
	})

	t.Run("local-only doctor warns when op missing", func(t *testing.T) {
		t.Chdir(t.TempDir())
		put(t, "rehearse.toml", "[auth]\nprovider = \"1password\"\nreference = \"op://Vault/Item/credential\"\n")
		t.Setenv("PATH", t.TempDir())
		var a app
		a.json = true
		code, err := a.run(t.Context(), "doctor")
		if code != 0 || err != nil {
			t.Fatalf("code=%d err=%v msgs=%v", code, err, a.Messages)
		}
		if !strings.Contains(strings.Join(a.Messages, "\n"), "WARN 1Password CLI") {
			t.Fatalf("expected warning, got %v", a.Messages)
		}
	})

	t.Run("invalid auth config fails doctor with exit 2", func(t *testing.T) {
		t.Chdir(t.TempDir())
		put(t, "rehearse.toml", "[auth]\nprovider = \"1password\"\nreference = \"bad\"\n")
		var a app
		a.json = true
		code, err := a.run(t.Context(), "doctor")
		if code != 2 || err == nil {
			t.Fatalf("code=%d err=%v", code, err)
		}
	})

	t.Run("doctor with env-file without key checks op rather than shell ROBLOX_API_KEY", func(t *testing.T) {
		t.Chdir(t.TempDir())
		put(t, "rehearse.toml", cfg)
		put(t, "test.rbxl", "place")
		put(t, "ids.env", "ROBLOX_UNIVERSE_ID=11\nROBLOX_PLACE_ID=22\n")
		if err := os.MkdirAll("tests/engine", 0755); err != nil {
			t.Fatal(err)
		}
		put(t, "tests/engine/Check.luau", "return true")
		t.Setenv("ROBLOX_API_KEY", "shell-key-ignored")
		t.Setenv("PATH", t.TempDir())
		var a app
		a.json = true
		a.env = "ids.env"
		code, err := a.run(t.Context(), "doctor")
		if code != 3 || !errors.Is(err, errMissingOP) {
			t.Fatalf("code=%d err=%v msgs=%v", code, err, a.Messages)
		}
	})

	t.Run("doctor fails exit 3 on invalid explicit key instead of falling back to op", func(t *testing.T) {
		t.Chdir(t.TempDir())
		installFakeOP(t, "exit 99")
		put(t, "rehearse.toml", cfg)
		put(t, "test.rbxl", "place")
		if err := os.MkdirAll("tests/engine", 0755); err != nil {
			t.Fatal(err)
		}
		put(t, "tests/engine/Check.luau", "return true")
		t.Setenv("ROBLOX_API_KEY", "bad key")
		var a app
		a.json = true
		code, err := a.run(t.Context(), "doctor")
		if code != 3 || err == nil || !strings.Contains(err.Error(), "invalid API key") {
			t.Fatalf("code=%d err=%v", code, err)
		}
	})
}

func TestOPNotInvokedWhenNotNeeded(t *testing.T) {
	t.Chdir(t.TempDir())
	sentinel := filepath.Join(t.TempDir(), "op-called")
	installFakeOP(t, "touch "+sentinel+"\nexit 99")
	put(t, "rehearse.toml", `[roblox]
universe = 11
place = 22

[auth]
provider = "1password"
reference = "op://Vault/Item/credential"

[local]
command = ["sh", "{file}"]
include = ["tests/local/*.sh"]

[build]
place = "test.rbxl"
`)
	put(t, "test.rbxl", "place")
	if err := os.MkdirAll("tests/local", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("tests/engine", 0755); err != nil {
		t.Fatal(err)
	}
	put(t, "tests/local/pass.sh", "exit 0")
	put(t, "tests/engine/remote.luau", "return true")
	t.Setenv("ROBLOX_API_KEY", "")

	for _, args := range [][]string{
		{"list", "--json"},
		{"auth", "--json"},
		{"local", "--json"},
		{"doctor", "--json"},
	} {
		if code := cli(t.Context(), args); code != 0 {
			t.Fatalf("%v failed with code %d", args, code)
		}
	}

	// When a local test fails during "all", execution stops before remote credential lookup.
	put(t, "tests/local/pass.sh", "exit 1")
	if code := cli(t.Context(), []string{"all", "--json"}); code != 1 {
		t.Fatalf("all returned %d, want 1", code)
	}

	if exists(sentinel) {
		t.Fatal("op was invoked when remote execution was not needed")
	}
}

func TestSecretsNotExposedToBuildOrLocalSubprocesses(t *testing.T) {
	t.Chdir(t.TempDir())
	installFakeOP(t, "printf 'super-secret-op-key'")
	t.Setenv("ROBLOX_API_KEY", "")
	t.Setenv("OP_SERVICE_ACCOUNT_TOKEN", "ops_secret_token")
	t.Setenv("OP_CONNECT_TOKEN", "connect_secret_token")
	t.Setenv("OP_CONNECT_HOST", "https://connect.internal")
	t.Setenv("OP_SESSION_my", "session_secret_token")

	envDump := filepath.Join(t.TempDir(), "build-env")
	put(t, "rehearse.toml", `[roblox]
universe = 11
place = 22

[auth]
provider = "1password"
reference = "op://Vault/Item/credential"

[build]
command = ["sh", "-c", "env > `+envDump+`; echo '{output}' >/dev/null; exit 1"]
`)
	if err := os.MkdirAll("tests/engine", 0755); err != nil {
		t.Fatal(err)
	}
	put(t, "tests/engine/Check.luau", "return true")

	var a app
	a.json = true
	code, runErr := a.run(t.Context(), "engine")
	if code != 3 || runErr == nil {
		t.Fatalf("expected build failure exit 3, got code=%d err=%v", code, runErr)
	}
	if a.key != "super-secret-op-key" {
		t.Fatalf("expected key resolved in memory, got %q", a.key)
	}
	envBytes, err := os.ReadFile(envDump)
	if err != nil {
		t.Fatal(err)
	}
	envText := string(envBytes)
	for _, forbidden := range []string{
		"super-secret-op-key",
		"ops_secret_token",
		"connect_secret_token",
		"https://connect.internal",
		"session_secret_token",
		"OP_SERVICE_ACCOUNT_TOKEN=",
		"OP_CONNECT_TOKEN=",
		"OP_CONNECT_HOST=",
		"OP_SESSION_my=",
		"ROBLOX_API_KEY=",
	} {
		if strings.Contains(envText, forbidden) {
			t.Fatalf("build subprocess environment leaked %q", forbidden)
		}
	}
	for _, msg := range a.Messages {
		if strings.Contains(msg, "super-secret-op-key") {
			t.Fatalf("report message leaked secret: %q", msg)
		}
	}
	if strings.Contains(runErr.Error(), "super-secret-op-key") {
		t.Fatalf("error leaked secret: %v", runErr)
	}
}
