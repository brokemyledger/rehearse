# Execution decisions

## Linux and Go

A static Linux binary keeps installation independent of a language runtime. GoReleaser packages x86-64 and ARM64 for Rokit. Verify installation on each platform before claiming support.

## Framework boundary

Commands describe where code runs. Local runners own their exit status. Remote entry scripts own assertions and must return true. A completed request can contain failing tests. Check framework counts and reject empty suites in the entry script. Rehearse reports file outcomes.

## Revision isolation

Concurrent saves can change the latest revision between upload and execution. Require a confirmed unpublished revision for the requested place. Pin both environments to it, verify server identity and prefix scripts with a runtime guard. Never fall back to latest. The guard shares a source line with the first statement to preserve line numbers and leading Luau directives. Columns on that line can shift.

## Credentials and release authority

Use a fixed Open Cloud origin, reject redirects and keep secret providers external. Project config can execute arbitrary commands. Trust the checkout before running it. Separate ordinary CI from release credentials and require a deliberate publication decision.
