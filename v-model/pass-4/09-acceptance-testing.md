# 09 - Acceptance testing

Workflow version in force: test-7
Pass: 4

## Check of the requirement contract

Success, for the programs built in this pass.

1. Done: the running Windows window shows Version 0.1.7, the Update button, and a box whose starting text is `https://github.com/DitsakornWa/14-comphone-forever`.
2. Done: the Android package is version 0.1.7. Its screen layout and startup code show the version, the Update button, and fill the box with that same page. The phone itself was not opened here.
3. Nothing else: the join address and the file transfer were not the subject of this pass.
4. Holds up: pressing Update on the Windows window asked that GitHub page. The page has no release, so the program answered "GitHub has no release yet" and stayed open.

The phone that is already installed does not become 0.1.7 by itself. That program has no version line and no update box. Install `artifacts\ComPhone.apk` once. After that, the screen shows Version 0.1.7. The Update button can download a later release only after one is published on that page.

Your pass or fail is still open for the phone, because the phone was not opened in this check.
