# 004 - Webcam QR scan and phone session on blocked Wi-Fi

Level:   standard (proposed: standard (new + low consequence)) - reason: first time the PC window uses a webcam and the phone hosts a blocked-Wi-Fi session; the change is app behavior and can be reverted
Status:  done
Result:  success
Rounds:  1
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-11-30   Closed: 2026-11-30

## 1. Your input

- 2026-11-30: Make a PC version program a button that will get image streaming from the PC webcam camera (if any) and scan for a QR code. Stop getting the streaming if the button is not activated or is deactivated. Also show the image streaming on the monitor. Make the phone version able to create a session for blocked Wi-Fi and update it to the download button version.

## 2. Your logic and objective

The PC is often the receiver. The phone already shows a session QR, but on a campus network the phone's local address does not open. The PC should be able to look at that QR with its own camera, see the live picture, and stop the camera when the button is off. The phone build that the download buttons serve should be able to host a session that works on that blocked network.

## 3. Contract

Objective:    Add a Windows camera button that shows the webcam and scans for a QR only while the button is on, and ship a phone app that can host a blocked-Wi-Fi session as the APK behind the download buttons.
Key terms:    webcam camera = a camera attached to the PC, if one is present; image streaming = the live camera picture shown in the ComPhone window; scan for a QR code = read a QR from those frames, and if the text is an http or https link, open it in the browser; button is not activated or is deactivated = the camera is not started until the button is turned on, and the camera tracks stop when it is turned off; blocked Wi-Fi = a locked campus network such as ChulaWiFi, where the phone and the PC cannot reach each other on the local network; create session = the phone hosts and shows a join QR the other device can open; download button version = the Android APK served by the Windows "Android APK" link and the receive page `/install/android` link
Assumptions:  A scanned QR that is an http or https link is opened in the PC browser. A blocked-Wi-Fi phone session uses the same Internet link the Windows app already uses (an https address), and does not offer a local-only QR when that link cannot start.
Deliverable:  The Windows window button, the phone session behavior, and the rebuilt APK in `artifacts/ComPhone.apk` and `bin/artifacts/ComPhone.apk` with a versionCode higher than 2.
Done when:
  1. Done:         The Windows window has a button that shows the live webcam in the window and scans frames for a QR while the button is on, and stops the camera tracks when the button is off - evidence from `apps/windows/frontend/app.js` and `apps/windows/main.go`
  2. Done:         For a blocked-Wi-Fi phone session, the join URL is an https Internet-link address, or start does not publish a local URL, and the download-button APK is that build with versionCode greater than 2 - evidence from the phone URL test and `aapt dump badging` on `artifacts/ComPhone.apk` and `bin/artifacts/ComPhone.apk`
  3. Nothing else: A phone session that is not blocked and does not ask for Internet link still uses the local http address - evidence from the phone URL test
  4. Holds up:     A generated QR image decodes to the same text the encoder put in it, and a blocked session URL is not a local http address - evidence from `go test` on `core/qrscan` and the phone URL test
Not doing:    Changing how the Windows sender builds its own QR, or adding a tunnel for a home-network phone session.

Approved by the user: not needed (standard)

## 4. What the AI changed

- apps/windows frontend and app bindings: a Scan QR with camera button shows the webcam in the window, sends frames to a QR decoder, and opens an http or https result. Turning the button off stops the camera tracks. The window asks WebView2 to allow the webcam.
- core/qrscan: decodes a PNG or JPEG QR. A generated QR round-trips in `go test`.
- apps/android: on a blocked campus name, or when Internet link is checked, the phone session waits for an https quick-tunnel address and does not publish a local URL if that link does not start. A home session still uses the local http address. versionCode 3, versionName 0.1.2.
- scripts/fetch-cloudflared-android.ps1 and scripts/sign-android-download.ps1: the Android build fetches a static arm64 cloudflared and re-signs the APK with the Android debug certificate so the download can update the installed app.
- artifacts/ComPhone.apk and bin/artifacts/ComPhone.apk: that signed 0.1.2 build, including libcloudflared.so. bin/ComPhone.exe rebuilt with the camera button.
- docs/project/02-network.md, 05-bootstrap-ux.md, 11-how-to-run.md, project.md, CHANGELOG.md: the camera button and the phone Internet-link session.

### Found later

- 2026-11-30: The camera picture stayed dark and the PC camera did not open. The phone Internet link failed because DNS used [::1]:53. Fixed in task 005.

## 5. Result

### Round 1 - result - self-check

1. Not done: the phone itself was not started from here, so the live tunnel was not opened on a handset. The desktop computer-use view was unavailable, so the ComPhone.exe window was not photographed.
2. Checks:
   - Done (camera): pass. `apps/windows/frontend/app.js` starts `getUserMedia` only from the button, shows the video element, and `stopCamera` calls `track.stop()` when the button is turned off. `apps/windows/main.go` sets `--use-fake-ui-for-media-stream` before the window opens. In a browser preview of that page, the video track was live at 1024×576 while the button said Stop camera, and after Stop camera the video was hidden and the tracks were gone.
   - Done (phone download): pass. `WifiSessionTest` blockedSessionUsesTheHttpsLink expects `https://phone.trycloudflare.com/AB2CDE`. `blockedSessionWithoutATunnelDoesNotPublishALocalAddress` expects null. `gradlew testDebugUnitTest` reported 5 tests, 0 failures. `aapt dump badging` on both APK copies: versionCode 3, versionName 0.1.2, native-code arm64-v8a. `apksigner` signer SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836` (Android Debug). Both files share SHA-256 `691C45A13EB669101C457A2BFE930DC3EE162E245E8E8B2B29DA2061ABFB8816`. The APK contains `lib/arm64-v8a/libcloudflared.so` (37820665 bytes, same as the source binary) and `extractNativeLibs` is true.
   - Nothing else: pass. `homeSessionStaysOnTheLocalAddress` expects `http://192.168.1.20:8765/AB2CDE` when Internet link is off.
   - Holds up: pass. `go test ./core/qrscan/ -count=1` PASS for `TestDecodeRoundTrip` (`https://phone.trycloudflare.com/AB2CDE`) and `TestDecodeRejectsNonImage`. The blocked-session test above is an https address, not a local http address.
3. Understanding: matches the request. The scanned http or https QR is opened in the browser. A blocked-Wi-Fi phone session uses Internet link, and that build is the download-button APK.
4. Changes from the plan: the served APK is re-signed with the Android debug certificate because the previous download (versionCode 2) uses that certificate. A comphone-key file would not install over it.
5. Done without being asked: location permission so the phone can read a campus Wi-Fi name, and a second ComPhone window was started so the new exe is running.
6. For you to check: close the older ComPhone window and use the new one. Press Scan QR with camera and confirm your webcam picture appears, then press Stop camera and confirm the picture goes away. On the phone, download the Android APK again and install it over ComPhone, then start a session on blocked Wi-Fi and confirm the address under the QR begins with https://.

### Round 1 - result - verifier

1. Not done: none for contract checks; live WebView2 camera preview and handset tunnel start remain manual only.
2. Checks:
   - Done (camera): **pass** — `apps/windows/frontend/index.html` has `Scan QR with camera` plus video/canvas; `app.js` calls `getUserMedia` only from `startCamera` (button on), shows `#camera`, runs `scanFrame` on an interval, opens http/https via `ScanQR`/`OpenURL`, and `releaseCameraTracks`/`stopCamera` clear the interval and `track.stop()`; `main.go` `allowWebcamPrompt()` sets `--use-fake-ui-for-media-stream` before `wails.Run`; `bin/ComPhone.exe` (2026-11-30 15:07:58 local) embeds the string `Scan QR with camera`.
   - Done (phone download): **pass** — `WifiSessionTest` XML: 5 tests, 0 failures (`blockedSessionUsesTheHttpsLink`, `blockedSessionWithoutATunnelDoesNotPublishALocalAddress`, etc.); independent `gradlew testDebugUnitTest --rerun-tasks` succeeded; `aapt dump badging` on both `artifacts/ComPhone.apk` and `bin/artifacts/ComPhone.apk`: `versionCode='3'`, `versionName='0.1.2'`, `native-code: 'arm64-v8a'`; both APKs SHA-256 `691C45A13EB669101C457A2BFE930DC3EE162E245E8E8B2B29DA2061ABFB8816`; byte-identical to re-signed `app-release.apk`; zip contains `lib/arm64-v8a/libcloudflared.so` (37820665 bytes); `apksigner verify --print-certs` → Android Debug SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836`; manifest has `extractNativeLibs` true and blocked-session logic in `SessionService.kt`/`WifiSession.kt`.
   - Nothing else: **pass** — `homeSessionStaysOnTheLocalAddress` in the same test suite expects `http://192.168.1.20:8765/AB2CDE` when tunnel not needed; `WifiSession.primaryJoinURL` returns `localURL` when `needTunnel` is false; `MainActivity` sets `useNet` only from Internet checkbox or `looksLockedCampus`.
   - Holds up: **pass** — `.tools/go/bin/go test` on `core/qrscan` (`TestDecodeRoundTrip` → `https://phone.trycloudflare.com/AB2CDE`, `TestDecodeRejectsNonImage`) PASS; blocked join URL tests use `https://…` and null when tunnel missing, not local http.
3. Understanding: **matches** — PC camera scan with live preview and stop on button off; http/https QR opens browser; phone blocked-Wi-Fi session uses Internet https link or withholds local URL; download APK is versionCode 3 build behind the existing install links.
4. Changes from the plan: worker’s debug re-sign of the release APK (`scripts/sign-android-download.ps1`) is consistent with deliverable and prior versionCode 2 debug signer; no unapproved contract drift.
5. Done without being asked: **yes** — `ACCESS_FINE_LOCATION` / coarse location for campus SSID (`AndroidManifest.xml`, `MainActivity.kt`); doc updates listed in section 4; worker-started second ComPhone window is runtime only, not a repo deliverable.
6. For the user to check: confirm webcam live in the new `bin/ComPhone.exe` window; on a real handset, install the APK and start a session on ChulaWiFi (or campus) and confirm the join line under the QR is `https://…`, not a LAN http address.

