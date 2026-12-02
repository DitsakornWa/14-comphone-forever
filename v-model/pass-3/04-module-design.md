# 04 - Module design

Workflow version: test-4
Pass: 3

## The modules

- `core/netutil` formats the address, splits a four-character code, and drops `http://` for the typeable form.
- `core/session` creates a four-character code and skips a Windows file under 500000 bytes.
- `core/host` returns the typeable address with the session result.
- `core/version` is `0.1.6`, code `7`.
- `SessionHttpServer` matches the address rules and refuses a Windows file that is not a real program.
- `SessionService` copies `install/ComPhone.exe` from the package assets.
- `web/receive` labels the Windows button with the version.
- The Windows window shows the same short address and the paired code.
- `scripts/build-android.bat` places the built executable into the package assets before the package is built.
