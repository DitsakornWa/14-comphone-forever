# 003 - Webapp APK installs as an update

Level:   standard (proposed: standard) - reason: first time the download is signed so the phone can update the installed app; the change is the served APK file
Status:  done
Result:  success
Rounds:  1
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-11-26   Closed: 2026-11-26

## 1. Your input

- 2026-11-26: Make the APK from the webapp update the installed app, instead of failing with "App not installed."

## 2. Your logic and objective

The page offers version 0.1.1, but that file is signed with the ComPhone key. The app already on the phone is the debug-signed 0.1.0 build, so Android refuses the replacement. The user wants that download to install over the existing app.

## 3. Contract

Objective:    Make the APK served by the PC page install as an update over the ComPhone already on the phone.
Key terms:    update = Android accepts the file over the installed `com.comphone.app` because the signing certificate matches and the version is higher; webapp = the receive page download, which reads `bin/artifacts/ComPhone.apk` when ComPhone.exe runs from `bin`
Assumptions:  The phone still has the debug-signed app (certificate SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836`). That is why the ComPhone-key file was refused.
Deliverable:  The same APK bytes at `artifacts/ComPhone.apk` and `bin/artifacts/ComPhone.apk`, re-signed with the Android debug key, versionCode 2.
Done when:
  1. Done:         Both served copies verify with the Android debug certificate and versionCode 2 (higher than the installed 0.1.0) - evidence from apksigner and aapt on those two files
  2. Nothing else: Gradle signing and the Windows program stay unchanged - evidence from git diff of `apps/android` and `apps/windows`
  3. Holds up:     The debug certificate on the served file matches `%USERPROFILE%\.android\debug.keystore`, and the two served copies are the same hash - evidence from keytool and Get-FileHash
Not doing:    Uninstall steps, a new Android feature build, or a change to the project signing config.

Approved by the user: not needed (standard)

## 4. What the AI changed

- tasks/: this record and the index line
- `artifacts/ComPhone.apk` and `bin/artifacts/ComPhone.apk`: replaced with the same 0.1.1 package re-signed by the Android debug key (SHA-256 `6C29ADEE6106E116D0585BFF4CA5F7D9B0555CB616AB2CBA3E8254939EC6F347`)

## 5. Result

### Round 1 - result - self-check

1. Not done: the phone has not installed the new file yet. That step is for you.
2. Checks:
   - Done: pass. Both served copies are versionCode 2, versionName 0.1.1, package `com.comphone.app`, signer SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836` (Android Debug). That version is higher than the installed 0.1.0.
   - Nothing else: pass. `apps/android` has no diff. The `apps/windows` diff is the locked-Wi-Fi work from task 002 (`CurrentSSID`, `looksLocked`); this task did not edit those files.
   - Holds up: pass. keytool SHA-256 for `androiddebugkey` is `20:8F:7B:64:12:4F:86:2E:68:CA:54:C5:3A:A4:60:00:D2:BF:8B:BC:6E:45:F1:18:62:30:9C:AC:F7:D0:B8:36`, the same certificate. Both served files and the signed temp file share hash `6C29ADEE6106E116D0585BFF4CA5F7D9B0555CB616AB2CBA3E8254939EC6F347`.
3. Understanding: matches the request. The download can update the debug-signed app. It will not update a copy signed with the ComPhone key.
4. Changes from the plan: none
5. Done without being asked: none
6. For you to check: on the phone, download the Android app from the page again and install it over the existing ComPhone.

### Command output

```text
apksigner verify --print-certs (served file):
Verified using v2 scheme (APK Signature Scheme v2): true
Signer #1 certificate DN: C=US, O=Android, CN=Android Debug
Signer #1 certificate SHA-256 digest: 208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836

aapt dump badging:
package: name='com.comphone.app' versionCode='2' versionName='0.1.1'
zipalign -c 4 exit 0

keytool -list androiddebugkey:
Certificate fingerprint (SHA-256): 20:8F:7B:64:12:4F:86:2E:68:CA:54:C5:3A:A4:60:00:D2:BF:8B:BC:6E:45:F1:18:62:30:9C:AC:F7:D0:B8:36

Get-FileHash SHA256:
6C29ADEE6106E116D0585BFF4CA5F7D9B0555CB616AB2CBA3E8254939EC6F347  artifacts\ComPhone.apk
6C29ADEE6106E116D0585BFF4CA5F7D9B0555CB616AB2CBA3E8254939EC6F347  bin\artifacts\ComPhone.apk
```

### Round 1 - result - verifier

1. Not done: none for the contract checks. On-device install is still for the user (not in Done when).
2. Checks:
   - Done: **pass** — Independent `apksigner verify --print-certs` on `artifacts/ComPhone.apk` and `bin/artifacts/ComPhone.apk`: Android Debug signer SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836`; `apksigner verify -v` on `artifacts/ComPhone.apk`: v2 true. Independent `aapt dump badging` on both: `com.comphone.app`, versionCode 2, versionName 0.1.1.
   - Nothing else: **pass** — `git diff apps/android` empty (including `app/build.gradle.kts` and `signing/`). `git diff apps/windows` non-empty but hunks are only task-002 Wi-Fi work (`CurrentSSID`, `looksLocked`, `netutil` import); section 4 lists no `apps/windows` edits for this task.
   - Holds up: **pass** — `keytool -list` on `%USERPROFILE%\.android\debug.keystore` androiddebugkey SHA-256 `20:8F:7B:64:...:D0:B8:36` (same as signer above). `Get-FileHash SHA256` both served copies: `6C29ADEE6106E116D0585BFF4CA5F7D9B0555CB616AB2CBA3E8254939EC6F347` (matches; differs from release `app-release.apk` `40CC1E61…`).
3. Understanding: **matches** — contract matches sections 1–2 (debug-signed phone vs ComPhone-key served file; fix by re-signing served 0.1.1 with debug key and versionCode 2). Level `standard` fits new procedure + low consequence; record omits the named combination `(new + low consequence)` but level is not overstated.
4. Changes from the plan: none beyond section 4 (APK pair + task record).
5. Done without being asked: none outside standard task-record housekeeping.
6. For the user to check: download from the PC receive page and install over the existing debug-signed ComPhone; confirm a release-signed install on the phone still will not update from this file.
