# Changelog

## Unreleased

## 0.2.1

- Keep the runtime guard ahead of user code with mixed line endings.
- Provide both private target IDs together in TOML, in the environment or in the explicit dotenv file. Split pairs now fail before upload.
- Retrieve partial task logs after polling timeouts, label truncated logs and preserve Roblox error details.

## 0.2.0

- Fetch engine and server logs on failure or with `--verbose`. Preserve Luau source lines and leading directives.
- Supply test IDs separately through `ROBLOX_UNIVERSE_ID` and `ROBLOX_PLACE_ID`. Conflicting targets stop before upload.
- Reject unknown TOML keys. Remove unsupported prototype sections before upgrading.
- Improve offline diagnostics, timeouts, output indentation and command help. Repeat `--filter` to match any pattern. Human error diagnostics now use stderr.

## 0.1.0

- Run Luau tests locally, in fresh Roblox engine sessions, or on a shared Team Test server without Studio.
- Save one unpublished build per run and pin both remote environments to its revision.
- Discover and filter test files, check setup offline and emit JSON reports for CI.
- Install on Linux x86-64 or ARM64 with Rokit. Pin `rehearse = "brokemyledger/rehearse@0.1.0"` in the tools section.

Use a disposable private testing universe. Remote runs change the editable place. Team Test is a Roblox beta. See the [quickstart](https://github.com/brokemyledger/rehearse/tree/v0.1.0#readme).
