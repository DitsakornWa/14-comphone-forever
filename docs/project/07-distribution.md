# Distribution

← [sub-project.md](../../sub-project.md)

## Sender artifacts

- **Windows:** portable `.exe` daily; optional installer for keepers
- **Android:** sideload APK; optional install after first browser transfer

## From the receive page

- Always offer **Download app for this device**
- Serve Windows portable/installer and/or Android APK from the **same local session** when the artifact is present on the sender

## Stores

- Play / Microsoft Store — not v1

## In-app update

Both programs show `https://github.com/DitsakornWa/14-comphone-forever`. When that repository has a newer release, the release contains `ComPhone.exe` and `ComPhone.apk`. The Windows program downloads both files, replaces itself, and keeps the Android package beside it for the next install. The Android program downloads the Android package and opens the installer. The receive page is produced by those programs, so it is not a separate download.

Publish the two files with `scripts\publish-github-release.ps1` after changing `core\version\VERSION` and rebuilding both programs.

## See also

- [Roles & modes](04-roles-modes.md)
- [ComPhone spec](08-comphone-spec.md)
