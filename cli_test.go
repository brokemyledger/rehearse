package main

import (
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
)

func put(t *testing.T, path, data string) {
	t.Helper()
	if e := os.WriteFile(path, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestInitAndDiscover(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := initialize(11, 22); e != nil {
		t.Fatal(e)
	}
	if initialize(0, 0) == nil {
		t.Fatal("overwrote configuration")
	}
	put(t, "tests/local/A.luau", "")
	put(t, "tests/local/B.luau", "")
	t.Chdir("tests/local")
	c, e := load("")
	if e != nil {
		t.Fatal(e)
	}
	link, e := c.link()
	if e != nil {
		t.Fatal(e)
	}
	u, _ := url.Parse(link)
	if !slices.Equal(u.Query()["scope"], []string{"universe-places:11:write", "universe.place.luau-execution-session:11:read,write"}) {
		t.Fatal(link)
	}
	c.Local.Include = []string{"tests/**/*.luau", "tests/local/*.luau"}
	c.Local.Exclude = []string{"**/B.luau"}
	files, e := c.discover("all", "a.lua")
	if e != nil || len(files) != 1 || files[0].File != "tests/local/A.luau" {
		t.Fatal(files, e)
	}
}
func TestLocal(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ROBLOX_API_KEY", "fake")
	t.Setenv("ROBLOX_PLACE_ID", "22")
	t.Setenv("ROBLOX_UNIVERSE_ID", "11")
	t.Setenv("OP_SERVICE_ACCOUNT_TOKEN", "fake")
	put(t, "rehearse.toml", `[local]
command=["sh","{file}"]
include=["*.sh"]`)
	put(t, "a.sh", `test -z "$ROBLOX_API_KEY$OP_SERVICE_ACCOUNT_TOKEN$ROBLOX_UNIVERSE_ID$ROBLOX_PLACE_ID"`)
	if cli(t.Context(), []string{"local", "--json"}) != 0 {
		t.Fatal("local failed")
	}
	put(t, "b.sh", "exit 1")
	if cli(t.Context(), []string{"--keep-going", "local"}) != 1 {
		t.Fatal("false pass")
	}
	if cli(t.Context(), []string{"local", "--filter", "nothing"}) != 2 {
		t.Fatal("empty selection")
	}
}
func TestEnvFile(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, ".env", "ROBLOX_API_KEY=example")
	t.Setenv("ROBLOX_API_KEY", "")
	var a app
	if a.credentials() == nil {
		t.Fatal("implicitly loaded .env")
	}
	a.env = ".env"
	if e := a.credentials(); e != nil || !strings.EqualFold(a.key, "example") {
		t.Fatal(e)
	}
}

func TestCommandOutputBound(t *testing.T) {
	output, err := command(t.Context(), []string{"sh", "-c", "printf '%080000d' 1"}, "{file}", "")
	if err != nil || len(output) != 65536 {
		t.Fatalf("got %d bytes: %v", len(output), err)
	}
}

func TestExplicitEnvPathFromSubdirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := initialize(11, 22); e != nil {
		t.Fatal(e)
	}
	put(t, ".env", "ROBLOX_API_KEY=parent")
	t.Chdir("tests")
	put(t, ".env", "ROBLOX_API_KEY=caller")
	var a app
	a.env = ".env"
	if _, err := a.run(t.Context(), "list"); err != nil {
		t.Fatal(err)
	}
	if err := a.credentials(); err != nil || a.key != "caller" {
		t.Fatal("wrong credential source")
	}
}

func TestUnknownConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, "rehearse.toml", "[local]\nrunner=['private-value']")
	_, err := load("")
	if err == nil || !strings.Contains(err.Error(), "local.runner") || strings.Contains(err.Error(), "private-value") {
		t.Fatal(err)
	}
}
func TestPrivateTarget(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, ".env", "ROBLOX_API_KEY=example\nROBLOX_UNIVERSE_ID=11\nROBLOX_PLACE_ID=22")
	var a app
	a.env = ".env"
	var c config
	if e := a.target(&c); e != nil || c.Roblox.Universe != 11 || c.Roblox.Place != 22 {
		t.Fatal(c, e)
	}
	c.Roblox.Place = 33
	if a.target(&c) == nil {
		t.Fatal("accepted conflicting place")
	}
	t.Setenv("ROBLOX_UNIVERSE_ID", "invalid")
	a.env = ""
	if a.target(&c) == nil {
		t.Fatal("invalid universe")
	}
}
func TestDoctorAndFilters(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := initialize(0, 0); e != nil {
		t.Fatal(e)
	}
	var a app
	a.json = true
	if code, e := a.run(t.Context(), "doctor"); code != 0 || e != nil || !strings.HasPrefix(a.Messages[0], "WARN") {
		t.Fatal(code, e, a.Messages)
	}
	if cli(t.Context(), []string{"doctor", "--env-file", "missing", "--json"}) != 3 {
		t.Fatal("accepted missing file")
	}
	for _, f := range []string{"red", "blue", "other"} {
		put(t, "tests/local/"+f+".luau", "")
	}
	files, e := (config{}).discover("local", "red", "BLUE")
	if e != nil || len(files) != 2 {
		t.Fatal(files, e)
	}
}
func TestIndentation(t *testing.T) {
	out, e := command(t.Context(), []string{"printf", "  one\\n  two\\n"}, "{file}", "")
	if e != nil || out != "  one\n  two" {
		t.Fatal(out, e)
	}
}

func TestTargetRequiresCompletePair(t *testing.T) {
	for _, source := range []string{"universe", "place"} {
		var c config
		a := app{options: options{env: "private.env"}, vars: map[string]string{}}
		if source == "universe" {
			c.Roblox.Universe = 11
			a.vars["ROBLOX_PLACE_ID"] = "22"
		} else {
			c.Roblox.Place = 22
			a.vars["ROBLOX_UNIVERSE_ID"] = "11"
		}
		before := c.Roblox
		if a.target(&c) == nil || c.Roblox != before {
			t.Fatal("mixed targets accepted")
		}
		a.vars["ROBLOX_UNIVERSE_ID"] = " 11 "
		a.vars["ROBLOX_PLACE_ID"] = " 22 "
		if err := a.target(&c); err != nil {
			t.Fatal(err)
		}
	}
}
func TestInitIgnoresAmbientTarget(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ROBLOX_UNIVERSE_ID", "99")
	var a app
	a.json = true
	a.universe = 11
	if code, e := a.run(t.Context(), "init"); code != 0 || e != nil {
		t.Fatal(code, e)
	}
	if !strings.Contains(strings.Join(a.Messages, " "), "%3A11%3A") {
		t.Fatal(a.Messages)
	}
}
func TestDoctorReportsBuildAndTarget(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := initialize(11, 22); e != nil {
		t.Fatal(e)
	}
	put(t, "tests/server/Test.luau", "return true")
	t.Setenv("ROBLOX_UNIVERSE_ID", "99")
	t.Setenv("ROBLOX_API_KEY", "")
	var a app
	a.json = true
	code, err := a.run(t.Context(), "doctor")
	if code != 2 || err == nil || !strings.Contains(err.Error(), "conflicts") || !strings.Contains(err.Error(), "build.command") {
		t.Fatal(err)
	}
}
