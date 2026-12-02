# 03 - Software design

Workflow version in force: test-7
Pass: 4

## The structure of the software

The shared update package reads a GitHub page address and returns the repository name. The Windows window and the Android screen each own the version line, the text box, and the Update button. The button passes the box text into the update package. The download and the install stay in the program that the user pressed.
