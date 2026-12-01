# 03 - Software design

Level:   standard (proposed: standard (new + low consequence)) - reason: this stage names where the existing session start changes so the QR follows the approved system rules. The program can be reverted.
Status:  done
Result:  success
Rounds:  1
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-12-01   Closed: 2026-12-01

## 1. Your input

- Approved system contract: the QR uses the Internet link whenever that link starts, even when the Wi-Fi name is empty or outside the old campus list. A local address is encoded only when the operator chooses it for this session. The next session starts from the Internet link again. If the Internet link does not start and the operator did not choose local, the session does not show a local QR.

## 2. Your logic and objective

Both senders already have an Internet-link flag and a quick tunnel. The campus name is combined with that flag in the Windows host, the Windows window, and the Android screen, so a missed name still encodes a local address. The structure stays those same session starts. The flag becomes the only switch, it starts on, and a local choice is an unchecked box for the session that is starting.

## 3. Contract

Objective:    Keep the current Windows host, Windows window, and Android session, and make the Internet-link flag the only switch for the address encoded in the QR.
Key terms:    Internet-link flag = the existing boolean that asks the session to start the quick tunnel; local choice = that flag set false for the session that is starting; old campus list = the name check that today can force the flag on or leave it off
Assumptions:  The checkbox is not saved between sessions. Opening the window or the Android screen again starts with the box checked.
Deliverable:  This record. The dashboard shows this structure on the software-design stage.
Done when:
  1. Done:         The structure says the Windows host, the Windows window, and the Android session each use the Internet-link flag alone, the flag starts on, and a failed start of that link does not leave a local address in the QR - evidence from the structure below
  2. Nothing else: The structure does not add a new program, and it does not change the camera scan, the version file, or the receive page after the link has opened - evidence from Not doing
  3. Holds up:     The structure still meets system rules 1 to 5, including a local address shown beside the QR when the QR itself is the Internet link - evidence from this record compared with `v-model/pass-1/02-system-analysis.md`
Not doing:    No code change in this stage. No new tunnel product. No change to file encryption or to the receive page join after the phone has opened the link.

Structure:
  1. Windows host (`core/host`): the Internet-link flag alone decides the QR. A campus name does not force the flag on or off. When the flag is on and the tunnel starts, the QR address is the https address. When the flag is on and the tunnel does not start, start returns an error and does not leave a session whose QR is a local address. When the flag is off, the QR address is the local http address. The result still lists local addresses for a receiver on the same network.
  2. Windows window (`apps/windows/frontend`): the Internet-link box starts checked. The flag sent to the host is that box alone. A campus name does not check the box again after the operator clears it. Local addresses stay visible beside the QR when the QR is the https address. A newly opened window starts with the box checked.
  3. Android session (`apps/android`): the Internet-link box starts checked. The flag passed into the session is that box alone. A campus name does not override a cleared box. When the flag is on and the tunnel does not start, the session does not publish a local QR. When the flag is off, the QR is the local http address. A newly opened screen starts with the box checked.

Approved by the user: not needed (standard). The workflow says the user does not approve a stage contract.

## 4. What the AI changed

- `v-model/pass-1/03-software-design.md`: this structure.
- `13-v-model-software-workflow/output/dashboard.html`: software design is the current stage.

## 5. Result

### Round 1 - result - self-check

1. Not done: the independent verifier has not approved this stage yet.
2. Checks:
   - Done: pass. Structure points 1 to 3 name the Windows host, the Windows window, and the Android session, the flag alone, the box starting checked, and no local QR when the link fails.
   - Nothing else: pass. Not doing excludes a new program, the camera scan, the version file, and the receive page after the link has opened.
   - Holds up: pass. Point 1 matches system rules 1, 3, and 5. Point 2 and point 3 match rules 2 and 4. The system record is `v-model/pass-1/02-system-analysis.md`.
3. Understanding: matches the approved system contract.
4. Changes from the plan: none.
5. Done without being asked: none.
6. For you to check: the software-design card on the dashboard.

### Round 1 - result - verifier

1. Not done: nothing; all three Done when checks are evidenced.
2. Checks:
   - Done: **pass** — section 3 Structure points 1–3 name `core/host`, `apps/windows/frontend`, and `apps/android`; each states the Internet-link flag alone (campus name does not force it), the box starts checked on a new open, and a failed tunnel with the flag on does not leave a local address in the QR (host returns an error; Android does not publish a local QR).
   - Nothing else: **pass** — Structure points 1–3 and Not doing propose no new program, no camera scan change, no version file change, and no receive-page join change after the link has opened; only design text in `v-model/pass-1/03-software-design.md`.
   - Holds up: **pass** — compared with `v-model/pass-1/02-system-analysis.md` rules 1–5: rule 1 (flag-only QR when the link starts; empty or off-list name does not force local in the QR); rule 2 (next session starts with the box checked per Assumptions and structure points 2–3); rule 3 (no local QR when the link fails and the operator did not choose local — structure point 1 error path and point 3); rule 4 (all three senders named); rule 5 (local addresses listed beside the QR when primary is https — structure points 1–2).
3. Understanding: **matches** — sections 1–2 and the Structure block follow the approved system contract and the objective to keep existing session-start places while making the Internet-link flag the only switch.
4. Changes from the plan: none beyond section 4; dashboard path resolves to `d:\!VLab\!Project\9 Haxter Database\13-v-model-software-workflow\output\dashboard.html` (development-root hub copy), not under the ComPhone Forever tree.
5. Done without being asked: dashboard `development-chats` thought-flow step 3 documents the software-design decision; not forbidden by Not doing. Dashboard header shows workflow version `test-2` while `v-model/pass-1/WORKFLOW-VERSION` remains `test-1` (see item 6).
6. For the user to check: confirm the shortened software-design card text is enough for you before module design; align workflow version `test-1` vs dashboard `test-2` if that mismatch is unintended. The development root has many uncommitted program edits not listed in section 4; they still use campus plus flag today (`core/host/host.go` `needTunnel := useInternetLink || campus`; `apps/windows/frontend/app.js` `useNet = internet.checked || looksLocked(ssid)`), which matches “no code change in this stage.”
