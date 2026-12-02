# 01 - Requirement gathering

Workflow version in force: test-7
Pass: 4
Development root: `D:\!VLab\!Project\9 Haxter Database\14-comphone-forever`

This run started under test-4. This pass follows the workflow that is in force now.

## Extracted requirement

The Windows program and the Android program each show their own version. Each also shows an Update button and a text box. The box starts filled with the GitHub page of this sub-project. The button updates from the address in the box.

## Requirement contract

Level: standard (new + low consequence) - reason: the update control is a new screen arrangement, and the change does not move the project structure, a major rule, or the database.
Status: open
Result: -
Rounds: 0
Models: worker Auto; verifier none until acceptance
Parent: none
Started: 2026-12-02   Closed: -

### 1. Your input

- 2026-12-02: The phone app did not update to the latest version. Make the software, both PC and Android, show the version, and add a button to update with a box pre-filled with the GitHub URL. Do it with the workflow.

### 2. Your logic and objective

The phone the user tried did not show that it had become a newer build. The programs need a version the user can read, and a visible update control whose address is already the GitHub page.

### 3. Contract

Objective: Both programs show the version they are running, an Update button, and a text box that already contains the GitHub page.
Key terms: version = the version name of the program that is open. Box = an editable text field. GitHub URL = `https://github.com/DitsakornWa/14-comphone-forever`. Update = read the address in the box and install a newer release from that GitHub page when one exists.
Assumptions: The box may be edited before the button is pressed. The program already on the phone cannot grow this button by itself, so this pass produces a new package the user installs once. A page with no release tells the user that, and does not invent a download.
Deliverable: The Windows program at `bin\ComPhone.exe` and the Android package at `artifacts\ComPhone.apk`, for the user to open and install.
Done when:
  1. Done: The Windows window shows its version, the Update button, and a box whose starting text is the GitHub page. Evidence from the running window.
  2. Done: The Android screen shows its version, the Update button, and a box whose starting text is the GitHub page. Evidence from the screen layout and the startup code.
  3. Nothing else: The join address and the file transfer stay as they are. Evidence from the session code not being the subject of this pass.
  4. Holds up: Pressing Update with the pre-filled page asks that GitHub page for a release. Evidence from the update tests.
Not doing: Publishing a GitHub release. Changing the receive page. Changing another sub-project.

Approved by the user: not needed (standard)
