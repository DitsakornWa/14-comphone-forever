# 04 - Module design

Workflow version in force: test-7
Pass: 4

## The modules

- `core/update` turns a GitHub page into `owner/name`.
- `core/version` is `0.1.7`, code `8`.
- The Windows window shows the version, the box, and the Update button, and passes the box text to `ApplyUpdate`.
- The Android screen shows the same three controls. `GithubUpdate.repoFromPage` reads the box, and `fetchLatest` asks that repository.
