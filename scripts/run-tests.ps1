# Run ComPhone automated tests (checklist C1-C7 / TC-01-TC-12)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$GoBin = Join-Path $Root ".tools\go\bin"
if (Test-Path (Join-Path $GoBin "go.exe")) {
  $env:PATH = "$GoBin;$env:PATH"
  $env:GOROOT = Join-Path $Root ".tools\go"
}
$env:GOPATH = Join-Path $Root ".tools\gopath"
$env:GOTOOLCHAIN = "auto"

Set-Location $Root
$outDir = Join-Path $Root "docs\project"
$stamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
$lines = @()
$lines += "# Test results"
$lines += ""
$lines += "← [sub-project.md](../../sub-project.md)"
$lines += ""
$lines += "**Last run:** $stamp"
$lines += ""
$lines += "| Suite | Result |"
$lines += "|-------|--------|"

$failed = $false
function Run-Suite {
  param([string]$Name, [string]$Pattern)
  Write-Host "=== $Name ==="
  & go test $Pattern -count=1
  if ($LASTEXITCODE -ne 0) {
    $script:failed = $true
    $script:lines += "| $Name | FAIL |"
  } else {
    $script:lines += "| $Name | PASS |"
  }
}

Run-Suite -Name "crypto (C1 / TC-01..02)" -Pattern "./core/crypto/..."
Run-Suite -Name "netutil (C7 / TC-11..12)" -Pattern "./core/netutil/..."
Run-Suite -Name "server (C2-C6 / TC-03..10)" -Pattern "./core/server/..."

$lines += ""
$lines += "## See also"
$lines += ""
$lines += "- [Test checklist](12-test-checklist.md)"
$lines += ""

$resultsPath = Join-Path $outDir "13-test-results.md"
$lines | Set-Content -Path $resultsPath -Encoding utf8
Write-Host ""
Write-Host "Wrote $resultsPath"
if ($failed) { exit 1 }
Write-Host "All automated suites PASSED"
