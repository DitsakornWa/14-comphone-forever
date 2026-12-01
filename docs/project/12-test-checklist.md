# Test checklist

← [sub-project.md](../../sub-project.md)

Manual + automated coverage for ComPhone v1. Automate with `scripts/run-tests.ps1`.

## Checklist (operator)

| ID | Check | How |
|----|-------|-----|
| C1 | Crypto round-trip + proof | `go test ./core/crypto/...` |
| C2 | Session start / join / list / download / zip | `go test ./core/server/...` |
| C3 | Bad join code rejected | automated in C2 |
| C4 | Missing proof rejected | automated in C2 |
| C5 | Receive UI served | automated in C2 |
| C6 | Install artifact when present | automated in C2 |
| C7 | Public/guest SSID heuristic | `go test ./core/netutil/...` |
| C8 | PC→browser receive (3–4 files) | `scripts/smoke-c8.ps1` |
| C9 | Public Wi‑Fi warning in GUI | manual (Windows app) |
| C10 | Android send + QR | manual (needs device/SDK) |
| C11 | Native receive + remember | manual (Android) |

Run all automated: `powershell -File scripts/run-tests.ps1` then optionally `scripts/smoke-c8.ps1`. Latest: [Test results](13-test-results.md).

## Test cases

| Case | Given | When | Then |
|------|-------|------|------|
| TC-01 | Join code `ABCDEF` | Derive key, encrypt, decrypt | Plaintext restored |
| TC-02 | Join code `ABCDEF` | Proof token | Verifies; wrong proof fails |
| TC-03 | Active session with 2 files | POST `/api/join` correct code | 200 + proof |
| TC-04 | Active session | POST `/api/join` wrong code | 401 |
| TC-05 | Valid proof | GET `/api/files` | Lists both files |
| TC-06 | No proof | GET `/api/files` | 401 |
| TC-07 | Valid proof + file id | GET `/api/files/{id}` then decrypt | Bytes match source |
| TC-08 | Valid proof | GET `/api/zip` then decrypt | Zip contains both names |
| TC-09 | Session up | GET `/` | HTML contains ComPhone |
| TC-10 | `artifacts/ComPhone.exe` present | GET `/install/windows` | 200 octet-stream |
| TC-11 | SSID `CafeGuest` | `LooksPublicOrGuest` | true |
| TC-12 | SSID `HomeNet` | `LooksPublicOrGuest` | false |

## See also

- [ComPhone spec](08-comphone-spec.md)
- [How to run](11-how-to-run.md)
