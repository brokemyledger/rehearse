# Contributing

Open one focused pull request per change. Use a Conventional Commit title such as `fix: stop pending servers after timeout`. The squash title becomes permanent history. Explain the behavior change and what you verified. Redact credentials, private identifiers and personal paths.

Run `gofmt -w *.go`, `go mod tidy -diff`, `go vet ./...` and `go test -race ./...`. Add offline regression coverage. Update the [guide](docs/index.md) with user-visible changes. Keep public flags, config, JSON and exit codes compatible or document a migration. See [maintenance](docs/maintenance/releases.md) for release checks.

## Build from source

From the checkout with the Go version in `go.mod` and Lune on PATH, run the example without contacting Roblox.

```sh
go build -o rehearse .
./rehearse local --config examples/minimal/rehearse.toml
```

Rokit users can install the example's pinned Lune with `(cd examples/minimal && rokit install)`. To install from your checkout, run `go install .` and put your Go binary directory on PATH. Check `command -v rehearse` if you have multiple installations.
