[Quickstart](../README.md#quickstart) · [CLI guide](index.md) · [Roblox setup](remote.md) · **CI and JSON** · [Troubleshooting](knowledge/roblox.md)

# CI and automation

## Run local tests on pull requests

After installing Rokit, your pinned tools and game dependencies, add this step to your GitHub Actions job.

```yaml
- name: Run local Luau suites
  run: rehearse local --keep-going --verbose
```

This runs all independent local suites and exits nonzero if any fail. No Roblox credential is required. Reserve remote runs for reviewed code in trusted jobs. Never inject credentials into untrusted pull requests.

## Read the report

```sh
rehearse list --json
rehearse local --json > report.json
```

Execution and inspection commands emit a single JSON document on stdout. Preserve the process exit code when parsing the report. This example shows selected fields from a failed run.

```json
{
  "schemaVersion": 1,
  "status": "failed",
  "summary": { "passed": 0, "failed": 1, "skipped": 0 },
  "tests": [
    {
      "environment": "local",
      "file": "tests/local/Score.luau",
      "status": "failed",
      "durationMs": 42,
      "error": "exit status 1",
      "log": "Score.luau:5: A miss should cost five points"
    }
  ]
}
```

Counts refer to entry files. Discovery returns pending entries. Runs include elapsed time and may include messages, an error, a remote revision and `serverStopped`. A missing shutdown field means no shutdown was recorded.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Command succeeded |
| 1 | A test failed |
| 2 | Invalid arguments, configuration or test selection |
| 3 | Missing prerequisite, credential or build failure |
| 4 | Remote infrastructure or shutdown failure |
| 130 | Interrupted. Check `serverStopped` as well. |

## Diagnose a failure

Human error messages go to stderr. Use `--verbose` to include logs for passing tests. Output is capped at 64 KiB per file. Remote logs are best effort, up to five pages within five seconds after completion or a local polling timeout. Inspect logs for private data before sharing them.

A client timeout cannot guarantee remote cancellation. During server creation, Rehearse allows up to five extra seconds to recover the job ID. Shutdown gets a separate two-minute deadline. A second interrupt can force exit before cleanup finishes. If creation lost its response, the server may remain until Roblox stops it for inactivity.
