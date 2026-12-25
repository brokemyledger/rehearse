# Verification and releases

1. From a clean checkout run the [contributor checks](../../CONTRIBUTING.md), actionlint and `goreleaser release --snapshot --clean`. Check both archives and execute the unpacked binary on matching Linux hosts.
2. With separate authorization, use an isolated private universe. Check an intentional failure, wrong target rejection, two concurrent saves with distinct markers, Team Test interruption and shutdown. Confirm the published game never changed. Keep live credentials outside pull request workflows.
3. Prepare a release PR with an exact heading such as `## 0.1.0` in CHANGELOG.md. Use semantic versions and explain breaking changes. Wait for CI and review.
4. Dispatch Prepare a release from main with the reviewed version. This builds an attested draft. Check its commit, release notes, archive contents and SHA-256 checksums. Publish only after approval. Never replace a published artifact.
5. In a fresh project with no existing launcher, pin the published version in rokit.toml under [tools] as `rehearse = "brokemyledger/rehearse@0.1.0"` (substitute the real version). Run `rokit install`, `command -v rehearse`, `rehearse --version` and the minimal example. Report any platform gaps. Fix faulty releases in a new patch.

## Writing release notes

The workflow copies everything under the exact version heading in [the changelog](../../CHANGELOG.md) until the next `## ` heading. The same text appears on GitHub Releases.

- Lead with any required upgrade steps. Give each highlight a **short bold label.** Follow it with one sentence about what users can do or what changed.
- Keep warnings visible. Put extra fixes, pull requests and the version comparison inside a **Full changelog** disclosure when needed. Use absolute links so they work on both pages.
- Check the extracted notes in the draft. After publication, update the [quickstart](../quickstart.md) pin and verify it from a fresh project.
