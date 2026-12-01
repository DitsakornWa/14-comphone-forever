# ComPhone Forever

**Status:** Active. The Windows app can scan a webcam QR code. The Android app hosts a campus Internet-link session, and the download buttons serve that Android package.

**For agents:** You are inside **one** sub-project. Read this index, then open only the refs you need. Do not open sibling `NN-*` folders. Hub facts live in hub docs — link; do not copy.

**Hub index:** [../project.md](../project.md)

## Table of contents

| Ref | Summary |
|-----|---------|
| [Changelog](CHANGELOG.md) | Rank H — humans only · version history · agents skip |
| [How to run](docs/project/11-how-to-run.md) | Build and run Windows, Android, and the receive page |
| [Test checklist](docs/project/12-test-checklist.md) | Cases C1–C11 / TC-01–TC-12 and how to run them |
| [Test results](docs/project/13-test-results.md) | Latest automated suite pass and fail |
| [Phone to PC test](docs/project/14-phone-to-pc-test.md) | Manual steps: Android sends, the computer browser receives |
| [Scope](docs/project/shared/01-scope.md) | Platforms, audience, no cloud accounts |
| [Network](docs/project/02-network.md) | Wi-Fi preference, public warning, sender hotspot |
| [Security](docs/project/03-security.md) | Join-code crypto over HTTP; session expiry |
| [Roles and modes](docs/project/04-roles-modes.md) | Sender app, zero-install receive, remember peers |
| [Bootstrap UX](docs/project/05-bootstrap-ux.md) | Computer-receiver priority, QR code versus code, payloads |
| [Stack](docs/project/06-stack.md) | Go core, Wails graphical interface, Kotlin Android, light web |
| [Distribution](docs/project/07-distribution.md) | Portable and sideload; installers from the receive page |
| [ComPhone spec](docs/project/08-comphone-spec.md) | Product surface: session, routes, artifacts |
| [ComPhone workflow](docs/project/09-comphone-workflow.md) | Happy path for a send session |
| [v1 non-goals](docs/project/10-v1-non-goals.md) | Explicitly out of scope for version 1 |

## One-line glossary

- **Sender** → the device with the app that hosts the session
- **Receiver** → a browser or a native peer that joins
- **Join code** → the short secret used to derive the session key
- **Hotspot fallback** → the sender provides an access point when the local network is unsafe or broken

## Repository layout (this sub-project)

| Rank | Path | Contents |
|------|------|----------|
| **H** | `CHANGELOG.md` | Human-only version history |
| **0** | `sub-project.md`, `core/**`, `apps/**`, `web/**`, `scripts/**`, `.tools/**` | Index, program source, build scripts, and the local Go and Java toolchains |
| **O** | `output/**` | Operator reports |
| **1** | `docs/project/**` | Handoff refs |
| **1↓** | `tasks/**`, `v-model/**` | Task records and the current V-model pass. Read only the open record or one the user names |
| **2–4** | `artifacts/**` | Generated, run, and cache files |

This program does not use the hub inventory database. Isolation: [Sub-project rules](../docs/project/shared/04-sub-project-rules.md).
