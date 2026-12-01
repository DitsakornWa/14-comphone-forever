# How to run

← [sub-project.md](../../sub-project.md)

## Prerequisites

- Go 1.22+ (or toolchain auto; project may request newer for Wails)
- Windows WebView2 runtime (usually preinstalled on Win10/11)
- Android Studio / JDK 17+ and Android SDK (for APK)
- Optional: **cloudflared** for campus / ChulaWiFi **Internet link**

Optional portable Go: `.tools/go` (see repo scripts).

## Windows GUI

```text
powershell -File scripts/build-windows.ps1
.\bin\ComPhone.exe
```

The **Scan QR with camera** button is in [Bootstrap UX](05-bootstrap-ux.md).

Or (must include Wails tags — plain `go build` will show an error dialog):

```text
go build -tags "desktop,production" -ldflags "-w -s -H windowsgui" -o bin/ComPhone.exe ./apps/windows
```

## ChulaWiFi / campus

1. Install cloudflared (`winget install Cloudflare.cloudflared`) — already bundled into `bin\` when build finds it.
2. Start a session. What the QR contains on a locked network is in [Network](02-network.md).
3. The phone scans that QR. The join code is in the link.

## Android

1. Open `apps/android` in Android Studio (generates Gradle wrapper if asked).
2. Run on a USB device, or `scripts\build-android.bat` → `artifacts\ComPhone.apk` (this is the file the download buttons serve). The script fetches the arm64 cloudflared binary the phone uses for a blocked-Wi-Fi session. What that session puts in the QR is in [Network](02-network.md).

## Version

The current version name and version code are the two lines in `core/version/VERSION`. The Windows build and the Android build both read that file, and the receive-page Android button shows that name. Change it there, then rebuild both apps.

## Install / APK from program or webapp

Put `ComPhone.exe` and `ComPhone.apk` in `artifacts/` (build script copies the Windows exe there).

During a live session:

- Windows UI shows **Windows app** / **Android APK** links when present
- Receive page offers the same via `/install/windows` and `/install/android`

## Phone cannot open the join URL

1. Prefer correct LAN IP / firewall allow script.
2. Phone hotspot + phone as receiver often fails — swap roles or use PC hotspot.
3. On ChulaWiFi, follow [Network](02-network.md).

## See also

- [Network](02-network.md)
- [Distribution](07-distribution.md)
