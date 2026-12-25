package main

var commandHelp = map[string]string{
	"init":   "Create rehearse.toml and test folders here. Optional --universe and --place write private testing IDs into that file. For shared settings, supply IDs through the environment instead.",
	"auth":   "Print the Roblox key setup link for your private test universe. Review scopes before creating the key. Use ROBLOX_API_KEY, --env-file, or [auth] 1Password config.",
	"all":    "Run local, engine and server tests in order. Remote files require a private test target and save one unpublished revision. Use local for offline checks.",
	"local":  "Run each matching file with Lune or the configured local runner. No Roblox key needed. Example: rehearse local --filter Codes --keep-going",
	"engine": "Save an unpublished build and run each file in a fresh Roblox engine session. Return true on success. Use server for TestService.",
	"server": "Save an unpublished build, share one running Team Test server across matching files, then stop it. Return true on success.",
	"doctor": "Check matching files, tools and settings offline. Does not verify remote permissions. Example: rehearse doctor --env-file .env",
	"list":   "Show matching entry files without running tests. Repeat --filter to match any of several substrings. Example: rehearse list --json",
}
