# Changelog

Human-only (rank H). Agents skip this file unless asked about version history.

## [Unreleased]

### Fixed
- The receive page Android button uses the same version as the Android package (0.1.3). Restart the Windows app so a new session shows that name.
- The camera button opens the built-in webcam when a virtual camera (such as EOS Webcam Utility) would otherwise stay black.
- The Android Internet link no longer asks `[::1]` for DNS. Download the 0.1.3 APK to get that fix.

### Added
- Windows: **Scan QR with camera** shows the webcam in the window and reads a QR while the button is on. Turning the button off stops the camera.
- Android: a blocked campus Wi‑Fi session uses Internet link. The download-button APK is this build (0.1.2).

### Fixed
- Internet link retries when cloudflared exits before a hostname, then shows cloudflared’s reason. `api.trycloudflare.com` is not used as the QR.

### Changed
- On campus / locked Wi‑Fi the Windows app turns Internet link on by itself. The phone scans the https QR.

### Added
- Design lock from grilling: Android + Windows local transfer, sender-hosts, zero-install browser receive, PC-as-receiver priority.
- AIDit-doc corpus (`project.md` + `docs/project/*`).
- Go session core (`core/`) with join-code AES-GCM crypto, multi-file + zip, install routes.
- Fast vanilla receive page (`web/receive`).
- Wails Windows GUI (`apps/windows`) → `bin/ComPhone.exe`.
- Kotlin Android sender + native receive/remember (`apps/android`).
- Build helpers: `scripts/build-windows.ps1`, `scripts/build-android.bat`.
- **Internet link** via Cloudflare quick tunnel for campus / ChulaWiFi-style locked Wi‑Fi.
- In-session **Windows / Android install** download links when `artifacts/` is populated.

### Notes for operators
- Prefer same Wi‑Fi when safe; on public/guest networks use sender hotspot.
- New PC: open the join URL + code in the browser — no app install required for the first receive.
- Optional: download the app from the receive page after placing binaries in `artifacts/`.
- Android APK build requires Android Studio/SDK on this machine.
- Automated tests: `powershell -File scripts/run-tests.ps1` (see [Test checklist](docs/project/12-test-checklist.md)).
