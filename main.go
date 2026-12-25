package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var version = "dev"

type options struct {
	filters                                   []string
	config, env                               string
	timeout                                   int
	json, verbose, keep, plain, help, version bool
	universe, place                           int64
}
type result struct {
	entry
	Status   string `json:"status"`
	Duration int64  `json:"durationMs"`
	Error    string `json:"error,omitempty"`
	Log      string `json:"log,omitempty"`
}
type report struct {
	Schema   int      `json:"schemaVersion"`
	Version  string   `json:"version"`
	Status   string   `json:"status"`
	Tests    []result `json:"tests"`
	Messages []string `json:"messages,omitempty"`
	Error    string   `json:"error,omitempty"`
	Revision int64    `json:"revision,omitempty"`
	Stopped  *bool    `json:"serverStopped,omitempty"`
	Duration int64    `json:"durationMs"`
	Summary  struct {
		Passed  int `json:"passed"`
		Failed  int `json:"failed"`
		Skipped int `json:"skipped"`
	} `json:"summary"`
}
type app struct {
	options
	report
	key  string
	vars map[string]string
}

func (a *app) note(tag, msg string) {
	if a.json {
		a.Messages = append(a.Messages, tag+" "+msg)
		return
	}
	out := os.Stdout
	if tag == "ERROR" || tag == "WARN" || tag == "FAIL" {
		out = os.Stderr
	}
	if !a.plain {
		color := map[string]int{"PASS": 32, "OK": 32, "FAIL": 31, "ERROR": 31, "WARN": 33, "RUN": 36}[tag]
		if color != 0 {
			tag = fmt.Sprintf("\033[%dm%s\033[0m", color, tag)
		}
	}
	fmt.Fprintln(out, tag, msg)
}
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	go func() { <-ctx.Done(); stop() }()
	code := cli(ctx, os.Args[1:])
	stop()
	os.Exit(code)
}
func cli(ctx context.Context, args []string) int {
	start := time.Now()
	a := app{report: report{Schema: 1, Version: version, Tests: []result{}}}
	f := pflag.NewFlagSet("rehearse", pflag.ContinueOnError)
	f.StringArrayVar(&a.filters, "filter", nil, "match any case-insensitive path substring (repeatable)")
	f.StringVar(&a.config, "config", "", "TOML file whose directory becomes the project root")
	f.StringVar(&a.env, "env-file", "", "dotenv file for remote key and test IDs")
	f.IntVar(&a.timeout, "timeout", 0, "seconds per operation (default 90)")
	f.Int64Var(&a.universe, "universe", 0, "private test universe ID for init")
	f.Int64Var(&a.place, "place", 0, "private test place ID for init")
	f.BoolVar(&a.json, "json", false, "emit one JSON report")
	f.BoolVar(&a.verbose, "verbose", false, "include successful test output")
	f.BoolVar(&a.keep, "keep-going", false, "continue after test failures")
	f.BoolVar(&a.plain, "no-color", false, "disable terminal colors")
	f.BoolVarP(&a.help, "help", "h", false, "show help")
	f.BoolVar(&a.version, "version", false, "print version")
	e := f.Parse(args)
	if a.help || f.Arg(0) == "help" {
		name := f.Arg(0)
		if name == "help" {
			name = f.Arg(1)
		}
		if name != "" && name != "help" {
			hint, ok := commandHelp[name]
			if !ok {
				fmt.Fprintf(os.Stderr, "ERROR unknown command %q\n", name)
				return 2
			}
			fmt.Printf("rehearse %s [flags]\n\n%s\n\n%s", name, hint, f.FlagUsages())
			return 0
		}
		fmt.Print(`rehearse [command] [flags]

  all      Run discovered environments in order (default)
  local    Run local tests with Lune or a custom runner
  engine   Run one Roblox execution per file
  server   Share a running Team Test server
  init     Create a template in this directory
  auth     Print setup instructions and a Creator Dashboard link
  list     List matching files offline
  doctor   Check tools and settings offline

Remote tests save an unpublished revision of your private test place.
Examples: rehearse local --filter Codes, rehearse list --json
`)
		fmt.Print(f.FlagUsages())
		return 0
	}
	if a.version {
		fmt.Println(version)
		return 0
	}
	_, no := os.LookupEnv("NO_COLOR")
	info, _ := os.Stdout.Stat()
	a.plain = a.plain || no || info == nil || info.Mode()&os.ModeCharDevice == 0
	mode := f.Arg(0)
	if mode == "" {
		mode = "all"
	}
	code := 2
	if e == nil {
		switch {
		case f.NArg() > 1:
			e = errors.New("expected one command")
		case f.Changed("timeout") && (a.timeout < 1 || a.timeout > 86400):
			e = errors.New("timeout must be 1–86400 seconds")
		case mode != "init" && (f.Changed("place") || f.Changed("universe")):
			e = errors.New("target flags are only valid for init")
		default:
			code, e = a.run(ctx, mode)
		}
	}
	if ctx.Err() != nil {
		code = 130
		e = errors.Join(errors.New("interrupted"), e)
	}
	a.Status = "ok"
	if e != nil {
		a.Status = "failed"
		a.Error = e.Error()
		if !a.json {
			a.note("ERROR", a.Error)
		}
	}
	a.Duration = time.Since(start).Milliseconds()
	if a.json {
		json.NewEncoder(os.Stdout).Encode(a.report)
	}
	return code
}
func (a *app) run(ctx context.Context, mode string) (int, error) {
	switch mode {
	case "init":
		if a.config != "" {
			return 2, errors.New("init writes rehearse.toml in the current directory")
		}
		if e := initialize(a.universe, a.place); e != nil {
			return 2, e
		}
		a.note("OK", "Created rehearse.toml and test directories. Already have a key? Set ROBLOX_API_KEY. Otherwise configure the test universe and run rehearse auth.")
		if a.universe == 0 {
			return 0, nil
		}
		var created config
		created.Roblox.Universe = a.universe
		return a.showLink(created)
	case "auth", "list", "doctor", "all", "local", "engine", "server":
	default:
		return 2, fmt.Errorf("unknown command %q; see --help", mode)
	}
	// Resolve command-line paths before project discovery changes directories.
	if a.env != "" {
		path, err := filepath.Abs(a.env)
		if err != nil {
			return 2, err
		}
		a.env = path
	}
	c, e := load(a.config)
	if e != nil {
		return 2, e
	}
	if mode == "auth" {
		if _, err := a.variable("ROBLOX_UNIVERSE_ID"); err != nil {
			return 3, err
		}
		if err := a.target(&c); err != nil {
			return 2, err
		}
		return a.showLink(c)
	}
	selection := mode
	if mode == "list" || mode == "doctor" {
		selection = "all"
	}
	files, e := c.discover(selection, a.filters...)
	if e != nil {
		return 2, e
	}
	local, remote := false, false
	for _, file := range files {
		a.Tests = append(a.Tests, result{entry: file, Status: "pending"})
		if file.Environment == "local" {
			local = true
		} else {
			remote = true
		}
		if mode == "list" && !a.json {
			fmt.Println(file.Environment, file.File)
		}
	}
	if mode == "list" {
		return 0, nil
	}
	if mode == "doctor" {
		return a.doctor(c, local, remote)
	}
	if remote {
		if _, e := a.variable("ROBLOX_API_KEY"); e != nil {
			return 3, e
		}
		if e := a.target(&c); e != nil {
			return 2, e
		}
	}
	if len(files) == 0 {
		return 2, fmt.Errorf("no matching tests for %s; use rehearse list to check paths", mode)
	}
	return a.execute(ctx, c)
}
func (a *app) variable(name string) (string, error) {
	if a.env == "" {
		return strings.TrimSpace(os.Getenv(name)), nil
	}
	if a.vars == nil {
		v, e := godotenv.Read(a.env)
		if e != nil {
			return "", fmt.Errorf("cannot read or parse --env-file %q", a.env)
		}
		a.vars = v
	}
	return strings.TrimSpace(a.vars[name]), nil
}

func (a *app) target(c *config) error {
	target := c.Roblox
	supplied := 0
	for _, field := range []struct {
		name string
		dest *int64
	}{
		{"ROBLOX_UNIVERSE_ID", &target.Universe}, {"ROBLOX_PLACE_ID", &target.Place},
	} {
		value, e := a.variable(field.name)
		if e != nil {
			return e
		}
		if value == "" {
			continue
		}
		id, e := strconv.ParseInt(value, 10, 64)
		if e != nil || id <= 0 {
			return fmt.Errorf("%s must be a positive integer", field.name)
		}
		if *field.dest != 0 && *field.dest != id {
			return fmt.Errorf("%s conflicts with the configured target; refusing to switch test experiences", field.name)
		}
		*field.dest = id
		supplied++
	}
	if target.Universe > 0 && target.Place > 0 && target != c.Roblox && supplied != 2 {
		return errors.New("provide both test IDs together in [roblox] or together in the environment")
	}
	c.Roblox = target
	return nil
}

func (a *app) doctor(c config, local, remote bool) (int, error) {
	var issues []error
	if len(a.Tests) == 0 {
		a.note("WARN", "No matching files; check the filter and project root")
	} else {
		a.note("OK", fmt.Sprintf("%d matching files", len(a.Tests)))
	}
	checkTool := func(name string) {
		if _, e := exec.LookPath(name); e != nil {
			issues = append(issues, e)
		} else {
			a.note("OK", name+" available")
		}
	}
	if local {
		checkTool(c.settings("local").Command[0])
	}
	if a.env != "" {
		if _, e := a.variable("ROBLOX_API_KEY"); e != nil {
			return 3, errors.Join(append(issues, e)...)
		}
	}
	code := 3
	if remote {
		err := a.target(&c)
		if err == nil {
			err = c.validateRemote()
		} else {
			err = errors.Join(err, c.validateBuild())
		}
		if err != nil {
			issues = append(issues, err)
			code = 2
		} else {
			a.note("OK", "Remote configuration present")
		}
		if len(c.Build.Command) > 0 {
			checkTool(c.Build.Command[0])
		}
		if c.hasAuth() {
			a.note("OK", fmt.Sprintf("1Password auth configured (%s)", c.Auth.Reference))
			e := a.credentials()
			switch {
			case e == nil:
				a.note("OK", "Key present (overrides 1Password auth), permissions unchecked")
				if _, err := exec.LookPath("op"); err != nil {
					a.note("WARN", `1Password CLI ("op") not found on PATH; unused while ROBLOX_API_KEY is set`)
				} else {
					a.note("OK", "op available")
				}
			case errors.Is(e, errMissingKey):
				if _, err := exec.LookPath("op"); err != nil {
					issues = append(issues, errMissingOP)
				} else {
					a.note("OK", "op available (secret not retrieved)")
				}
			default:
				issues = append(issues, e)
			}
		} else if e := a.credentials(); e != nil {
			if errors.Is(e, errMissingKey) && a.env == "" {
				a.note("WARN", e.Error())
			} else {
				issues = append(issues, e)
			}
		} else {
			a.note("OK", "Key present, permissions unchecked")
		}
	} else if c.hasAuth() {
		a.note("OK", fmt.Sprintf("1Password auth configured (%s)", c.Auth.Reference))
		if _, err := exec.LookPath("op"); err != nil {
			a.note("WARN", errMissingOP.Error())
		} else {
			a.note("OK", "op available")
		}
	}
	if len(issues) > 0 {
		return code, errors.Join(issues...)
	}
	return 0, nil
}
func (a *app) credentials() error {
	var err error
	a.key, err = a.variable("ROBLOX_API_KEY")
	if err != nil {
		return err
	}
	if a.key == "" {
		return errMissingKey
	}
	return validateKey(a.key)
}
func (a *app) resolveCredentials(ctx context.Context, c config) error {
	err := a.credentials()
	if err == nil || !errors.Is(err, errMissingKey) || !c.hasAuth() {
		return err
	}
	if !a.json {
		a.note("RUN", fmt.Sprintf("Reading API key from 1Password (%s)", c.Auth.Reference))
	}
	opCtx, cancel := deadline(ctx, a.seconds(suite{}))
	key, err := opRead(opCtx, c.Auth.Reference, !a.json)
	cancel()
	if err != nil {
		return err
	}
	a.key = key
	a.note("OK", "Resolved API key from 1Password")
	return nil
}

func (a *app) showLink(c config) (int, error) {
	link, e := c.link()
	if e != nil {
		return 2, e
	}
	a.note("OK", "Set ROBLOX_API_KEY externally or create a test-only key. Review the permissions before generating it.\n"+link)
	return 0, nil
}
