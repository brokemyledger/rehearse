# Changelog

## Unreleased

## 0.3.0

- **1Password CLI authentication.** Configure `[auth]` with `provider = "1password"` and an `op://` secret reference in `rehearse.toml` to resolve `ROBLOX_API_KEY` automatically via `op read` when remote tests run.
- **Explicit credential precedence.** `ROBLOX_API_KEY` in the environment and `--env-file` still take precedence over `[auth]`, and local commands never retrieve secrets.
- **Offline diagnostics.** `rehearse doctor` validates `[auth]` configuration and `op` availability without reading secrets.
- **Subprocess isolation.** Rehearse strips 1Password session tokens (`OP_SESSION_*`) and Connect host settings from build and local test environments alongside existing Roblox and token variables.

<details>
<summary>Full changelog</summary>

- Added optional `[auth]` 1Password CLI integration supporting interactive sessions, desktop app integration, and service accounts (`OP_SERVICE_ACCOUNT_TOKEN`).
- Added strict `op://` reference validation, actionable error diagnostics, offline regression tests, and an example configuration under `examples/1password/`.

[Compare v0.2.1 → v0.3.0](https://github.com/brokemyledger/rehearse/compare/v0.2.1...v0.3.0)

</details>

## 0.2.1

- **Private test IDs.** Put both IDs together in TOML, the environment or the explicit dotenv file. Rehearse stops before upload if the pair is split.
- **Timeout logs.** When polling times out, Rehearse tries to recover partial logs, marks truncated output and keeps Roblox error details.
- **Runtime checks.** The runtime guard runs before your test even when a file mixes Windows and Unix line endings.

<details>
<summary>Full changelog</summary>

- [Redesigned quickstart and CLI guides](https://github.com/brokemyledger/rehearse/pull/3)
- [Remote target validation and timeout diagnostics](https://github.com/brokemyledger/rehearse/pull/4)

[Compare v0.2.0 → v0.2.1](https://github.com/brokemyledger/rehearse/compare/v0.2.0...v0.2.1)

</details>

## 0.2.0

- **Config upgrades.** Unknown TOML keys now stop the run. Remove obsolete sections such as `[auth]` before upgrading.
- **Roblox logs.** See engine and server logs on failure, or use `--verbose` to see them on successful runs too.
- **Private targets.** Set `ROBLOX_UNIVERSE_ID` and `ROBLOX_PLACE_ID` outside Git. Conflicting targets stop the upload.
- **Multiple filters.** Repeat `--filter` to run files matching any of the patterns.

<details>
<summary>Full changelog</summary>

- Remote tests preserve Luau source lines and leading directives.
- Human-readable errors go to stderr. Offline diagnostics, timeout handling, indentation and command help also improved.

[Compare v0.1.0 → v0.2.0](https://github.com/brokemyledger/rehearse/compare/v0.1.0...v0.2.0)

</details>

## 0.1.0

- **Linux support.** Install with Rokit on x86-64 or ARM64. See the [first release quickstart](https://github.com/brokemyledger/rehearse/tree/v0.1.0#readme).
- **Three ways to test.** Run Luau locally, in fresh Roblox engine sessions or on a shared Team Test server without Studio.
- **One build per run.** Both remote environments use the same unpublished revision.
- **CI reports.** Discover and filter files, check setup offline and export results as JSON.

> [!IMPORTANT]
> Remote runs change the editable place. Use a disposable private test universe. Team Test is a Roblox beta.
