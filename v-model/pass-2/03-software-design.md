# 03 - Software design

Workflow version: test-4
Pass: 2

## Structure

- `core/update` reads the repository address, compares version names, reads a GitHub release, and downloads one file. The Windows program and the tests use this package.
- The Windows window asks that package on startup, shows the address, and offers one download button when a release is newer. A small script replaces the executable after the window closes, and copies the Android package into `artifacts` beside the executable.
- The Android screen keeps the same check in `GithubUpdate`. The repository address matches `core/update/github.txt`. The screen downloads only the Android package and hands it to the installer that is already allowed by the manifest.
- `scripts/publish-github-release.ps1` publishes the two built files as one release. The web files are not an argument of that script.
