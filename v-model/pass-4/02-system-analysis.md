# 02 - System analysis

Workflow version in force: test-7
Pass: 4

## What the system must do

The Windows window and the Android screen each show the version of the program that is open. Under that, each shows a text box labeled for the update address, already containing `https://github.com/DitsakornWa/14-comphone-forever`, and an Update button that stays visible.

The button reads the address in the box. A GitHub page is turned into the repository name, and the program asks that repository for its latest release. A newer release is downloaded. The Windows program replaces itself and keeps the Android package beside it. The Android program opens the installer for the downloaded package. When the page has no release, or the release is not newer, the program says so and stays as it is.
