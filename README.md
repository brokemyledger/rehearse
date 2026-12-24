<p align="center"><img src="icon.svg" width="104" alt="Spotlight"></p>

# Rehearse

Run Luau tests on Linux, in the Roblox engine, or on a running Team Test server. No Studio session required.

## Install with Rokit

Add the pin to your game’s `rokit.toml` under the existing tools section.

```toml
[tools]
rehearse = "brokemyledger/rehearse@0.2.0"
lune = "lune-org/lune@0.11.2"
```

Run `rokit install` and `rehearse --version`. Linux x86-64 and ARM64 are supported. Lune is needed only for the default local runner. Team Test uses a beta Roblox API. Use a disposable private experience.

## Try it locally

With Go 1.27.5 and [Lune](https://lune-org.github.io/docs/) on your PATH, run these commands from this checkout.

```sh
# Rokit users can install the example pin with (cd examples/minimal && rokit install)
go build -o rehearse .
./rehearse local --config examples/minimal/rehearse.toml
```

Install the current checkout with `go install .` and put your Go binary directory on PATH. Check `command -v rehearse` if you have another installation.

In a trusted game project, put standalone Luau scripts in `tests/local`. A failed assertion must cause the runner to exit nonzero.

```sh
rehearse list
rehearse local --filter Inventory
rehearse doctor
rehearse --json
```

## Choose where to run

| Command | Default files | What happens |
| --- | --- | --- |
| `rehearse local` | `tests/local/*.luau`, `tests/lune/*.luau` | One Lune process per file |
| `rehearse engine` | `tests/engine/*.luau`, `tests/cloud/*.luau` | One fresh Roblox execution per file |
| `rehearse server` | `tests/server/*.luau` | Files share one running Team Test server |
| `rehearse` | All discovered files | Local first, then one build and one unpublished save for both remote environments |

**Remote runs change the editable test place.** Use a separate test universe and restrict the key to it. Never use production or staging. Rehearse never requests publication. A running server has no interactive players.

## Set up Roblox

1. Run `rehearse init` in the project root. Existing config files are preserved.
2. Edit `rehearse.toml` with a test build. Supply your [private test IDs](docs/index.md#private-test-targets) through the environment or local configuration. See [Rojo](examples/rojo/rehearse.toml) and [Rogen](examples/rogen/rehearse.toml).
3. Run `rehearse auth` for a Creator Dashboard link. Review the target and permissions. Supply the key through `ROBLOX_API_KEY`.
4. Add a remote script. Raise an error on failure and explicitly `return true` on success. In Team Test, frameworks can use an [entry script like this TestService example](examples/testservice/tests/server/Example.luau).
5. Run `rehearse doctor`, then `rehearse engine` or `rehearse server`.

See the [CLI guide](docs/index.md), [security policy](SECURITY.md), [contributing guide](CONTRIBUTING.md) and [MIT license](LICENSE).
