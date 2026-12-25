**Quickstart** · [CLI guide](index.md) · [Roblox setup](remote.md) · [CI and JSON](ci.md) · [Troubleshooting](knowledge/roblox.md)

# Run your first local test

You can run your first test on Linux without a Roblox account or API key.

## 1. Pin the tools

Add these entries to your project's [Rokit](https://github.com/rojo-rbx/rokit) manifest, `rokit.toml`. Reuse the existing `[tools]` section if you have one.

```toml
[tools]
rehearse = "brokemyledger/rehearse@0.2.1"
lune = "lune-org/lune@0.11.2"
```

## 2. Write a test

Save this as `tests/local/Score.luau`. If you already have standalone suites in `tests/lune/`, skip this step.

```luau
local function score(hits, misses)
    return math.max(0, hits * 10 - misses * 5)
end

assert(score(3, 1) == 25, "A miss should cost five points")
assert(score(0, 2) == 0, "Scores should never go negative")
```

## 3. Run it

From the project directory, install the pinned tools and run every local suite. On a first install, Rokit asks you to trust the tools. Check the repository names above before accepting.

```sh
rokit install
rehearse local
```

```text
RUN tests/local/Score.luau
PASS tests/local/Score.luau (42ms)
1 passed, 0 failed, 0 skipped
```

To run just this file again, use `rehearse local --filter Score`.

[Explore the commands →](index.md) · [Set up a private Roblox test place →](remote.md)
