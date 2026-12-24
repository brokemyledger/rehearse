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
	"strings"
	"syscall"
	"time"
)

var version = "dev"

type options struct {
	filter, config, env                       string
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
	key string
}

func (a *app) note(tag, msg string) {
	if a.json {
		a.Messages = append(a.Messages, tag+" "+msg)
		return
	}
	if !a.plain {
		color := map[string]int{"PASS": 32, "OK": 32, "FAIL": 31, "ERROR": 31, "WARN": 33, "RUN": 36}[tag]
		if color != 0 {
			tag = fmt.Sprintf("\033[%dm%s\033[0m", color, tag)
		}
	}
	fmt.Println(tag, msg)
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
	f.StringVar(&a.filter, "filter", "", "case-insensitive path substring")
	f.StringVar(&a.config, "config", "", "TOML project file")
	f.StringVar(&a.env, "env-file", "", "explicit dotenv file for remote tests")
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
	if a.help {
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
		mode = "auth"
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
		link, e := c.link()
		if e != nil {
			return 2, e
		}
		a.note("OK", "Set ROBLOX_API_KEY externally or create a test-only key. Review the permissions before generating it.\n"+link)
		return 0, nil
	}
	selection := mode
	if mode == "list" || mode == "doctor" {
		selection = "all"
	}
	files, e := c.discover(selection, a.filter)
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
		a.note("OK", fmt.Sprintf("%d matching files", len(files)))
		if local {
			if _, e = exec.LookPath(c.settings("local").Command[0]); e != nil {
				return 3, e
			}
			a.note("OK", "Local runner available")
		}
		if remote {
			if e = c.validateRemote(); e != nil {
				return 2, e
			}
			if len(c.Build.Command) > 0 {
				if _, e = exec.LookPath(c.Build.Command[0]); e != nil {
					return 3, e
				}
			}
			a.note("OK", "Remote configuration present")
			if e = a.credentials(); e != nil {
				a.note("WARN", e.Error())
			} else {
				a.note("OK", "Key present, permissions unchecked")
			}
		}
		return 0, nil
	}
	if len(files) == 0 {
		return 2, errors.New("no matching tests")
	}
	return a.execute(ctx, c)
}
func (a *app) credentials() error {
	a.key = strings.TrimSpace(os.Getenv("ROBLOX_API_KEY"))
	if a.env != "" {
		vars, e := godotenv.Read(a.env)
		if e != nil {
			return errors.New("cannot read or parse --env-file")
		}
		a.key = vars["ROBLOX_API_KEY"]
	}
	if a.key == "" {
		return errors.New("missing ROBLOX_API_KEY; run rehearse auth")
	}
	for _, r := range a.key {
		if r < 33 || r > 126 {
			return errors.New("invalid API key")
		}
	}
	return nil
}
