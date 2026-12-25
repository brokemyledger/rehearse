# Execution decisions

## Linux and Go

A static Linux binary keeps installation independent of a language runtime. GoReleaser packages x86-64 and ARM64 for Rokit. Verify installation on each platform before claiming support.

## Framework boundary

Commands describe where code runs. Local runners own their exit status. Remote entry scripts own assertions and must return true. A completed request can contain failing tests. Check framework counts and reject empty suites in the entry script. Rehearse reports file outcomes.

## Revision isolation

Concurrent saves can change the latest revision between upload and execution. Require a confirmed unpublished revision for the requested place. Pin both environments to it, verify server identity and prefix scripts with a runtime guard. Never fall back to latest. The guard shares a source line with the first statement to preserve line numbers and leading Luau directives. Columns on that line can shift.

## Credentials and release authority

Use a fixed Open Cloud origin, reject redirects and keep credential handling minimal with no third-party secret SDKs. Explicit `ROBLOX_API_KEY` and `--env-file` values always take precedence over optional `[auth]` configuration. Native 1Password support shells out directly to the official `op read` CLI without adding a generic provider abstraction, validates `op://` references strictly before execution, retrieves secrets only when remote tests run, and keeps `rehearse doctor` completely offline. Project config can execute arbitrary commands and specify secret references; trust the checkout before running it and scope service accounts to disposable test vaults. Separate ordinary CI from release credentials and require a deliberate publication decision.
