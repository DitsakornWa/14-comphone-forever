# ComPhone spec

← [sub-project.md](../../sub-project.md)

## Product

Local wireless send/receive of files between Android and Windows. Sender hosts; receiver joins via browser or native peer.

## Session facts

| Field | Rule |
|-------|------|
| Join code | Short, human-typable; derives crypto key |
| QR payload | URL including session token / code |
| TTL | 30 minutes default |
| Files | List metadata + encrypted byte streams; optional zip |

## HTTP surface (sender host)

| Path | Role |
|------|------|
| `/` | Receive UI |
| `/api/session` | Public session metadata (no raw key) |
| `/api/files` | File list |
| `/api/files/{id}` | Encrypted file bytes (auth via join proof) |
| `/api/zip` | Optional encrypted zip of all files |
| `/install/windows` | Portable exe when bundled |
| `/install/android` | APK when bundled |

## Crypto (summary)

- Key from join code via KDF (see implementation in `core/`)
- Payload encrypted; HTTP itself is not the confidentiality layer

## See also

- [Security](03-security.md)
- [ComPhone workflow](09-comphone-workflow.md)
