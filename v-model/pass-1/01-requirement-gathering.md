# 01 - Requirement gathering

Level:   standard (proposed: standard (new + low consequence)) - reason: the first product run of this workflow, and a lasting repair for a join failure that already returned. The program change can be reverted. This stage only records the requirement.
Status:  done
Result:  success
Rounds:  1
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-12-01   Closed: 2026-12-01

## 1. Your input

- 2026-12-01: Develop the software in ComPhone Forever with the V-model workflow. Read the documents and the progress there, and determine what to do next.
- 2026-12-01: The phone cannot join the QR generated link. This problem appears on most days. Fix it permanently.

## 2. Your logic and objective

You already chose ComPhone Forever as the development root. The phone is the device that opens the link stored in the session QR, and that open fails on most days you use the program. On 26 November the phone could read the QR and then could not open the page. The repair from that day puts an Internet address in the QR only when the Wi-Fi name matches a short list, or when the Internet-link box is checked. When the name is missing or different, the QR again contains a local address. You want the phone to be able to open that link on a later day as well, not only for one session.

## 3. Contract

Objective:    Record the extracted requirement for pass 1: the phone can open the link stored in the session QR, and that repair still holds on a later day of the same kind of use.
Key terms:    the phone = the Android phone that opens the link; the QR generated link = the address encoded in the QR that a ComPhone session shows; join = the phone opens that address and reaches the receive session; almost everyday = the same failure returns on ordinary days of use; permanently = the repair still holds on a later day, not only for the session that was just tried; pass 1 = the first walk of the nine stages for this requirement; workflow version = test-1
Assumptions:  The repeated failure is the one from 26 November, where the phone cannot open the address in the QR. The session QR may be shown by the Windows program or by the Android program. This stage does not choose how the link is made reachable.
Deliverable:  This record, the workflow version file in this run folder, and the same extracted requirement on the dashboard. A person can read all three.
Done when:
  1. Done:         The extracted requirement in this record says the phone can open the link stored in the session QR, and that the repair still holds on a later day - evidence from the Objective and Key terms in this record, compared with the user message
  2. Nothing else: This stage does not change the program, and the requirement does not add a camera change, a version change, or a new kind of transfer - evidence from the file list in section 4 and from the Objective
  3. Holds up:     The requirement still names the same failure as the 26 November report, a phone that cannot open the QR link, and it states that the failure returns on most days - evidence from section 1 of this record and from task 002
Not doing:    No change to the Windows or Android program in this stage. No choice of tunnel, address, or screen. No rewrite of closed task records.

Approved by the user: not needed (standard). The workflow says the user does not approve a stage contract.

## 4. What the AI changed

- `v-model/pass-1/01-requirement-gathering.md`: this record and the extracted requirement.
- `v-model/pass-1/WORKFLOW-VERSION`: the run stores workflow version test-1.
- `13-v-model-software-workflow/output/dashboard.html`: pass 1, this development root, and the extracted requirement on the requirement-gathering stage.

## 5. Result

### Round 1 - result - self-check

1. Not done: the independent verifier has not approved this stage yet.
2. Checks:
   - Done: pass. The Objective says the phone can open the link stored in the session QR, and that the repair still holds on a later day. The user asked for the phone to join that link, and to fix the daily problem permanently.
   - Nothing else: pass. Section 4 names this record, the version file, and the dashboard. The Objective does not add a camera change, a version change, or a new kind of transfer.
   - Holds up: pass. Section 1 keeps the user words about the phone, the QR link, most days, and a permanent fix. Task 002 records the earlier report that the phone cannot open the QR link.
3. Understanding: matches. The requirement is the lasting phone join, not a new feature.
4. Changes from the plan: none.
5. Done without being asked: none.
6. For you to check: the requirement-gathering card on the dashboard.

### Round 1 - result - verifier

1. Not done: nothing; all three Done when checks are evidenced.
2. Checks:
   - Done: **pass** — section 3 Objective and Key terms match section 1 (“join” / open the session QR link, “permanently” / repair on a later day). Dashboard requirement-gathering paragraph at `D:\!VLab\!Project\9 Haxter Database\13-v-model-software-workflow\output\dashboard.html` line 120 repeats the same extracted requirement.
   - Nothing else: **pass** — section 4 lists only this record, `v-model/pass-1/WORKFLOW-VERSION`, and the hub dashboard; `git -C "D:\!VLab\!Project\ComPhone Forever" status` shows `v-model/` as new/untracked and no program paths in section 4. Objective does not mention a camera change, product version change, or new transfer kind.
   - Holds up: **pass** — section 1 names the QR join failure on most days; section 2 ties it to the 26 November repair pattern; `tasks/002-locked-wifi-qr.md` (2026-11-26) records the phone cannot open the QR address on locked Wi‑Fi.
3. Understanding: **matches** — sections 1–2 and the Objective follow the user’s lasting join fix, not a new feature. Key term `workflow version = test-1` matches `WORKFLOW-VERSION` (content `test-1`); the hub plan and dashboard header show **test-2** as the plan’s current version while this run keeps the stored run version per the workflow plan rule.
4. Changes from the plan: none stated in section 4 beyond the three deliverables.
5. Done without being asked: none evidenced; the hub dashboard’s Development chats block still reads “No development chat has started” although run status on the same page shows Pass 1 for ComPhone Forever (not required by this stage’s Done when).
6. For the user to check: confirm the requirement-gathering card wording on the hub dashboard; decide whether `WORKFLOW-VERSION` should stay **test-1** for this run or should have been **test-2** at run start.
