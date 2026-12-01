# 006 - one version for the download

Level:   standard (proposed: standard (new + low consequence)) - reason: the receive-page Android label is a familiar surface, and making Windows and Android read one version file is a new procedure. The change does not move project structure, a major rule, or stored data.
Status:  done
Result:  success
Rounds:  1
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-12-01   Closed: 2026-12-01

## 1. Your input

- 2026-12-01: The receive page shows Android app v0.1.1. Make sure that the Android APK in the picture is the update one, and make sure that when the version updates, everywhere is updated.

## 2. Your logic and objective

The button in the picture takes its words from the sender session, and the Windows sender still reports 0.1.1. The APK files already on disk are 0.1.3. The user wants that download to be the updated app, and wants one version change to reach every live place that shows or builds the current version.

## 3. Contract

Objective:    The Android file behind that button is the 0.1.3 build, and the live version name and version code come from one file that the Windows session and the Android build both read.
Key terms:    the Android APK in the picture = the file served by the receive-page Android button; the update one = versionName 0.1.3 and versionCode 4, the build that does not use loopback DNS; everywhere = the receive-page label, the session version fields, the Windows build, and the Android package version. Closed task records and older changelog lines stay as history.
Assumptions:  Windows and Android share one current version. The next rebuild of each app is what picks up a later edit of that file.
Deliverable:  `core/version/VERSION` as the only current version, read by the Windows session and by the Android Gradle build. The served APK copies stay the 0.1.3 file. The Windows program is rebuilt so a new session reports 0.1.3.
Done when:
  1. Done:         Both served APK copies are versionName 0.1.3 and versionCode 4, and the packed tunnel program contains the DNS override - evidence from aapt and a string search on those two files
  2. Done:         A session reports that same name and code for the host and for the Android download, and those values are the two lines of `core/version/VERSION` - evidence from the session test and the file
  3. Done:         The Android package version is read from that same file, not from a second typed number - evidence from `build.gradle.kts` and a Gradle configuration read
  4. Nothing else: The receive page still builds the button words from the session's Android version name - evidence from `web/receive/app.js`
  5. Holds up:     The rebuilt Windows program contains version 0.1.3 from that file - evidence from the built `bin\ComPhone.exe`
Not doing:    No rewrite of closed task records, and no second copy of the version number left in the Windows or Android build files.

Approved by the user: not needed (standard)

## 4. What the AI changed

- `core/version/VERSION`: the only current version, name 0.1.3 and code 4.
- `core/version/version.go`: the Windows session reads that file.
- `apps/android/app/build.gradle.kts`: the Android package version reads that same file.
- `core/version/version_test.go` and `core/server/server_test.go`: the package values match the file, and a session reports them for the host and for both download labels.
- `docs/project/11-how-to-run.md`: the version section names that file as the place to change.
- `CHANGELOG.md`: one note that the receive-page Android button uses 0.1.3.
- `bin\ComPhone.exe` and `artifacts\ComPhone.exe`: rebuilt so a new Windows session reports 0.1.3. The served APK copies were already versionName 0.1.3 and versionCode 4, and the packed tunnel program contains `COMPHONE_DNS`.

## 5. Result

### Round 1 - result - self-check

1. Not done: the picture's open session still shows v0.1.1 until ComPhone is quit and started again.
2. Checks:
   - Done (APK): pass. aapt on `artifacts\ComPhone.apk` and `bin\artifacts\ComPhone.apk` reports versionCode 4 and versionName 0.1.3. The unpacked `lib/arm64-v8a/libcloudflared.so` contains `COMPHONE_DNS`.
   - Done (session): pass. `go test ./core/version/ ./core/server/` passed. Gradle `help` with an init script printed `COMPHONE_GRADLE name=0.1.3 code=4`. The file lines are `0.1.3` and `4`.
   - Done (Android package): pass. `build.gradle.kts` sets versionName and versionCode from `../../../core/version/VERSION`. The same Gradle read printed 0.1.3 and 4.
   - Nothing else: pass. `web/receive/app.js` still sets the button from `install.androidVersionName`, then `host.versionName`.
   - Holds up: pass. Rebuilt `bin\ComPhone.exe` at 13:02 contains the file body `0.1.3` plus the code line.
3. Understanding: matches. The file behind the button was already the 0.1.3 APK. The label was the old Windows number. One file now feeds both builds.
4. Changes from the plan: none.
5. Done without being asked: a short changelog line and the how-to-run version section.
6. For you to check: quit ComPhone and open the new `bin\ComPhone.exe`, start a session, and confirm the receive page says Android app v0.1.3.

### Round 1 - result - verifier

1. Not done: nothing missing from the contract deliverable. An already-running Windows session can still show the old label until the app is restarted (operational, not a code gap).
2. Checks:
   - Done (APK): **pass** — `aapt dump badging` on `artifacts\ComPhone.apk` and `bin\artifacts\ComPhone.apk`: versionCode 4, versionName 0.1.3, native-code arm64-v8a; both SHA-256 `B84EDA9F0FA576B1939EF3E268609EEB0D7F8F7618667D14E7048029DCD3FB65`; APK `lib/arm64-v8a/libcloudflared.so` (25952416 bytes) contains `COMPHONE_DNS`.
   - Done (session): **pass** — `core/version/VERSION` lines `0.1.3` and `4`; `.tools\go\bin\go.exe test ./core/version/ ./core/server/ -run TestNameAndCodeComeFromTheVersionFile|TestSessionReportsTheSharedVersion -v` both PASS; `core/server/server.go` sets `host` and `install.android*` from `version.Name` / `version.Code`.
   - Done (Android package): **pass** — `apps/android/app/build.gradle.kts` reads `../../../core/version/VERSION` into `versionName` / `versionCode`; Gradle init script printed `COMPHONE_GRADLE name=0.1.3 code=4`.
   - Nothing else: **pass** — `web/receive/app.js` lines 273–275 use `install.androidVersionName` then `host.versionName` for the Android button text.
   - Holds up: **pass** — `bin\ComPhone.exe` (2026-12-01 13:02) embeds `0.1.3` and code `4` from VERSION; `artifacts\ComPhone.exe` same timestamp and contains `0.1.3`.
3. Understanding: **matches** — one `core/version/VERSION` file feeds Windows session JSON and Android Gradle; served APKs were already 0.1.3; the mismatch was the stale Windows build label.
4. Changes from the plan: none observed beyond section 4.
5. Done without being asked: `CHANGELOG.md` unreleased note and `docs/project/11-how-to-run.md` version section (consistent with “one file to change”; not forbidden by Not doing).
6. For the user to check: quit and restart from `bin\ComPhone.exe`, start a session, confirm receive page shows **Android app v0.1.3**; optionally notice `docs/project/14-phone-to-pc-test.md` still says “v0.1.1+” (doc only, outside contract “everywhere”).
