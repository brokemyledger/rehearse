# CLI guide

Use [the quickstart](../README.md) for installation. Commands accept flags before or after the command. Use `rehearse help server` or `rehearse server --help` for command guidance and `--help` for the complete flag list and `--version` to identify the executable.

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

Unknown TOML settings fail validation. Remove old prototype sections such as `[auth]` before upgrading.

## Private test targets

Keep `rehearse.toml` with your source and build settings. Set positive integer `universe` and `place` under `[roblox]` or supply them privately with `ROBLOX_UNIVERSE_ID` and `ROBLOX_PLACE_ID`. Environment values fill missing or zero IDs. Conflicts with nonzero settings stop execution before upload.

Prefer a secret manager. For a local-only dotenv file, keep it outside the build and out of Git. Replace the placeholders below.

```dotenv
ROBLOX_UNIVERSE_ID=your-test-universe
ROBLOX_PLACE_ID=your-test-place
ROBLOX_API_KEY=your-test-key
```

Run `rehearse doctor --env-file ../private.env` and `rehearse server --env-file ../private.env`. An explicit file replaces the process environment for these three variables. Its directory does not change the project root. Local runs and discovery do not need these values.

Under `[build]`, provide a command writing to `{output}` or set `place = "build/test.rbxl"` for an existing binary place. Review the build to exclude production startup, real player records and external side effects.

## Commands

- `init` creates a config and directories in the current directory. Optional `--universe` and `--place` populate the target. Unfilled zero placeholders cause remote runs to fail. Use `rehearse local` to select offline tests. Existing test.rogen.json or test.project.json selects a build command.
- `auth` prints a setup link. It never receives a key from Roblox. Review the [key permissions](../SECURITY.md).
- `list` discovers files offline. `doctor` checks detected tools, settings and credential presence without testing permissions or executing commands. No matches produce a warning. An unreadable explicit dotenv file fails with exit 3. A missing ambient key produces a warning.
- `local`, `engine`, `server` select one environment. `all` is the default. Missing environments are ignored when others match. An empty run fails.
- `--filter Codes` selects paths by case-insensitive substring. Repeat the flag to match any supplied substring. `--keep-going` continues after test failures. A failed infrastructure operation stops the run. Server files share state, so use this flag with independent checks.
- `--timeout 120` overrides per-operation deadlines in seconds. Default 90. A client timeout cannot guarantee remote cancellation. An in-flight server creation gets up to five extra seconds to recover the job ID. Shutdown gets a separate two-minute deadline. A second interrupt can force exit before cleanup finishes.
- `--verbose` includes output from successful tests. Failed tests include output by default. Remote task logs are best effort after completion, with up to five pages within five seconds and a 64 KiB output cap. Log retrieval cannot turn a failure into a pass. Human diagnostics go to stderr. `--no-color` and NO_COLOR disable color.
- `--json` emits one report for execution and inspection commands. Test output appears in the optional log field. Schema 1 includes status, tests, messages, durationMs and summary. Counts refer to entry files. List entries are pending. Remote runs may also include revision and serverStopped. Missing serverStopped means no shutdown was recorded.

Exit codes are 0 for success, 1 for test failure, 2 for selection or configuration errors, 3 for missing prerequisites, keys or build failures, 4 for remote infrastructure errors and 130 for interruption. On interrupt, also check serverStopped. False means shutdown failed. If creation lost its response, the server may remain until Roblox stops it for inactivity.

## Further reading

- [Execution decisions](decisions/execution.md)
- [Roblox behavior and troubleshooting](knowledge/roblox.md)
- [Verification and releases](maintenance/releases.md)
