# Download the arm64 cloudflared binary the Android app runs for a blocked-Wi-Fi session.
# It is packed as libcloudflared.so so Android can execute it from the native library folder.

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$DestDir = Join-Path $Root "apps\android\app\src\main\jniLibs\arm64-v8a"
$Dest = Join-Path $DestDir "libcloudflared.so"

function Test-AndroidCloudflared([string]$Path) {
  if (-not (Test-Path $Path)) { return $false }
  $item = Get-Item $Path
  if ($item.Length -lt 1000000) { return $false }
  $bytes = [System.IO.File]::ReadAllBytes($Path)
  if ($bytes.Length -lt 64) { return $false }
  if ($bytes[0] -ne 0x7F -or $bytes[1] -ne 0x45 -or $bytes[2] -ne 0x4C -or $bytes[3] -ne 0x46) { return $false }
  if ($bytes[4] -ne 2) { return $false }
  $machine = [BitConverter]::ToUInt16($bytes, 18)
  if ($machine -ne 183) { return $false }
  $phoff = [BitConverter]::ToInt64($bytes, 32)
  $phentsize = [BitConverter]::ToUInt16($bytes, 54)
  $phnum = [BitConverter]::ToUInt16($bytes, 56)
  for ($i = 0; $i -lt $phnum; $i++) {
    $off = $phoff + ($i * $phentsize)
    if ($off + 4 -gt $bytes.Length) { break }
    $ptype = [BitConverter]::ToUInt32($bytes, [int]$off)
    if ($ptype -eq 3) { return $false }
  }
  return $true
}

function Test-DnsOverride([string]$Path) {
  $fs = [System.IO.File]::OpenRead($Path)
  try {
    $buf = New-Object byte[] $fs.Length
    [void]$fs.Read($buf, 0, $buf.Length)
  } finally {
    $fs.Close()
  }
  return [System.Text.Encoding]::ASCII.GetString($buf).Contains("COMPHONE_DNS")
}

if ((Test-AndroidCloudflared $Dest) -and (Test-DnsOverride $Dest)) {
  Write-Host "cloudflared android binary present"
  exit 0
}

$Src = Join-Path $Root ".tools\cloudflared-src"
if (-not (Test-Path (Join-Path $Src "go.mod"))) {
  git clone --depth 1 --branch 2026.11.2 "https://github.com/cloudflare/cloudflared.git" $Src
}
Copy-Item (Join-Path $PSScriptRoot "cloudflared-dns.go") (Join-Path $Src "cmd\cloudflared\comphone_dns.go") -Force
New-Item -ItemType Directory -Force -Path $DestDir | Out-Null
$env:GOOS = "linux"
$env:GOARCH = "arm64"
$env:CGO_ENABLED = "0"
$env:GOTOOLCHAIN = "auto"
$Go = Join-Path $Root ".tools\go\bin\go.exe"
if (-not (Test-Path $Go)) { $Go = "go" }
& $Go build -C $Src -ldflags "-s -w" -o $Dest ./cmd/cloudflared
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if (-not (Test-AndroidCloudflared $Dest) -or -not (Test-DnsOverride $Dest)) {
  throw "The built cloudflared binary is not a static arm64 executable with the DNS override."
}
Write-Host "Built $Dest"
