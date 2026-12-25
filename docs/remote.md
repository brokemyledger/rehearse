[Quickstart](quickstart.md) · [CLI guide](index.md) · **Roblox setup** · [CI and JSON](ci.md) · [Troubleshooting](knowledge/roblox.md)

# Run tests on Roblox

> [!WARNING]
> Use a **disposable private testing universe**. Every remote run saves an unpublished revision, changing the editable place. Never use production or staging. Places in one universe share persistent data.

## Choose a build

Run `rehearse init` at the root of a trusted project. It recognizes `test.rogen.json` and `test.project.json`. Review the generated settings. Ensure the build excludes production startup scripts and uses mock services.

Pick one build option in `rehearse.toml`.

**Rojo** · [Example](../examples/rojo/rehearse.toml)

```toml
[build]
command = ["rojo", "build", "test.project.json", "-o", "{output}"]
```

**Rogen** · [Example](../examples/rogen/rehearse.toml)

```toml
[build]
command = ["rogen", "build", "test", "-o", "{output}"]
```

**Existing binary place**

```toml
[build]
place = "build/test.rbxl"
```

## Credentials and test IDs

1. Provide `ROBLOX_UNIVERSE_ID` and `ROBLOX_PLACE_ID` in your environment. Alternatively, `init --universe … --place …` writes IDs into TOML. Unfilled zero placeholders block remote runs.
2. Run `rehearse auth`. Review the test universe and [minimum permissions](../SECURITY.md) in Creator Dashboard before generating the key. Skip this step if you already have a restricted key.
3. Supply `ROBLOX_API_KEY` via your environment, `--env-file`, or optional 1Password CLI configuration below. Check your setup with `rehearse doctor`.

### 1Password CLI (`[auth]`)

To retrieve `ROBLOX_API_KEY` automatically without wrapping commands in `op run`, add `[auth]` to `rehearse.toml` ([example](../examples/1password/rehearse.toml)):

```toml
[auth]
provider = "1password"
reference = "op://Vault/Item/credential"
```

- **Precedence.** An explicit `ROBLOX_API_KEY` in the environment or in `--env-file` always takes precedence over `[auth]`. If `--env-file` supplies only `ROBLOX_UNIVERSE_ID` and `ROBLOX_PLACE_ID`, Rehearse still resolves the key through `[auth]` without falling back to shell variables.
- **Lazy retrieval.** Rehearse only calls `op read` when a remote command (`engine`, `server`, or `all` with remote tests) actually needs a key. `list`, `local`, `auth`, and `doctor` never retrieve secrets.
- **Interactive sessions and service accounts.** Rehearse works with 1Password desktop app integration, `op signin` sessions, and `OP_SERVICE_ACCOUNT_TOKEN` (or Connect). Set `OP_ACCOUNT` if you have multiple 1Password accounts configured.
- **Offline checks.** `rehearse doctor` validates `[auth]` syntax and checks that `op` is on `PATH` without reading secrets.
- **Trust boundary.** Review `[auth]` before running remote commands in an untrusted repository, and scope any service account token to a dedicated vault containing only disposable test credentials. See [Security](../SECURITY.md).

<details>
<summary>Using a private dotenv file instead</summary>

Keep the file outside your repository and build inputs. Replace the placeholders.

```dotenv
ROBLOX_UNIVERSE_ID=your-test-universe
ROBLOX_PLACE_ID=your-test-place
ROBLOX_API_KEY=your-test-key
```

```sh
rehearse doctor --env-file ../private.env
rehearse server --env-file ../private.env
```

The file replaces the shell environment for these three values. Rehearse never loads it automatically.

</details>

## Write a remote check

Save this as `tests/server/Startup.luau`.

```luau
--!strict
local RunService = game:GetService("RunService")
assert(RunService:IsRunning(), "Expected a running test server")
return true
```

Run `rehearse server --verbose`. Rehearse builds the place, saves it once, checks the exact revision, starts Team Test, runs the file and requests shutdown. Use `tests/engine/` with `rehearse engine` for checks that load modules without running the game.

- **Success** requires an explicit boolean `return true`. Check framework results before returning. See the [TestService example](../examples/testservice/tests/server/Example.luau).
- **Isolation** differs by environment. Each engine file starts fresh. Server files share state. Neither mode supplies interactive players.
- **Persistence** spans versions. Use the injected Luau local `REHEARSE_RUN_ID` plus a case identifier for unique test keys, and clean up test records.

[Understand server errors and rate limits →](knowledge/roblox.md)
