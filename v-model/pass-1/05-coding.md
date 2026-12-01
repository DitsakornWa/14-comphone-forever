# 05 - Coding

Level:   standard (proposed: standard (new + low consequence)) - reason: the program change follows the approved modules, and it can be reverted.
Status:  waiting for you
Result:  -
Rounds:  1
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-12-01   Closed: -

## 1. Your input

- Approved modules: the Internet-link flag alone chooses the QR. The box starts checked. A campus name does not turn the box back on. A failed Internet link does not leave a local address in the QR. A cleared box keeps a local address, including on a campus name.

## 2. Your logic and objective

The phone was still given a local address whenever the Wi-Fi name missed the old list. The modules already name the host, the window, the Android session, the tests, and the network document. This stage makes those modules do that.

## 3. Contract

Objective:    Change the named modules so the QR uses the Internet link unless this session clears the box, and rebuild the Windows program the operator runs.
Key terms:    the program = the ComPhone Windows program and the Android session source in this development root; rebuilt = `bin\ComPhone.exe` and `artifacts\ComPhone.exe` built after this change
Assumptions:  A new window loads the box checked. The Android package the phone already has keeps the old session rule until that package is built again. This stage changes the Android source and its unit test. It does not change the version file.
Deliverable:  The changed modules, the rebuilt Windows program, and this record. The program sits in `D:\!VLab\!Project\ComPhone Forever`.
Done when:
  1. Done:         An empty Wi-Fi name with the flag on yields an https QR, a cleared flag yields a local http QR even on a campus name, and a flag on with no tunnel returns an error instead of a local QR - evidence from `go test` on `core/host`
  2. Done:         The Windows box starts checked, the flag sent to the host is the box alone, and local addresses stay visible beside an https QR - evidence from `apps/windows/frontend/index.html` and `app.js`
  3. Done:         The Android box starts checked, the session flag is the box alone, a campus warning does not check the box again, a cleared box stays local, and a failed Internet link does not publish a local QR - evidence from the layout, `MainActivity.kt`, `SessionService.kt`, and `WifiSessionTest`
  4. Nothing else: The version file, the camera scan, and the receive page after the link has opened stay as they were - evidence from those files and from `core/version/VERSION`
  5. Holds up:     The network document states the flag rule, and the rebuilt Windows program contains the new session error - evidence from `docs/project/02-network.md` and `bin\ComPhone.exe`
Not doing:    No new tunnel product. No version-number change. No change to camera scanning.

Approved by the user: not needed (standard). The workflow says the user does not approve a stage contract.

## 4. What the AI changed

- `core/host/host.go`: the Internet-link flag alone chooses the QR. A missing tunnel returns an error and does not leave a local QR.
- `core/host/host_test.go`: an empty name with the flag on is an https QR, a cleared flag stays local on a campus name, and a missing tunnel is refused.
- `apps/windows/frontend/index.html` and `app.js`: the box starts checked, the flag is the box alone, and local addresses stay visible beside the https QR.
- `apps/android` layout, `MainActivity.kt`, `WifiSession.kt`, `SessionService.kt`, and `WifiSessionTest.kt`: the box starts checked, the flag is the box alone, and a failed link does not publish a local QR.
- `docs/project/02-network.md`: the QR rule is the flag, not the campus-name list.
- `bin\ComPhone.exe` and `artifacts\ComPhone.exe`: rebuilt at 16:00 on 2026-12-01.

## 5. Result

### Round 1 - result - self-check

1. Not done: the independent verifier has not approved this stage yet. The Android package on disk is still the previous build. The Android source and its unit test are updated.
2. Checks:
   - Done (host): pass. `go test ./core/host/ -count=1` ended `ok github.com/comphone/forever/core/host`.
   - Done (Windows window): pass. `index.html` has the Internet-link box checked. `app.js` sends `internet.checked` and lists local addresses that are not the primary URL.
   - Done (Android): pass. The layout box is checked. `MainActivity` calls `wantsInternetLink` and does not check the box from a campus warning. `SessionService` refuses a local QR when the link fails. `WifiSessionTest` reports 8 tests, 0 failures, including `checkedBoxAsksForTheInternetLink`.
   - Nothing else: pass. `core/version/VERSION` is still 0.1.3 and 4. The camera button code in `app.js` was not removed. The receive page was not edited.
   - Holds up: pass. `docs/project/02-network.md` says a new session starts with Internet link on even when the name is missing. `bin\ComPhone.exe` contains "cannot open a local address until Internet link" and "Internet link starts on".
3. Understanding: matches the approved modules.
4. Changes from the plan: none.
5. Done without being asked: none.
6. For you to check: quit the old window, start the new `bin\ComPhone.exe`, and confirm the address under the QR begins with https://.

### Round 1 - result - verifier

1. Not done: one of five Done when checks failed (Nothing else). The version file and version numbers in the tree do not match the contract for this stage.
2. Checks:
   - Done (host): **pass** — `.tools\go\bin\go.exe test ./core/host/ -count=1 -v` (verifier run) all five tests PASS, including `TestEmptyNameUsesInternetLink`, `TestClearedBoxStaysLocalOnCampus`, and `TestLockedCampusQRIsNotALocalAddress`; `core/host/host.go` line 147 sets `needTunnel := useInternetLink` only.
   - Done (Windows window): **pass** — `apps/windows/frontend/index.html` line 29 has `checked` on `#internet`; `app.js` line 52 uses `internet.checked` only (no `looksLocked`); lines 81–88 list alternate local URLs when the primary is https.
   - Done (Android): **pass** — `activity_main.xml` lines 49–50 default `android:checked="true"`; `MainActivity.kt` line 110 uses `WifiSession.wantsInternetLink(...isChecked)` and `maybeWarnPublicWifi` does not call `setChecked`; `SessionService.kt` lines 99–135 refuse a local QR when the tunnel path fails; `TEST-com.comphone.app.WifiSessionTest.xml` reports 8 tests, 0 failures, including `checkedBoxAsksForTheInternetLink`.
   - Nothing else: **fail** — `git diff HEAD -- core/version/version.go` replaces embedded constants with `//go:embed VERSION` and parses `0.1.3` / `4` from new file `core/version/VERSION`, while HEAD had `Name = "0.1.1"` and `Code = 2`; section 3 assumes this stage does not change the version file and Not doing forbids a version-number change. `git diff HEAD -- web/receive/` is empty (receive page unchanged). Camera scan code remains in `apps/windows/frontend/app.js` lines 129–339.
   - Holds up: **pass** — `docs/project/02-network.md` line 9 states the Internet-link flag rule for a new session; `bin\ComPhone.exe` and `artifacts\ComPhone.exe` both last-written 2026-12-01 16:00:37, length 14249472; `findstr` finds `the phone cannot open a local address until Internet link` and `Internet link starts on` in `bin\ComPhone.exe`.
3. Understanding: **matches** sections 1–2 and module design 04 for flag-only QR, box starts checked, campus warning does not re-check the box, and no local QR when Internet link is requested but fails.
4. Changes from the plan: none relative to section 3; section 4 matches the named modules and rebuild paths.
5. Done without being asked: **yes** — `core/version/version.go` and untracked `core/version/VERSION` change the version mechanism and numbers but are not listed in section 4; `git status` shows additional modified paths outside section 4 (for example `core/netutil/*`, `core/tunnel/*`, `apps/windows/main.go`, `docs/project/05-bootstrap-ux.md`) not named in the coding contract.
6. For the user to check: whether the version-file embed (`0.1.3` / `4`) belongs to an earlier task and should be excluded from this stage’s pass, or must be reverted here; run the rebuilt `bin\ComPhone.exe` and confirm https QR with the box on and an empty Wi-Fi name.
7. Conflict gate:
   - Root cause: the working tree includes version-file refactors and version-number changes that section 3 forbids for this stage, while the session-flag code changes themselves meet the Done when tests.
   - Next owner: **needs-human** for the version-file boundary (revert vs accept as out-of-scope for 05-coding); **worker-fixable** for a clean re-verify once scope is decided (align tree with “no version file change” or amend section 3 with user approval).
   - Next-iteration expectation: before the next verify run, either restore `core/version/` to the pre-stage state the contract assumes and keep `0.1.1`/`2` or prior agreed numbers without editing in this stage, or get an explicit contract change naming the version embed as allowed; ensure section 4 lists any version touch if it stays; re-run verify with unchanged host, window, Android, and network deliverables.
