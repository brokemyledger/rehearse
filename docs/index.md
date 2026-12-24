# CLI guide

Use [the quickstart](../README.md) for installation. Commands accept flags before or after the command. Use `--help` for the complete flag list and `--version` to identify the executable.

## Project settings

Run from the project root or a subdirectory. Discovery walks up to the first directory with rehearse.toml, tests, or .git. Use `--config path/to/test.toml` to select an explicit root. File patterns and commands resolve from that root. Explicit --env-file paths resolve from the directory where you invoked Rehearse.

```toml
[local]
include = ["tests/unit/**/*.luau"]
exclude = ["**/helpers/**"]
command = ["lune", "run", "{file}"]
timeout = 30

[engine]
include = ["tests/integration/*.luau"]

[server]
timeout = 120
```

Each include list replaces its environment's defaults. Use an empty list to disable an environment. Matches are deduplicated and sorted per environment. Only local accepts a custom runner. Commands are argument arrays executed directly. Use one entry file per framework suite to keep the number of Roblox requests low.

For remote runs configure positive integer universe and place IDs under `[roblox]`. Under `[build]`, provide a command writing to `{output}` or set `place = "build/test.rbxl"` for an existing binary place. Review the build to exclude production startup, real player records and external side effects.

## Commands

- `init` creates a config and directories in the current directory. Optional `--universe` and `--place` populate the target. Zero placeholders block remote execution. Existing test.rogen.json or test.project.json selects a build command.
- `auth` prints a setup link. It never receives a key from Roblox. Review the [key permissions](../SECURITY.md).
- `list` discovers files offline. `doctor` checks detected tools, settings and credential presence without testing permissions or executing commands.
- `local`, `engine`, `server` select one environment. `all` is the default. Missing environments are ignored when others match. An empty run fails.
- `--filter Codes` selects paths by case-insensitive substring. `--keep-going` continues after test failures. A failed infrastructure operation stops the run. Server files share state, so use this flag with independent checks.
- `--timeout 120` overrides per-operation deadlines in seconds. Default 90. A client timeout cannot guarantee remote cancellation. An in-flight server creation gets up to five extra seconds to recover the job ID. Shutdown gets a separate two-minute deadline. A second interrupt can force exit before cleanup finishes.
- `--verbose` includes successful local output. Child output is capped at 64 KiB. `--no-color` and NO_COLOR disable color.
- `--json` emits one report for execution and inspection commands. Schema 1 includes status, tests, messages, durationMs and summary. Counts refer to entry files. List entries are pending. Remote runs may also include revision and serverStopped. Missing serverStopped means no shutdown was recorded.

Exit codes are 0 for success, 1 for test failure, 2 for selection or configuration errors, 3 for missing prerequisites, keys or build failures, 4 for remote infrastructure errors and 130 for interruption. On interrupt, also check serverStopped. False means shutdown failed. If creation lost its response, the server may remain until Roblox stops it for inactivity.

## Further reading

- [Execution decisions](decisions/execution.md)
- [Roblox behavior and troubleshooting](knowledge/roblox.md)
- [Verification and releases](maintenance/releases.md)
