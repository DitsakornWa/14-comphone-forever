# 04 - Module design

Workflow version: test-4
Pass: 2

## Modules

- `core/update`: repository address, version comparison, release parsing, fetch, and download.
- `core/version`: the current version name stays the one file both programs already read. This pass sets it to 0.1.5, code 6.
- `apps/windows`: `GithubPage`, `CheckUpdate`, and `ApplyUpdate` on the existing window, plus the GitHub line and the download button.
- `apps/android`: `GithubUpdate` and the same line and button on the existing screen. The package installer uses the file provider path `updates/`, which was already declared.
- `scripts/publish-github-release.ps1`: sends `artifacts\ComPhone.exe` and `artifacts\ComPhone.apk` to the repository.
- `docs/project/07-distribution.md`: states the update rule.
