<p align="center">
  <img src="docs/assets/stage.svg" width="100%" alt="Rehearse — Roblox testing CLI">
</p>

<p align="center"><strong>Run Luau tests locally, in the Roblox engine, or on a Team Test server.</strong><br>
One command from your terminal or CI. No Studio session required.</p>

<p align="center">
  <a href="#quickstart"><img alt="Quickstart" width="140" src="docs/assets/start.svg"></a>
  <a href="docs/index.md"><img alt="CLI guide" width="140" src="docs/assets/guide.svg"></a>
  <a href="https://github.com/brokemyledger/rehearse/releases/latest"><img alt="Downloads" width="140" src="docs/assets/release.svg"></a>
</p>

## Quickstart

You can run your first test on Linux without a Roblox account or API key.

**1. Pin the tools.** Add these entries to your project's [Rokit](https://github.com/rojo-rbx/rokit) manifest, `rokit.toml`. Reuse the existing `[tools]` section if you have one.

```toml
[tools]
rehearse = "brokemyledger/rehearse@0.2.0"
lune = "lune-org/lune@0.11.2"
```

**2. Write a test.** Save this as `tests/local/Score.luau`. If you already have standalone suites in `tests/lune/`, skip this step.

```luau
local function score(hits, misses)
    return math.max(0, hits * 10 - misses * 5)
end

assert(score(3, 1) == 25, "A miss should cost five points")
assert(score(0, 2) == 0, "Scores should never go negative")
```

**3. Run it.** From the project directory, install the pinned tools and run every local suite.

```sh
rokit install
rehearse local
```

```text
RUN tests/local/Score.luau
PASS tests/local/Score.luau (42ms)
1 passed, 0 failed, 0 skipped
```

## Choose where to test

| Command | Use it for | What runs |
| --- | --- | --- |
| `rehearse local` | Scoring, inventory, state machines | One [Lune](https://lune-org.github.io/docs/) process per file by default |
| `rehearse engine` | Loading game modules and checking the built place | One fresh Roblox execution per file |
| `rehearse server` | Startup, physics and [TestService](examples/testservice/tests/server/Example.luau) | A shared Team Test server with no interactive players |

Run **`rehearse`** to try all discovered files in that order. Both remote environments share one build and one unpublished revision. Each run checks its own version, even when two branches test at once.

> [!IMPORTANT]
> Remote runs **change the editable test place**. Use a separate private test universe with a restricted key. Keep production and staging separate. [Set up remote testing →](docs/remote.md)

## Everyday commands

```sh
rehearse list                              # See which files will run
rehearse local --filter Score              # Focus on one feature
rehearse local --keep-going --verbose      # See every suite's output in CI
rehearse doctor                            # Check setup offline
rehearse server --json                     # Get one structured report
```

## Explore

[CLI guide](docs/index.md) · [CI and JSON](docs/ci.md) · [Examples](examples) · [Troubleshooting](docs/knowledge/roblox.md)

[Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE)

Linux x86-64 and ARM64 · [Build status](https://github.com/brokemyledger/rehearse/actions/workflows/ci.yml) · [Report a bug](https://github.com/brokemyledger/rehearse/issues/new/choose)
