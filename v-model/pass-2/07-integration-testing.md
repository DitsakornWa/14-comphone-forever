# 07 - Integration testing

Workflow version: test-4
Pass: 2

## Against the software design

Pass. The Windows build completed and wrote `bin\ComPhone.exe` and `artifacts\ComPhone.exe`. That build compiles the window methods that call `core/update`. The Android unit-test build compiled `GithubUpdate` together with the screen. Both sides use `DitsakornWa/14-comphone-forever`.
