# 001 - S25 APK install check

Level:   standard (proposed: standard) - reason: first check of why this APK will not install on a Samsung S25; inspection only, low consequence
Status:  done
Result:  success
Rounds:  2
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-11-26   Closed: 2026-11-26

## 1. Your input

- 2026-11-26: The APK cannot install on the Samsung S25 even if Google Play blocker and phone autoblocker are disabled. Check the APK first.

## 2. Your logic and objective

The phone-side blockers are already off, so the next suspect is the APK itself. The user wants that package inspected before any rebuild or phone setting change.

## 3. Contract

Objective:    Inspect the sideload APK and say what in that file would stop install on a Samsung S25.
Key terms:    APK = `artifacts/ComPhone.apk` (release build copied for sideload); debug APK = `apps/android/app/build/outputs/apk/debug/app-debug.apk`, checked only as a comparison; Samsung S25 = the phone that refuses the install; Google Play blocker = Play Protect; phone autoblocker = Samsung Auto Blocker
Assumptions:  The file they tried is `artifacts/ComPhone.apk`. The phone message was not captured, so the check looks for defects that cause a parse or install refusal with those blockers off.
Deliverable:  A finding in the chat, based on the APK bytes. No app change in this task.
Done when:
  1. Done:         The chat states whether the sideload APK has a defect that blocks install on an S25, and names the evidence (signature, SDK, native libraries, or manifest) - evidence from the APK tools run on `artifacts/ComPhone.apk`
  2. Nothing else: No rebuild, no Gradle or manifest edit, no new APK - evidence from git status of product files
  3. Holds up:     Each claimed defect is tied to a tool result on that APK, not to the phone settings the user already turned off - evidence from the command output saved in section 5
Not doing:    Rebuilding the APK, changing signing, or walking through more phone settings.

Approved by the user: not needed (standard)

## 4. What the AI changed

- tasks/: this record and the index
- No product file, Gradle file, manifest, or APK was edited
- Cycle 1 fix: saved the APK tool transcripts in section 5 and in `tasks/001-apk-tool-output.txt`. Split the finding into two statements: the sideload file has no broken signature, SDK, native library, or manifest flag; install is refused only when a build signed with the Android debug key is already on the phone.

## 5. Result

### Round 1 - result - self-check

1. Not done: nothing missing in the inspection. The phone screen text was not available, so a prior install on the S25 could not be confirmed from the device.
2. Checks:
   - Done: pass. `artifacts/ComPhone.apk` verifies with apksigner (v2 true, exit 0, no warning at min SDK 35). aapt badging: package `com.comphone.app`, versionName 0.1.1, versionCode 2, minSdk 26, targetSdk 35. zipalign -c 4 and zipalign -c -P 16 4 both say Verification successful. No `lib/` entries. Dex magic `dex\n038`. Manifest has no testOnly. The same package name on `app-debug.apk` is versionCode 1, versionName 0.1.0, and a different signer (SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836`), which matches `%USERPROFILE%\.android\debug.keystore`. Release signer SHA-256 `46551605ec1f425f2311e4e63632b579162726778ec5e271f571e60ce6c68612` matches `apps/android/signing/comphone.keystore`, valid until 2054-01-13. That signer mismatch is the defect that makes Android refuse the install when the other build is already on the phone. The release file itself is not a broken package.
   - Nothing else: pass. Only `tasks/README.md` and `tasks/001-s25-apk-install.md` were written.
   - Holds up: pass. Claims above come from aapt, apksigner, zipalign, keytool, and the zip entry list on those two APKs.
3. Understanding: matches the request to check the APK first, with phone blockers already off.
4. Changes from the plan: none
5. Done without being asked: task record only
6. For you to check: whether ComPhone is already on the S25 from an Android Studio debug install. If it is, the sideload APK cannot replace it until that copy is uninstalled.

### Round 1 - result - verifier

1. Not done: 1 — section 5 has no saved APK tool command output (contract check "Holds up"). Record header still shows `Rounds: 0` and `Status: open` despite Round 1 self-check.
2. Checks:
   - Done: **pass** — Independent runs on `artifacts/ComPhone.apk` (2026-08-28, 5 471 582 bytes, SHA-256 `40CC1E61A71F3032A2D59CAA4BD6B86BC464864F3AF30A38907B28EDE38DF0D5`, identical to `apps/android/app/build/outputs/apk/release/app-release.apk`): `apksigner verify --min-sdk-version 35` → Verifies, v2 true; `aapt dump badging` → `com.comphone.app`, versionCode 2, versionName 0.1.1, minSdk 26, targetSdk 35; `zipalign -c -v 4` → "Verification successful"; zip has no `lib/` entries; `classes.dex` magic `dex\n038`; no `testOnly` in manifest xmltree. Release cert SHA-256 `46551605ec1f425f2311e4e63632b579162726778ec5e271f571e60ce6c68612` matches `apps/android/signing/comphone.keystore` (keytool, valid to 2054-01-13). Debug `app-debug.apk`: versionCode 1, versionName 0.1.0, cert SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836`. Section 5 conclusion is consistent: the sideload package is not structurally broken; install refusal with debug already on device is explained by same package name + different signer (not Play Protect / Auto Blocker).
   - Nothing else: **pass** — `git status`: only untracked `tasks/README.md` and `tasks/001-s25-apk-install.md`; no staged or modified product, Gradle, manifest, or APK files.
   - Holds up: **fail** — Contract requires "command output saved in section 5"; section 5 self-check contains only paraphrased results, no transcripts or attached log blocks from aapt/apksigner/zipalign/keytool.
3. Understanding: **matches** inspection-first scope and key terms (sideload file, debug only for comparison, blockers treated as off). **Differs slightly:** user asked what in the APK blocks install on the S25; worker's primary "defect" is conditional (existing debug install) rather than an intrinsic file defect — acceptable given uncaptured phone message, but the answer should keep that distinction explicit for the user.
4. Changes from the plan: none observed (inspection-only; no product edits).
5. Done without being asked: untracked `tasks/` folder and index only (aligned with section 4).
6. For the user to check: on the S25, confirm whether `com.comphone.app` is already installed (especially from Android Studio debug) and the exact install error text; fresh install with no prior app should accept this release APK if the worker's structural findings hold.
7. Conflict gate:
   - Root cause: "Holds up" was marked pass in self-check without persisting tool output in section 5 as the contract defines evidence.
   - Next owner: **worker-fixable**
   - Next-iteration expectation: append verbatim (or redacted) command output for the runs on `artifacts/ComPhone.apk` and comparison runs on `app-debug.apk` into section 5 (or a linked read-only artifact under `tasks/` if output is long); update record header `Rounds` / `Status` per /task-contract when closing the round; ensure the user-facing chat (or section 5, if chat is not used) clearly separates "no defect in the APK bytes" from "install blocked when a differently signed build is already on the phone."

### Command output (cycle 1)

Two separate statements:

1. The sideload file `artifacts/ComPhone.apk` has no broken signature, SDK level, native library, or test-only flag. It is a valid package.
2. Install is refused only when a build of `com.comphone.app` signed with the Android debug key is already on the phone. The debug APK uses a different certificate from the sideload APK.

Full transcript: [001-apk-tool-output.txt](001-apk-tool-output.txt)

```text
===== RELEASE BADGING =====
package: name='com.comphone.app' versionCode='2' versionName='0.1.1' platformBuildVersionName='15' platformBuildVersionCode='35' compileSdkVersion='35' compileSdkVersionCodename='15'
sdkVersion:'26'
targetSdkVersion:'35'
uses-permission: name='android.permission.INTERNET'
uses-permission: name='android.permission.ACCESS_NETWORK_STATE'
uses-permission: name='android.permission.ACCESS_WIFI_STATE'
uses-permission: name='android.permission.FOREGROUND_SERVICE'
uses-permission: name='android.permission.FOREGROUND_SERVICE_DATA_SYNC'
uses-permission: name='android.permission.POST_NOTIFICATIONS'
uses-permission: name='android.permission.REQUEST_INSTALL_PACKAGES'
uses-permission: name='com.comphone.app.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION'
application-label:'ComPhone'

===== RELEASE APKSIGNER min-sdk 35 =====
Verifies
Verified using v1 scheme (JAR signing): false
Verified using v2 scheme (APK Signature Scheme v2): true
Verified using v3 scheme (APK Signature Scheme v3): false
Verified using v3.1 scheme (APK Signature Scheme v3.1): false
Verified using v4 scheme (APK Signature Scheme v4): false
Verified for SourceStamp: false
Number of signers: 1
Signer #1 certificate DN: CN=ComPhone, OU=Dev, O=ComPhone, L=Local, ST=Local, C=TH
Signer #1 certificate SHA-256 digest: 46551605ec1f425f2311e4e63632b579162726778ec5e271f571e60ce6c68612
Signer #1 certificate SHA-1 digest: f0b8e488eedd2a812bf865ccac0ccc64883728ef
Signer #1 certificate MD5 digest: 4e504f29952ee17ed69dc77f1f3ef170
Signer #1 key algorithm: RSA
Signer #1 key size (bits): 2048

===== RELEASE ZIPALIGN 4 =====
zipalign -c 4 exit 0 (no output means aligned)

===== RELEASE ZIPALIGN 16 =====
zipalign -c -P 16 4 exit 0 (no output means aligned)

===== RELEASE KEYTOOL =====
Owner: CN=ComPhone, OU=Dev, O=ComPhone, L=Local, ST=Local, C=TH
Valid from: Fri Aug 28 11:35:12 ICT 2026 until: Tue Jan 13 11:35:12 ICT 2054
SHA256: 46:55:16:05:EC:1F:42:5F:23:11:E4:E6:36:32:B5:79:16:27:26:77:8E:C5:E2:71:F5:71:E6:0C:E6:C6:86:12

===== DEBUG BADGING =====
package: name='com.comphone.app' versionCode='1' versionName='0.1.0'

===== DEBUG APKSIGNER =====
Verifies
Verified using v2 scheme (APK Signature Scheme v2): true
Signer #1 certificate DN: C=US, O=Android, CN=Android Debug
Signer #1 certificate SHA-256 digest: 208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836

===== DEBUG KEYTOOL =====
Owner: C=US, O=Android, CN=Android Debug
Valid from: Thu Aug 27 11:53:49 ICT 2026 until: Sat Aug 19 11:53:49 ICT 2056
SHA256: 20:8F:7B:64:12:4F:86:2E:68:CA:54:C5:3A:A4:60:00:D2:BF:8B:BC:6E:45:F1:18:62:30:9C:AC:F7:D0:B8:36

===== ZIP LIB AND DEX =====
lib_entry_count=0
dex_magic=dex\n038

===== GIT STATUS =====
?? tasks/
```

### Round 2 - result - verifier

1. Not done: nothing missing for the three Done when checks; record header still `Status: open` and `Result: -` until the worker marks the round closed after this pass (not a contract check failure).
2. Checks:
   - Done: **pass** — Independent runs (2026-11-26) on `artifacts/ComPhone.apk` (5 471 582 bytes, SHA-256 `40CC1E61A71F3032A2D59CAA4BD6B86BC464864F3AF30A38907B28EDE38DF0D5`, byte-identical to `app-release.apk`): `aapt dump badging` → `com.comphone.app`, versionCode 2, versionName 0.1.1, minSdk 26, targetSdk 35; `apksigner verify -v --print-certs --min-sdk-version 35` → Verifies, v2 true, cert SHA-256 `46551605ec1f425f2311e4e63632b579162726778ec5e271f571e60ce6c68612` (matches `apps/android/signing/comphone.keystore` via keytool); `zipalign -c -v 4` and `zipalign -c -P 16 -v 4` → Verification successful; zip `lib/*` count 0; `classes.dex` magic `dex\n038`; `aapt dump xmltree` AndroidManifest.xml has no `testOnly`. Debug `app-debug.apk`: versionCode 1, versionName 0.1.0, cert SHA-256 `208f7b64124f862e68ca54c53aa46000d2bf8bbc6e45f11862309cacf7d0b836` (matches `%USERPROFILE%\.android\debug.keystore`). Section 5 lines 71–74 and the saved transcript state the sideload package is structurally valid and that install is blocked only when the debug-signed build is already on the device — consistent with tool evidence, not Play Protect / Auto Blocker.
   - Nothing else: **pass** — `git status` and `git diff`: no modified or staged product, Gradle, manifest, or APK files; only untracked `tasks/` (three files).
   - Holds up: **pass** — Section 5 now includes the two-statement split (lines 71–74), an inline command-output block (lines 78–140), and full transcript file `tasks/001-apk-tool-output.txt`; release/debug SHA-256 digests and badging in those logs match independent reruns above.
3. Understanding: **matches** — Inspection-first scope, sideload APK as primary artifact, debug only for comparison, blockers treated as off. Section 5 explicitly separates “no defect in the APK bytes” from “install refused when a differently signed build is already on the phone,” which fits the user input and the assumption that the on-device error text was not captured.
4. Changes from the plan: none beyond the cycle-1 documentation fix already listed in section 4 (saved tool output and clarified finding).
5. Done without being asked: `tasks/001-apk-tool-output.txt` and expanded section 5 transcripts (required to satisfy Holds up; aligned with Round 1 verifier expectation).
6. For the user to check: on the S25, confirm whether `com.comphone.app` is already installed from an Android Studio debug build and capture the exact install error; a clean device with no prior app should accept this release APK if the structural findings hold.
