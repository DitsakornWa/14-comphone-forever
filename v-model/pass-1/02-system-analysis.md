# 02 - System analysis

Level:   standard (proposed: standard (new + low consequence)) - reason: this stage states what the session must do so the phone can open the QR link on a later day. It does not yet change the program.
Status:  done
Result:  success
Rounds:  1
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-12-01   Closed: 2026-12-01

## 1. Your input

- 2026-12-01: The phone cannot join the QR generated link. This problem appears on most days. Fix it permanently.
- Approved requirement from pass 1: the phone can open the link stored in the session QR, and that repair still holds on a later day.

## 2. Your logic and objective

The current session puts a local address in the QR unless the Internet link is checked or the Wi-Fi name matches a short campus list. An empty name, an unknown name, and a name outside that list all produce a local address. On the locked network you use, the phone cannot open a local address. That is why the same failure returns on a later day. The system has to put an address the phone can open into the QR without depending on that name, and it has to do so again on the next session.

## 3. Contract

Objective:    State what the session must do so the phone can open the QR link on a later day, on both the Windows sender and the Android sender.
Key terms:    QR link = the address encoded in the session QR; Internet link = the https address the existing quick tunnel already provides; local address = an http address on the sender's own network; this session only = a choice the operator makes for the session that is starting, which the next session does not keep; later day = a new session after this one, with the Wi-Fi name empty or outside the old campus list
Assumptions:  The Internet link is the address the phone can open when the phone and the sender cannot reach each other locally. The operator can still choose a local address for one session on a network the phone has joined.
Deliverable:  This record. The dashboard shows this contract on the system-analysis stage.
Done when:
  1. Done:         The contract says the QR link is the Internet link whenever that link starts, even when the Wi-Fi name is empty or outside the old campus list, and the next session does the same unless the operator chooses a local address for that session only - evidence from the rules below
  2. Nothing else: The contract does not require a camera change, a version-number change, or a new kind of transfer - evidence from Not doing
  3. Holds up:     The rules follow the approved requirement, and they name the current behavior that puts a local address in the QR when the name check misses - evidence from the requirement record and from `core/host/host.go`, `apps/windows/frontend/app.js`, and `apps/android` `WifiSession.kt`
Not doing:    No program change in this stage. No new network product. No change to how a receive page joins after the phone has opened the link.

Rules the system must follow:
  1. When the Internet link starts, the QR encodes that https address. An empty Wi-Fi name, an unknown Wi-Fi name, or a name outside the old campus list does not replace it with a local address.
  2. The next session follows rule 1 again. A local choice applies to the session that is starting and is not the starting state of the next session.
  3. When the Internet link does not start and the operator did not choose a local address for this session, the session does not show a QR that encodes a local address. It tells the operator that the phone cannot open a local address until the Internet link is available, or until the operator chooses a local address for a network the phone has joined.
  4. The Windows sender and the Android sender both follow rules 1 to 3.
  5. A local address may still be shown beside the QR for a receiver that is already on the sender's network. That local address is not the address encoded in the QR unless rule 2's local choice is in effect.

Approved by the user: not needed (standard). The workflow says the user does not approve a stage contract.

## 4. What the AI changed

- `v-model/pass-1/02-system-analysis.md`: this contract.
- `13-v-model-software-workflow/output/dashboard.html`: system analysis is the current stage, and the development chat records the requirement decision and this analysis.

## 5. Result

### Round 1 - result - self-check

1. Not done: the independent verifier has not approved this stage yet.
2. Checks:
   - Done: pass. Rules 1 and 2 say the QR uses the Internet link when it starts, including when the Wi-Fi name is empty or outside the old list, and the next session does the same unless the operator chooses local for that session.
   - Nothing else: pass. Not doing excludes a camera change, a version-number change, a new kind of transfer, and a change to the receive page after the link has opened.
   - Holds up: pass. The requirement record asks for a phone that can open the QR link on a later day. `host.go` sets the QR from the local address unless `useInternetLink` or `LooksLockedCampus` is true. `app.js` checks the same name list. `WifiSession.looksLockedCampus` returns false for an empty name.
3. Understanding: matches the approved requirement. The Internet link is the existing address the phone can open, not a new product.
4. Changes from the plan: none.
5. Done without being asked: the development-chat steps on the dashboard, which the current workflow plan asks the agent to add as the chat moves.
6. For you to check: the system-analysis card on the dashboard.

### Round 1 - result - verifier

1. Not done: nothing; all three Done when checks are evidenced.
2. Checks:
   - Done: **pass** — section 3 rules 1–2 state the QR encodes the Internet https address when that link starts, including when the Wi‑Fi name is empty or outside the campus list, and the next session repeats that unless the operator chooses a local address for that session only (key term `this session only`). Dashboard `contract-in-force` (line 109) and the system-analysis card paragraph (lines 131–135) at `D:\!VLab\!Project\9 Haxter Database\13-v-model-software-workflow\output\dashboard.html` repeat the same rule.
   - Nothing else: **pass** — section 3 rules and Not doing name no camera change, no version-number change, no new transfer kind, no program change in this stage, no new network product, and no receive-page join change; Objective and Deliverable stay on analysis only.
   - Holds up: **pass** — `v-model/pass-1/01-requirement-gathering.md` Objective matches the later-day QR open requirement; section 2 names the list-based campus check gap; `core/host/host.go` sets `needTunnel := useInternetLink || campus` with `primary` local until the tunnel branch (`LooksLockedCampus` false for empty `ssid` in `core/netutil/netutil.go` lines 135–136); `apps/windows/frontend/app.js` line 58 uses `internet.checked || looksLocked(ssid)`; `WifiSession.kt` lines 36–39 return false for an empty name; `MainActivity.kt` line 111 mirrors the same `useNet` pattern.
3. Understanding: **matches** — sections 1–2 and the rules address the user’s lasting phone join fix without adding a new product; rule 3 and assumption on operator local choice follow from locked-network behavior the user already described.
4. Changes from the plan: none stated beyond section 4’s two deliverables; hub dashboard path is under the Haxter Database hub, not under ComPhone Forever, which matches where the file exists.
5. Done without being asked: development-chats block on the hub dashboard (lines 183–196) with a second thought-flow step; not forbidden by Not doing and aligns with the workflow dashboard plan referenced in task 01’s verifier note.
6. For the user to check: rule 3 (no local QR when Internet link did not start and the operator did not choose local) is the main behavioral change versus today’s code; confirm that matches what you want before software design.
