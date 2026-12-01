# Live smoke: PC receiver path (checklist C8) — 3–4 files via comphoned + HTTP client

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
$bin = Join-Path $Root "bin"
New-Item -ItemType Directory -Force -Path $bin | Out-Null
go build -o (Join-Path $bin "comphoned.exe") ./core/cmd/comphoned

$fixture = Join-Path $bin "smoke-files"
New-Item -ItemType Directory -Force -Path $fixture | Out-Null
@("deck.pptx","setup.exe","photo.jpg","clip.mp4") | ForEach-Object {
  Set-Content -LiteralPath (Join-Path $fixture $_) -Value ("payload-$_")
}
$fileArgs = (@("deck.pptx","setup.exe","photo.jpg","clip.mp4") | ForEach-Object { Join-Path $fixture $_ }) -join ","

$out = Join-Path $bin "smoke-c8-out.txt"
$err = Join-Path $bin "smoke-c8-err.txt"
Remove-Item $out, $err -ErrorAction SilentlyContinue
$p = Start-Process -FilePath (Join-Path $bin "comphoned.exe") `
  -ArgumentList @("-files", "`"$fileArgs`"", "-port", "8767") `
  -PassThru -WindowStyle Hidden -RedirectStandardOutput $out -RedirectStandardError $err
Start-Sleep -Seconds 2
if ($p.HasExited) {
  Get-Content $out, $err
  throw "comphoned exited early"
}
$line = Select-String -Path $out -Pattern "Join code:\s+(\w+)" | Select-Object -First 1
$code = $line.Matches.Groups[1].Value
Write-Host "Join code $code"

$join = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8767/api/join" `
  -ContentType "application/json" -Body (@{ code = $code } | ConvertTo-Json)
$proof = $join.proof
$files = Invoke-RestMethod -Uri "http://127.0.0.1:8767/api/files" -Headers @{ "X-Join-Proof" = $proof }
if ($files.files.Count -ne 4) { throw "expected 4 files, got $($files.files.Count)" }

# Download + decrypt first file using go test helper via small program
$tmpGo = Join-Path $bin "decrypt_smoke.go"
@'
package main
import (
  "fmt"
  "io"
  "net/http"
  "os"
  cpcrypto "github.com/comphone/forever/core/crypto"
)
func main() {
  code, proof, url := os.Args[1], os.Args[2], os.Args[3]
  req, _ := http.NewRequest("GET", url, nil)
  req.Header.Set("X-Join-Proof", proof)
  res, err := http.DefaultClient.Do(req)
  if err != nil { panic(err) }
  defer res.Body.Close()
  blob, _ := io.ReadAll(res.Body)
  key, _ := cpcrypto.DeriveKey(code)
  plain, err := cpcrypto.Decrypt(key, blob)
  if err != nil { panic(err) }
  fmt.Print(string(plain))
}
'@ | Set-Content -LiteralPath $tmpGo -Encoding utf8

$id = $files.files[0].id
$plain = go run $tmpGo $code $proof "http://127.0.0.1:8767/api/files/$id"
if ($plain -notlike "payload-*") { throw "decrypt mismatch: $plain" }

$ui = Invoke-WebRequest -Uri "http://127.0.0.1:8767/" -UseBasicParsing
if ($ui.Content -notmatch "ComPhone") { throw "receive UI missing" }

Stop-Process -Id $p.Id -Force
Write-Host "C8 smoke PASSED (4 files, decrypt, UI)"
