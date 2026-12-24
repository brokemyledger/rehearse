# Security

Report vulnerabilities through [private reporting](https://github.com/brokemyledger/rehearse/security/advisories/new). Remove secrets and private identifiers from reports.

Run reviewed projects only. Project commands have your OS access and can read files, including local dotenv files. Removing selected variables from child environments provides no sandbox. Never provide credentials to untrusted pull requests.

Restrict a dedicated key to one disposable testing universe. Grant universe-places:write and universe.place.luau-execution-session read and write. Omit universe:publish. Verify every selection in [Creator Dashboard](https://create.roblox.com/docs/cloud/auth/api-keys), including the target universe. A wrong target can overwrite editable content before the runtime guard runs.

Prefer a secret manager injecting ROBLOX_API_KEY for the command. An explicit `--env-file .env` takes precedence and supplies the key and optional ROBLOX_UNIVERSE_ID and ROBLOX_PLACE_ID without falling back to the shell. Logs can contain arbitrary test output. Keep secrets out of scripts and review logs before sharing. Keep plaintext files private, ignored by Git and outside build inputs. Never paste a key in an issue or command argument. Revoke exposed keys and replace them.
