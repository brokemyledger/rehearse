# Rehearse

Read [contributing](CONTRIBUTING.md) and [security](SECURITY.md). Follow the [guide](docs/index.md) to relevant knowledge before changing behavior.

- Preserve unpublished saves, revision checks, explicit remote success and cleanup on every path.
- Use fake HTTP responses for routine verification. Live checks require explicit approval and a disposable test experience.
- Review the diff and add regression coverage. Obtain independent review for credentials, remote writes and publishing changes.
- Update the smallest relevant document. Record lasting design choices under docs/decisions and verified platform behavior under docs/knowledge. Link new pages from the guide.
- Keep examples anonymous. Never commit secrets, personal setup or raw session transcripts.
- Use pull requests following [Git workflow](docs/maintenance/git-workflow.md). Release publication requires explicit authorization.
