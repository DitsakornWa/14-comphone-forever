# 09 - Acceptance testing

Workflow version: test-4
Pass: 2

## Test record

The programs show `https://github.com/DitsakornWa/14-comphone-forever`. The repository is public and contains this sub-project. It has no release yet, so the update check says that GitHub has no release yet.

Start `bin\ComPhone.exe` in this folder. The GitHub address is under the title. The same address is on the Android screen.

To see a download, build both programs at a version higher than 0.1.5, then run `scripts\publish-github-release.ps1`. The release must contain `ComPhone.exe` and `ComPhone.apk`. The Windows program then downloads both files. The Android program downloads the Android package and opens the installer. The receive page is not a separate file in that release.

Your pass or fail is still open.
