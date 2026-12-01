# Re-sign the release APK with the Android debug certificate.
# The phone already has that certificate, so the download buttons can install this file as an update.

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$Apk = Join-Path $Root "apps\android\app\build\outputs\apk\release\app-release.apk"
$Keystore = Join-Path $env:USERPROFILE ".android\debug.keystore"
if (-not (Test-Path $Apk)) { throw "Release APK not found: $Apk" }
if (-not (Test-Path $Keystore)) { throw "Android debug keystore not found: $Keystore" }
$bt = Get-ChildItem (Join-Path $env:LOCALAPPDATA "Android\Sdk\build-tools") -Directory |
  Sort-Object Name -Descending |
  Select-Object -First 1
if (-not $bt) { throw "Android build-tools not found" }
& (Join-Path $bt.FullName "apksigner.bat") sign `
  --ks $Keystore `
  --ks-key-alias androiddebugkey `
  --ks-pass pass:android `
  --key-pass pass:android `
  $Apk
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host "Signed download APK with the Android debug certificate"
