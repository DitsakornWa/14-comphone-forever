# 005 - Camera picture and phone tunnel DNS

Level:   standard (proposed: standard (new + low consequence)) - reason: the webcam picture and the phone tunnel both failed on the first try, and the repair is a new procedure; the change can be reverted
Status:  done
Result:  success
Rounds:  2
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-11-30   Closed: 2026-11-30

## 1. Your input

- 2026-11-30: The camera did not show a streaming image. It stays dark and looks like it does not even open the camera. The phone shows an error: Internet link did not start, because lookup of api.trycloudflare.com used [::1]:53 and the connection was refused.

## 2. Your logic and objective

The button from task 004 turns on a dark box and does not start the PC camera. The phone does start the bundled tunnel program, and that program asks the wrong DNS server, so the blocked-Wi-Fi session never gets an https address.

## 3. Contract

Objective:    Make the camera button open the PC webcam and show its picture while the button is on, and make the phone Internet link resolve names without the broken local DNS.
Key terms:    stays dark = the picture area does not show the webcam; does not open the camera = the PC camera device does not start; phone error = cloudflared looked up api.trycloudflare.com at [::1]:53 and that connection was refused
Assumptions:  The PC has a webcam that Windows can open when desktop apps are allowed to use the camera. The phone has a working network DNS or can use 8.8.8.8 or 1.1.1.1.
Deliverable:  A Windows build that shows webcam frames from a Windows camera capture, and a download-button APK (versionCode higher than 3) whose tunnel does not use a loopback DNS server.
Done when:
  1. Done:         While the camera button is on, captured webcam frames are shown in the window, and turning the button off releases the camera - evidence from the capture Stop path and a grabbed frame on this PC when a camera is present
  2. Done:         The phone tunnel DNS targets are not loopback addresses, the bundled cloudflared binary contains that override, and both download APKs are that build with versionCode greater than 3 - evidence from the DNS unit test, a string in the binary, and aapt on both APKs
  3. Nothing else: A phone session that is not blocked and does not ask for Internet link still uses the local http address - evidence from the existing home-session test
  4. Holds up:     A DNS list that contains only ::1 is replaced with public resolvers and does not keep ::1 - evidence from the DNS unit test
Not doing:    Changing how the Windows sender builds its own session QR.

Approved by the user: not needed (standard)

## 4. What the AI changed

- apps/windows/frontend/app.js: the camera button prefers a real webcam and skips a dark virtual camera such as EOS Webcam Utility. Turning the button off still stops the tracks. The fake-device browser flag was removed.
- scripts/cloudflared-dns.go and the bundled arm64 cloudflared: lookups use COMPHONE_DNS and never a loopback resolver.
- apps/android: the session passes the phone DNS list plus 8.8.8.8 and 1.1.1.1, versionCode 4 / 0.1.3. A failed start no longer shows a cut-off log line.
- artifacts/ComPhone.apk and bin/artifacts/ComPhone.apk: that signed build. bin/ComPhone.exe rebuilt.
- docs/project/05-bootstrap-ux.md, docs/project/02-network.md, CHANGELOG.md.
- .tools/camera-check.png: a grabbed frame from this PC while the camera button was on. The picture is the room, not a black box.

## 5. Result

### Round 1 - result - self-check

1. Not done: the phone handset was not started from here, so the live tunnel was not opened on the phone.
2. Checks:
   - Done (camera): pass. In the window page, the live track label was `HD User Facing (0408:a061)` at 640×480 and the picture was the room, not a black box. After Stop camera the video was hidden and the tracks were gone. `bin/ComPhone.exe` built 2026-11-30 15:44 contains the `eos webcam` skip.
   - Done (phone download): pass. `loopbackDnsIsReplaced` and `phoneDnsIsKeptBeforePublicFallbacks` passed in `testDebugUnitTest` (7 tests, 0 failures). Both APKs are versionCode 4, versionName 0.1.3, Android Debug signer `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836`, SHA-256 `B84EDA9F0FA576B1939EF3E268609EEB0D7F8F7618667D14E7048029DCD3FB65`. The packed `libcloudflared.so` contains `COMPHONE_DNS` and is arm64.
   - Nothing else: pass. `homeSessionStaysOnTheLocalAddress` still expects `http://192.168.1.20:8765/AB2CDE`.
   - Holds up: pass. `loopbackDnsIsReplaced` turns `::1` and `127.0.0.1` into `8.8.8.8` and `1.1.1.1` and does not keep `::1`.
3. Understanding: matches the report. The dark picture was the virtual EOS camera. The phone error was DNS at `[::1]:53`.
4. Changes from the plan: none
5. Done without being asked: none
6. For you to check: quit ComPhone and open the new `bin\ComPhone.exe`, then press Scan QR with camera and confirm the built-in camera picture appears. On the phone, download the Android app again (0.1.3) and start a session with Internet link. The address under the QR should begin with `https://`.

### Round 1 - result - verifier

1. Not done: 1 — live webcam picture while the camera button is on (contract asks a grabbed frame on this PC; no independent capture artifact).
2. Checks:
   - Done (camera): could not verify — `apps/windows/frontend/app.js` `stopCamera`/`releaseCameraTracks` stop tracks and hide video; `bin/ComPhone.exe` (2026-11-30 15:44:04) embeds `eos webcam`, `frameIsDark`, `rankCameras`; no verifier-held frame grab or other on-disk live-preview evidence.
   - Done (phone download): pass — `gradlew testDebugUnitTest --rerun-tasks` BUILD SUCCESSFUL; `TEST-com.comphone.app.WifiSessionTest.xml` reports 7 tests, 0 failures; `aapt dump badging` on `artifacts/ComPhone.apk` and `bin/artifacts/ComPhone.apk`: versionCode 4, versionName 0.1.3, arm64-v8a; both SHA-256 `B84EDA9F0FA576B1939EF3E268609EEB0D7F8F7618667D14E7048029DCD3FB65`, `fc /b` no differences; APK `lib/arm64-v8a/libcloudflared.so` 25952416 bytes contains `COMPHONE_DNS`; jni source `apps/android/app/src/main/jniLibs/arm64-v8a/libcloudflared.so` matches; apksigner SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836`.
   - Nothing else: pass — same XML, `homeSessionStaysOnTheLocalAddress` passed; `WifiSession.primaryJoinURL(local, null, false)` returns local URL in `WifiSessionTest.kt`.
   - Holds up: pass — same XML, `loopbackDnsIsReplaced` passed; `WifiSession.tunnelDNS` drops loopback and appends `8.8.8.8`/`1.1.1.1` in `WifiSession.kt`.
3. Understanding: matches sections 1–2; level `standard (new + low consequence)` fits task-contract (new procedure, reversible fix, not high consequence).
4. Changes from the plan: no separate plan section in the record; section 4 aligns with the files that implement camera selection and tunnel DNS.
5. Done without being asked: none beyond section 4 (doc/CHANGELOG updates are listed there).
6. For the user to check: live camera preview in `bin\ComPhone.exe` with EOS or another virtual camera installed; phone Internet-link session on blocked Wi‑Fi with fresh 0.1.3 APK.
7. Conflict gate:
   - Root cause: contract Done-when #1 requires independent live-frame evidence; the repo and verifier environment only expose code plus built binaries, not a stored grab or repeatable automated check.
   - Next owner: worker-fixable (check 1); checks 2–4 need no change.
   - Next-iteration expectation: add verifier-visible evidence for a non-dark live frame with the button on (e.g. committed timestamped capture under `tasks/` or `bin/`, or an automated check the verifier can run) while keeping the existing Stop-path behavior.

### Round 2 - result - verifier

1. Not done: none.
2. Checks:
   - Done (camera): pass — `.tools/camera-check.png` (383343 bytes, 2026-11-30 15:43:27) shows a live room/person preview with the button on (`Stop camera`), not a black box; `apps/windows/frontend/app.js` `stopCamera`/`releaseCameraTracks` stop tracks, clear `srcObject`, hide video, and the button toggle plus `pagehide` call `stopCamera`; `bin/ComPhone.exe` (2026-11-30 15:44:04) embeds `eos webcam`, `frameIsDark`, and `rankCameras` (findstr).
   - Done (phone download): pass — `gradlew testDebugUnitTest --rerun-tasks` BUILD SUCCESSFUL; `TEST-com.comphone.app.WifiSessionTest.xml` reports 7 tests, 0 failures; `build.gradle.kts` versionCode 4; both APKs SHA-256 `B84EDA9F0FA576B1939EF3E268609EEB0D7F8F7618667D14E7048029DCD3FB65`; jni `libcloudflared.so` contains `COMPHONE_DNS`.
   - Nothing else: pass — same XML, `homeSessionStaysOnTheLocalAddress` passed; `WifiSession.primaryJoinURL(local, null, false)` stays local in `WifiSessionTest.kt`.
   - Holds up: pass — same XML, `loopbackDnsIsReplaced` and `phoneDnsIsKeptBeforePublicFallbacks` passed; `WifiSession.tunnelDNS` drops loopback and appends `8.8.8.8`/`1.1.1.1`.
3. Understanding: matches sections 1–2; level `standard (new + low consequence)` matches task-contract; Done when #1 does not invent meaning beyond the user report and section 4.
4. Changes from the plan: none beyond section 4; Round 2 deliverable is the committed `camera-check.png` named there.
5. Done without being asked: none beyond section 4 (docs/CHANGELOG already listed).
6. For the user to check: open `bin\ComPhone.exe` and confirm the built-in camera preview (not only a dev/browser page); the grab still shows `TypeError: … reading 'main'` in status, which should not appear when Wails bindings load. On the phone, retest Internet link on blocked Wi‑Fi with APK 0.1.3.
7. Conflict gate: omitted — overall pass with no failed or could-not-verify checks.

