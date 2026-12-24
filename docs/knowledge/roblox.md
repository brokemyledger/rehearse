[Quickstart](../../README.md#quickstart) · [CLI guide](../index.md) · [Roblox setup](../remote.md) · [CI and JSON](../ci.md) · **Troubleshooting**

# Roblox behavior and troubleshooting

The Go CLI was tested on a private mock place on 2026-12-24. Two concurrent builds kept distinct markers in both environments. A failed assertion contract and an interrupted wait both resulted in acknowledged server shutdown. Recheck these observations when the Roblox APIs change.

- Use TestService registration in Team Test. One-shot execution rejects registration with TestService.Enabled false. The [example](../../examples/testservice/tests/server/Example.luau) passed on a running server.

- Engine executions could require modules and use persistent storage. Startup scripts and physics were inactive. Initialize required services in the entry file.
- Team Test ran normal scripts and physics. Submitted tasks had restricted module and storage access. Put privileged game logic in uploaded test scripts and observe readiness from the submitted check. Server readiness does not guarantee application readiness.
- Team Test returned JSON-encoded booleans. Engine returned native booleans. Keep both fixtures covered.
- A Team Create session can block saving. Close the test place in Studio and wait before retrying.
- A server may take time to register. Retry initial job lookup and deletion on temporary 404 responses. Submit tasks to the versionless job route after version-specific creation.
- On 429 responses respect Retry-After and reduce request volume. Bundle related cases in one entry file. Engine creates are limited to five per minute per owner and IP. Do not retry a lost create response blindly.
- Place versions share persistent data. Prefix records with the injected Luau local REHEARSE_RUN_ID and a case identifier. Clean up test records. Keep UI, input and client replication checks in Studio.

Review [execution endpoints](https://create.roblox.com/docs/cloud/reference/features/luau-execution.md), [save-only permission](https://create.roblox.com/docs/cloud/guides/usage-place-publishing), [TestService](https://create.roblox.com/docs/reference/engine/classes/TestService) and [data stores](https://create.roblox.com/docs/cloud-services/data-stores) when revisiting these assumptions.
