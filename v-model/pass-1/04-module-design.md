# 04 - Module design

Level:   standard (proposed: standard (new + low consequence)) - reason: this stage names the modules that carry the approved structure. It does not yet change those modules.
Status:  done
Result:  success
Rounds:  2
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-12-01   Closed: 2026-12-01

## 1. Your input

- Approved structure: the Windows host, the Windows window, and the Android session keep their places. The Internet-link flag alone chooses the QR, the flag starts on, and a failed Internet link does not leave a local address in the QR.

## 2. Your logic and objective

The flag already exists on both senders. The campus-name check is what still overrides it. Each module that reads that check has to stop using the name to choose the QR, and the box that sets the flag has to start checked.

## 3. Contract

Objective:    Name the modules and the checks that make the Internet-link flag the only switch for the QR.
Key terms:    flag = the existing Internet-link boolean; box = the checkbox that sets the flag for the session that is starting
Assumptions:  The box is not stored. A new window or a new Android screen loads it checked.
Deliverable:  This record. The dashboard shows these modules on the module-design stage.
Done when:
  1. Done:         The modules below name the Windows host, the Windows window, the Android screen and session, and the tests that lock an empty name to the Internet link and a cleared box to a local address - evidence from the module list
  2. Nothing else: The list does not include the camera scan, the version file, or the receive page after the link has opened - evidence from Not doing
  3. Holds up:     Modules 1 to 8 map to the software-design structure, and module 9 states that same flag rule for the operator - evidence from this record compared with `v-model/pass-1/03-software-design.md`
Not doing:    No code change in this stage. No new tunnel product.

Modules:
  1. `core/host/host.go`: `needTunnel` follows the Internet-link flag alone. A campus name does not change it. Flag on and tunnel started: primary URL is the https address, and the result still lists local addresses. Flag on and tunnel not started: return an error and do not leave a local QR. Flag off: primary URL is the local http address.
  2. `core/host/host_test.go`: an empty Wi-Fi name with the flag on yields an https primary. The flag off yields a local http primary even when the detected name is a campus name. The flag on with no tunnel returns an error that names the Internet link. The old home test remains the flag-off case.
  3. `apps/windows/frontend/index.html`: the Internet-link box starts checked.
  4. `apps/windows/frontend/app.js`: the flag sent to the host is the box alone. A campus name does not check the box again after the operator clears it. A missing tunnel does not clear or disable the box. Local addresses stay visible when the QR is the https address.
  5. `apps/android` layout `activity_main.xml`: the Internet-link box starts checked.
  6. `apps/android` `MainActivity.kt`: the flag passed to the session is the box alone. A campus warning does not check the box again after the operator clears it.
  7. `apps/android` `SessionService.kt`: when the flag is on and the tunnel does not start, the session still does not publish a local QR, and the message says the phone cannot open a local address until the Internet link is available or the operator chooses local. When the flag is off, the QR is the local http address.
  8. `apps/android` `WifiSessionTest.kt`: a checked box asks for the Internet link and a cleared box does not, with no Wi-Fi name involved. The existing primary-URL tests stay.
  9. `docs/project/02-network.md`: the QR rule is the Internet-link flag, not the campus-name list.

Approved by the user: not needed (standard). The workflow says the user does not approve a stage contract.

## 4. What the AI changed

- `v-model/pass-1/04-module-design.md`: this module list.
- `13-v-model-software-workflow/output/dashboard.html`: module design is the current stage.
- Cycle 1: module 4 now says a campus name does not check the box again after the operator clears it. Module 7 now says that when the flag is off, the QR is the local http address.

## 5. Result

### Round 1 - result - self-check

1. Not done: the independent verifier has not approved this stage yet.
2. Checks:
   - Done: pass. Modules 1, 3, 4, 5, 6, and 7 name the host, the window, and the Android screen and session. Modules 2 and 8 name the tests for an empty name and for a cleared box.
   - Nothing else: pass. Not doing excludes the camera scan, the version file, and the receive page. The module list does not name those files.
   - Holds up: pass after cycle 1. Module 4 now says a campus name does not check the box again after the operator clears it. Module 7 now says that when the flag is off, the QR is the local http address. Modules 1 to 8 map to the structure, and module 9 states the same flag rule. The structure record is `v-model/pass-1/03-software-design.md`.
3. Understanding: matches the approved structure.
4. Changes from the plan: the network document is module 9 so the written rule matches the flag. The structure did not name that document. It is the operator-facing statement of the same rule.
5. Done without being asked: none.
6. For you to check: the module-design card on the dashboard.

### Round 1 - result - verifier

1. Not done: one of three Done when checks failed (Holds up).
2. Checks:
   - Done: **pass** — section 3 Modules 1–8 name `core/host/host.go`, `apps/windows/frontend/index.html` and `app.js`, `apps/android` layout `activity_main.xml`, `MainActivity.kt`, `SessionService.kt`, plus `core/host/host_test.go` and `apps/android` `WifiSessionTest.kt` (paths exist under `D:\!VLab\!Project\ComPhone Forever`). Module 2 names an empty Wi-Fi name with the flag on (https primary), flag off with campus name (local primary), and flag on without a tunnel (error naming the Internet link). Module 8 names a checked box versus a cleared box with no Wi-Fi name.
   - Nothing else: **pass** — Modules 1–9 and section 4 name only host, window, Android UI/session, tests, and `docs/project/02-network.md`; no camera scan, version file, or receive-page module entries (grep of section 3 module paths).
   - Holds up: **fail** — compared with `v-model/pass-1/03-software-design.md` Structure point 2: “A campus name does not check the box again after the operator clears it” appears in structure point 2 but not in Modules 3–4 (Module 4 names only box-to-flag wiring, tunnel-not-clearing the box, and local addresses beside the https QR). Compared with Structure point 3: “When the flag is off, the QR is the local http address” is not stated in Modules 5–8; Module 7 covers only the flag-on / tunnel-failed case. Module 9 text (“the QR rule is the Internet-link flag, not the campus-name list”) matches the operator-facing intent of the structure; current `docs/project/02-network.md` still describes campus-name-driven Internet link (lines 9–14), which is expected because Not doing forbids code or doc edits in this stage.
3. Understanding: **matches** sections 1–2 for host, window, and Android session, flag-only QR, flag starts on, and no local QR when the Internet link fails without a local choice. Module 9 and Done when item 3 are consistent with naming an operator doc the structure stage did not list; they do not contradict the user’s approved structure.
4. Changes from the plan: module 9 (`docs/project/02-network.md`) is in the contract, not only the worker’s plan note. Dashboard update is at `d:\!VLab\!Project\9 Haxter Database\13-v-model-software-workflow\output\dashboard.html` (not under the ComPhone Forever tree); `current-stage` is “Module design”, badge “In progress”, card text summarizes host, window, Android, tests, and network document (lines 161–165).
5. Done without being asked: none beyond contract (module 9).
6. For the user to check: whether Modules 3–4 should explicitly carry the Windows campus-warning checkbox rule from structure point 2; whether flag-off local QR on Android belongs in Module 7 (`SessionService.kt`) or another line. Dashboard workflow version `test-2` vs chat meta `test-1` if that mismatch is unintended (same as prior stage notes).
7. Conflict gate:
   - Root cause: the module list was split by file without copying every structure sentence onto the matching module rows; structure point 2’s Windows campus-checkbox rule and structure point 3’s flag-off local QR are missing from the module text.
   - Next owner: **worker-fixable**
   - Next-iteration expectation: before the next verify run, add the missing structure sentences to the module list (for example Module 4 for structure point 2’s campus warning not re-checking the box; Module 7 or an explicit `SessionService.kt` line for flag off → local http QR in Android). Do not change approved user meaning; re-run verify with updated section 3 Modules block only unless the user also wants contract wording changes.

### Round 2 - result - verifier

1. Not done: nothing; all three Done when checks are evidenced.
2. Checks:
   - Done: **pass** — section 3 Modules 1–8 name `core/host/host.go`, `core/host/host_test.go`, `apps/windows/frontend/index.html`, `apps/windows/frontend/app.js`, `apps/android` `activity_main.xml`, `MainActivity.kt`, `SessionService.kt`, and `WifiSessionTest.kt`; each path is present under `D:\!VLab\!Project\ComPhone Forever`. Module 2 states empty Wi-Fi name with flag on (https primary), flag off with campus name (local primary), and flag on without tunnel (error naming the Internet link). Module 8 states checked box versus cleared box with no Wi-Fi name.
   - Nothing else: **pass** — section 3 lists only host, window, Android UI and session, tests, and `docs/project/02-network.md`; no module row names a camera scan, version file, or receive-page file (read of Modules 1–9 and grep for those terms in section 3).
   - Holds up: **pass** — compared with `v-model/pass-1/03-software-design.md` Structure points 1–3: point 1 maps to Modules 1–2 (flag-only `needTunnel`, campus name does not change flag, https or error or local primary, local address list). Point 2 maps to Modules 3–4 (box starts checked, flag is box alone, campus name does not re-check the box after the operator clears it, local addresses beside https QR). Point 3 maps to Modules 5–7 (box starts checked, flag is box alone, campus warning does not re-check cleared box, no local QR when flag on and tunnel fails, local http QR when flag off). Module 9 states the operator rule that the QR follows the Internet-link flag, not the campus-name list, consistent with Structure intent; live `docs/project/02-network.md` still describes campus-name-driven Internet link (lines 9–14), which is expected because Not doing forbids doc edits in this stage.
3. Understanding: **matches** sections 1–2 for the Windows host, window, and Android session, flag-only QR choice, default flag on, and no local QR in the QR when the Internet link fails without a local choice.
4. Changes from the plan: cycle 1 updated Modules 4 and 7 only (section 4); dashboard remains at `d:\!VLab\!Project\9 Haxter Database\13-v-model-software-workflow\output\dashboard.html` with `current-stage` “Module design” and In progress badge (read lines 108, 161–165).
5. Done without being asked: Module 4’s “A missing tunnel does not clear or disable the box” is not a sentence in Structure point 2; it does not contradict the structure.
6. For the user to check: the module-design card summary on the dashboard; whether Module 4’s tunnel-box sentence should stay in the contract before coding.
