# Git and pull request workflow

Repository-specific Git rules that override generic user defaults.

## Pull requests and merging

- **Squash-only linear history on `main`:** This repository allows squash merges only (merge commits and rebase merges are disabled on GitHub). Never use merge commits on `main`.
- **PR title is the permanent commit subject:** GitHub squashes with `PR_TITLE` and a blank body (`type: short description (#N)`). Ensure the PR title follows Conventional Commits before merging.
- **PR description format:** Follow [.github/pull_request_template.md](../../.github/pull_request_template.md) (`## Change` and `## Verification`). Redact private IDs, personal paths, and credentials.
- **Branch history and cleanup:** Keep commits focused while working; avoid rewriting or force-pushing branch history unless explicitly requested since GitHub squashes on merge. Remote branches auto-delete on merge; delete the local branch and worktree afterward.
- **Authorization:** Merging pull requests and publishing release tags (`vX.Y.Z`, see [releases](releases.md)) both require explicit approval.
