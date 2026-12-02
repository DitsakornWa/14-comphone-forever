# 06 - Unit testing

Workflow version in force: test-7
Pass: 4

## Result

Pass, against the module design.

`go test ./core/update/ -count=1` passed. The page `https://github.com/DitsakornWa/14-comphone-forever/` becomes `DitsakornWa/14-comphone-forever`. A page that is not GitHub is refused.

The Android test `GithubUpdateTest` passed with the same two checks.
