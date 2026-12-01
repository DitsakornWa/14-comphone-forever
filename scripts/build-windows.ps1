# Build ComPhone (Windows)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
if (-not $Root) { $Root = (Resolve-Path "$PSScriptRoot\..").Path }

$GoBin = Join-Path $Root ".tools\go\bin"
if (Test-Path (Join-Path $GoBin "go.exe")) {
  $env:PATH = "$GoBin;$env:PATH"
  $env:GOROOT = Join-Path $Root ".tools\go"
}

$env:GOPATH = Join-Path $Root ".tools\gopath"
$env:GOTOOLCHAIN = "auto"

$Dist = Join-Path $Root "apps\windows\frontend\dist"
New-Item -ItemType Directory -Force -Path $Dist, (Join-Path $Root "bin"), (Join-Path $Root "artifacts") | Out-Null
Copy-Item (Join-Path $Root "apps\windows\frontend\index.html"),
          (Join-Path $Root "apps\windows\frontend\style.css"),
          (Join-Path $Root "apps\windows\frontend\app.js") $Dist -Force

Set-Location $Root
# Wails requires desktop+production tags; plain `go build` only produces a stub that shows an error dialog.
go build -tags "desktop,production" -ldflags "-w -s -H windowsgui" -o (Join-Path $Root "bin\ComPhone.exe") ./apps/windows
go build -o (Join-Path $Root "bin\comphoned.exe") ./core/cmd/comphoned
Copy-Item (Join-Path $Root "bin\ComPhone.exe") (Join-Path $Root "artifacts\ComPhone.exe") -Force

$binArt = Join-Path $Root "bin\artifacts"
New-Item -ItemType Directory -Force -Path $binArt | Out-Null
Copy-Item (Join-Path $Root "artifacts\ComPhone.exe") (Join-Path $binArt "ComPhone.exe") -Force -ErrorAction SilentlyContinue
$apkSrc = Join-Path $Root "artifacts\ComPhone.apk"
if (-not (Test-Path $apkSrc)) {
  $apkSrc = Join-Path $Root "apps\android\app\build\outputs\apk\debug\app-debug.apk"
}
if (Test-Path $apkSrc) {
  if ($apkSrc -ne (Join-Path $Root "artifacts\ComPhone.apk")) {
    Copy-Item $apkSrc (Join-Path $Root "artifacts\ComPhone.apk") -Force
  }
  Copy-Item $apkSrc (Join-Path $binArt "ComPhone.apk") -Force
  Write-Host "Bundled ComPhone.apk into artifacts and bin/artifacts"
} else {
  Write-Host "Note: ComPhone.apk not found - run build-android or place APK in artifacts"
}

# Bundle cloudflared next to the app when available (campus / ChulaWiFi internet link)
$cf = $null
foreach ($c in @(
  (Get-Command cloudflared -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source),
  "$env:ProgramFiles\cloudflared\cloudflared.exe",
  "$env:LOCALAPPDATA\Microsoft\WinGet\Links\cloudflared.exe"
)) {
  if ($c -and (Test-Path $c)) { $cf = $c; break }
}
if ($cf) {
  try {
    Copy-Item $cf (Join-Path $Root "bin\cloudflared.exe") -Force -ErrorAction Stop
    Write-Host "Bundled cloudflared.exe into bin"
  } catch {
    Write-Host "Skipped cloudflared copy (file in use)"
  }
}

Write-Host "Built bin/ComPhone.exe and artifacts/ComPhone.exe"
