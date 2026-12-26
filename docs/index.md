<p><img src="../icon.svg" width="42" alt="Spotlight"></p>

# Rehearse CLI guide

[Quickstart](quickstart.md) · **CLI guide** · [Roblox setup](remote.md) · [CI and JSON](ci.md) · [Troubleshooting](knowledge/roblox.md)

Run `rehearse` from a project or any subdirectory. Start with `rehearse list` to see what it will run without building or contacting Roblox.

## Commands

| Goal | Command | Behavior |
| --- | --- | --- |
| Run everything | `rehearse` or `rehearse all` | Local, then engine, then server. Skips empty environments. |
| Test logic offline | `rehearse local` | Runs each file with Lune or your configured runner. |
| Check modules in Roblox | `rehearse engine` | Starts a fresh execution for each file. |
| Check game startup | `rehearse server` | Shares one running Team Test server across files. |
| Create a template | `rehearse init` | Creates test folders and a config in the current directory. Refuses to overwrite an existing config. |
| Set up a key | `rehearse auth` | Prints a Creator Dashboard link for the test universe. |
| Preview discovery | `rehearse list` | Reports paths and environments. |
| Check setup | `rehearse doctor` | Checks tools, settings and credential presence offline. It cannot verify permissions. |

> [!IMPORTANT]
> Engine and server runs **change the editable test place**. Use a [separate private test universe](remote.md) with a restricted key. Both environments use the same unpublished revision within a run.

## Select files

```sh
rehearse list --filter inventory
rehearse local --filter Coins --filter Shop
rehearse engine --timeout 120
```

Filters match any supplied substring anywhere in a path, ignoring case. Flags can precede or follow the command. Empty selections yield an empty list, a doctor warning, or exit code 2 for a run.

| Environment | Default patterns |
| --- | --- |
| Local | `tests/local/*.luau`, `tests/lune/*.luau` |
| Engine | `tests/engine/*.luau`, `tests/cloud/*.luau` |
| Server | `tests/server/*.luau` |

Each environment sorts and deduplicates its paths. Keep helpers in subdirectories to exclude them from the default patterns.

## Project settings

Rehearse walks up to the first directory containing `rehearse.toml`, `tests`, or `.git`. With `--config path/to/test.toml`, the config's directory becomes the project root. Build commands and test patterns use that root. An explicit `--env-file` path starts from the directory where you ran the command.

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

Each `include` replaces the defaults for that environment. Use `[]` to disable one. Only local accepts a custom runner. Commands run directly as argument arrays. A nonzero exit fails the file.

**Upgrading from 0.1?** Unknown TOML settings now fail validation. Remove obsolete keys before upgrading, or migrate to the supported `[auth]` settings for [1Password CLI](remote.md#1password-cli-auth). Repeated filters now select the union of matches.

## Private test targets

Keep the [build command](remote.md#choose-a-build) in Git. Set positive integer `universe` and `place` under `[roblox]` or supply `ROBLOX_UNIVERSE_ID` and `ROBLOX_PLACE_ID` privately. Provide both IDs together in one source. Split pairs and conflicting nonzero settings stop the run before upload. You can supply `ROBLOX_API_KEY` through the environment, `--env-file`, or optional `[auth]` 1Password CLI configuration. See [credentials and test IDs](remote.md#credentials-and-test-ids).

## Run options

| Flag | Effect |
| --- | --- |
| `--keep-going` | Continue after test failures. Infrastructure failures still stop the run. |
| `--timeout 120` | Override the per-operation deadline in seconds. Default 90, range 1–86400. |
| `--verbose` | Include successful test output. Failure output is shown by default. |
| `--no-color` | Disable terminal colors. Also accepts the NO_COLOR environment variable. |
| `--json` | Emit a [machine-readable report](ci.md#read-the-report). |
| `--help`, `-h` | Show usage. Try `rehearse help server` for a specific command. |
| `--version` | Print the installed version. |

## Maintaining Rehearse

[Contributing](../CONTRIBUTING.md) · [Execution decisions](decisions/execution.md) · [Git workflow](maintenance/git-workflow.md) · [Releases](maintenance/releases.md) · [Security](../SECURITY.md)
