# Publish the Windows program and the Android package as one GitHub release.
# The version name is the first line of core\version\VERSION.

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$lines = Get-Content (Join-Path $Root "core\version\VERSION") | Where-Object { $_.Trim() -ne "" }
if ($lines.Count -lt 1) { throw "core\version\VERSION has no version name" }
$version = $lines[0].Trim()
$exe = Join-Path $Root "artifacts\ComPhone.exe"
$apk = Join-Path $Root "artifacts\ComPhone.apk"
if (-not (Test-Path $exe) -or -not (Test-Path $apk)) {
  throw "Build both programs first. The release needs artifacts\ComPhone.exe and artifacts\ComPhone.apk."
}
gh release create "v$version" $exe $apk --repo DitsakornWa/14-comphone-forever --title "v$version" --notes "Windows program and Android package."
