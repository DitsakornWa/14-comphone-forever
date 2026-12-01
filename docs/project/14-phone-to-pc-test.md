# Phone → PC test (browser receive)

← [sub-project.md](../../sub-project.md)

## Goal

Phone **sends** (Android app hosts). PC **receives** in Edge/Chrome — no ComPhone install on the PC.

## Build / install the Android app (once)

1. Install [Android Studio](https://developer.android.com/studio).
2. Open folder `apps/android`.
3. Let it install SDK + create Gradle wrapper if asked.
4. Copy `local.properties.example` → `local.properties` and set `sdk.dir=...` if needed.
5. Run on a USB device, or:
   ```text
   scripts\build-android.bat
   ```
   then sideload `artifacts\ComPhone.apk`.

Enable **Install unknown apps** only for the app you use to open the APK (Files, Chrome, etc.) — you do not need to turn off Play Protect globally. Builds are signed with a stable project key so a newer APK from a session installs as an **Update** over an older ComPhone.

## Network (important)

Best for this direction:

1. Phone turns on **Personal hotspot**.
2. PC joins that hotspot Wi‑Fi.
3. Phone app starts the session (hosts on the phone).
4. On PC, open the URL the phone shows (often `http://192.168.43.1:8765/?code=...`).

Same home Wi‑Fi also works if both can see each other (no AP isolation).

## Steps

1. On phone: open **ComPhone** → Choose files (3–4 mixed) → **Start session**.
2. Note **join code** + URL (and QR if you want).
3. On PC: Edge/Chrome → paste the **one link** from the phone (e.g. `http://192.168.43.1:8765/8Z88HV`) — code is in the URL.
4. Click **Join** (code is pre-filled).
5. Download one file and **Download all as zip**.
## If Join shows “Failed to fetch”

- You opened `localhost` on the PC — use the full link from the phone (e.g. `http://192.168.43.1:8765/8Z88HV`).
- On Windows-hosted sessions, try the alias `http://comphone.local:8765/CODE` if the IP link fails.
- PC and phone are not on the same network — use phone hotspot.
- Reinstall the latest `artifacts\ComPhone.apk` (v0.1.1+) so the phone server includes CORS and browser-safe downloads.

## If the PC cannot open the page

- Confirm PC is on the phone hotspot (or same LAN).
- Use the IP shown in the Android app, not an old one.
- Phone screen must stay on; session runs as a foreground service.
- Disable VPN on phone/PC for the test.

## See also

- [Bootstrap UX](05-bootstrap-ux.md)
- [How to run](11-how-to-run.md)
