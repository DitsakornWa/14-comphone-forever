# 06 - Unit testing

Workflow version: test-4
Pass: 2

## Against the module design

Pass. `go test ./core/update/ ./core/version/` passed. The Android test `GithubUpdateTest` passed. The checks cover a higher version, the same version, an older version, a release that contains both programs, a release that leaves out the Android package, and a sample release that also contains a web archive. The web archive is not kept.
