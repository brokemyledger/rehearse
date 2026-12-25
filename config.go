package main

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/bmatcuk/doublestar/v4"
	"github.com/pelletier/go-toml/v2"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type suite struct {
	Include, Exclude, Command []string
	Timeout                   int
}
type authConfig struct {
	Provider  string
	Reference string
}
type config struct {
	Auth   authConfig
	Roblox struct{ Universe, Place int64 }
	Build  struct {
		Command []string
		Place   string
	}
	Local, Engine, Server suite
}
type entry struct {
	Environment string `json:"environment"`
	File        string `json:"file"`
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }
func load(path string) (config, error) {
	var c config
	if path == "" {
		d, _ := os.Getwd()
		for {
			path = filepath.Join(d, "rehearse.toml")
			if exists(path) || exists(filepath.Join(d, ".git")) || exists(filepath.Join(d, "tests")) {
				break
			}
			if filepath.Dir(d) == d {
				return c, errors.New("no project found; run rehearse init")
			}
			d = filepath.Dir(d)
		}
		if !exists(path) {
			return c, os.Chdir(d)
		}
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	if e = toml.NewDecoder(bytes.NewReader(b)).DisallowUnknownFields().Decode(&c); e != nil {
		var unknown *toml.StrictMissingError
		if errors.As(e, &unknown) {
			var keys []string
			for _, item := range unknown.Errors {
				keys = append(keys, strings.Join(item.Key(), "."))
			}
			return c, fmt.Errorf("%s: unknown settings: %s", path, strings.Join(keys, ", "))
		}
		var issue *toml.DecodeError
		if errors.As(e, &issue) {
			line, col := issue.Position()
			return c, fmt.Errorf("%s:%d:%d: %w", path, line, col, e)
		}
		return c, e
	}
	if e = c.validateAuth(); e != nil {
		return c, e
	}
	return c, os.Chdir(filepath.Dir(path))
}
func (c config) hasAuth() bool {
	return c.Auth.Provider != "" || c.Auth.Reference != ""
}
func (c config) validateAuth() error {
	if !c.hasAuth() {
		return nil
	}
	if c.Auth.Provider == "" {
		return errors.New(`[auth] provider must be "1password" when reference is set`)
	}
	if c.Auth.Provider != "1password" {
		return fmt.Errorf(`unsupported [auth] provider %q; only "1password" is supported`, c.Auth.Provider)
	}
	if c.Auth.Reference == "" {
		return errors.New(`set [auth] reference to a 1Password secret reference such as "op://Vault/Item/credential"`)
	}
	if !validOPReference(c.Auth.Reference) {
		return errors.New(`invalid [auth] reference; expected "op://<vault>/<item>/<field>" or "op://<vault>/<item>/<section>/<field>"`)
	}
	return nil
}
func validOPReference(ref string) bool {
	if !utf8.ValidString(ref) || strings.TrimSpace(ref) != ref {
		return false
	}
	rest, ok := strings.CutPrefix(ref, "op://")
	if !ok {
		return false
	}
	for _, r := range rest {
		if unicode.IsControl(r) || r == '?' || r == '#' {
			return false
		}
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 3 && len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			return false
		}
	}
	return true
}
func (c config) settings(name string) suite {
	switch name {
	case "engine":
		return c.Engine
	case "server":
		return c.Server
	}
	s := c.Local
	if len(s.Command) == 0 {
		s.Command = []string{"lune", "run", "{file}"}
	}
	return s
}
func (c config) discover(mode string, filters ...string) ([]entry, error) {
	files := []entry{}
	for _, name := range []string{"local", "engine", "server"} {
		if mode != "all" && mode != name {
			continue
		}
		s := c.settings(name)
		if s.Timeout < 0 || s.Timeout > 86400 {
			return nil, fmt.Errorf("invalid %s timeout", name)
		}
		if name != "local" && len(s.Command) > 0 {
			return nil, errors.New("only local supports a runner command")
		}
		if s.Include == nil {
			s.Include = []string{"tests/" + name + "/*.luau"}
			if name == "local" {
				s.Include = append(s.Include, "tests/lune/*.luau")
			}
			if name == "engine" {
				s.Include = append(s.Include, "tests/cloud/*.luau")
			}
		}
		var matches []string
		for _, pattern := range append(slices.Clone(s.Include), s.Exclude...) {
			if !fs.ValidPath(pattern) || !doublestar.ValidatePattern(pattern) {
				return nil, fmt.Errorf("invalid project glob %q", pattern)
			}
		}
		for _, pattern := range s.Include {
			paths, e := doublestar.Glob(os.DirFS("."), pattern, doublestar.WithFilesOnly(), doublestar.WithNoFollow(), doublestar.WithFailOnIOErrors())
			if e != nil {
				return nil, e
			}
		next:
			for _, p := range paths {
				if len(filters) > 0 && !slices.ContainsFunc(filters, func(filter string) bool { return strings.Contains(strings.ToLower(p), strings.ToLower(filter)) }) {
					continue
				}
				for _, x := range s.Exclude {
					if doublestar.MatchUnvalidated(x, p) {
						continue next
					}
				}
				matches = append(matches, p)
			}
		}
		slices.Sort(matches)
		for _, p := range slices.Compact(matches) {
			files = append(files, entry{name, p})
		}
	}
	return files, nil
}
func (c config) link() (string, error) {
	if c.Roblox.Universe <= 0 {
		return "", errors.New("set [roblox] universe or ROBLOX_UNIVERSE_ID to a private testing universe ID")
	}
	q := url.Values{"prefill": {"1"}}
	for _, pattern := range []string{"universe-places:%d:write", "universe.place.luau-execution-session:%d:read,write"} {
		q.Add("scope", fmt.Sprintf(pattern, c.Roblox.Universe))
	}
	return "https://create.roblox.com/dashboard/credentials?" + q.Encode(), nil
}
func (c config) validateRemote() error {
	_, universeErr := c.link()
	var placeErr error
	if c.Roblox.Place <= 0 {
		placeErr = errors.New("set [roblox] place or ROBLOX_PLACE_ID to a private testing place ID")
	}
	return errors.Join(universeErr, placeErr, c.validateBuild(), c.validateAuth())
}
func (c config) validateBuild() error {
	if (len(c.Build.Command) > 0) == (c.Build.Place != "") {
		return errors.New("choose exactly one of build.command or build.place")
	}
	if c.Build.Place != "" {
		if !exists(c.Build.Place) {
			return fmt.Errorf("missing prebuilt place %q", c.Build.Place)
		}
	} else if !strings.Contains(strings.Join(c.Build.Command, " "), "{output}") {
		return errors.New("build.command needs {output}")
	}
	return nil
}
func initialize(universe, place int64) error {
	if universe < 0 || place < 0 {
		return errors.New("invalid target")
	}
	build := "# command = [\"rojo\", \"build\", \"test.project.json\", \"-o\", \"{output}\"]"
	if exists("test.rogen.json") {
		build = `command = ["rogen", "build", "test", "-o", "{output}"]`
	} else if exists("test.project.json") {
		build = strings.TrimPrefix(build, "# ")
	}
	f, e := os.OpenFile("rehearse.toml", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if errors.Is(e, os.ErrExist) {
		return errors.New("rehearse.toml already exists; edit it to change settings")
	}
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(f, "# Private test experience only. Remote tests fail until IDs are set here or via environment. Use rehearse local for offline runs.\n[roblox]\nuniverse = %d\nplace = %d\n\n[build]\n%s\n", universe, place, build)
	if err := errors.Join(e, f.Close()); err != nil {
		return err
	}
	for _, n := range []string{"local", "engine", "server"} {
		if e = os.MkdirAll("tests/"+n, 0755); e != nil {
			return e
		}
	}
	return nil
}
