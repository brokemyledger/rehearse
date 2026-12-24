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
	t.Setenv("OP_SERVICE_ACCOUNT_TOKEN", "fake")
	put(t, "rehearse.toml", `[local]
command=["sh","{file}"]
include=["*.sh"]`)
	put(t, "a.sh", `test -z "$ROBLOX_API_KEY$OP_SERVICE_ACCOUNT_TOKEN"`)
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
