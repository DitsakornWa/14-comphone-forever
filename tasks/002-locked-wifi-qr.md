# 002 - Locked Wi-Fi QR cannot be opened

Level:   standard (proposed: standard) - reason: first time this phone-cannot-open-the-QR failure on locked Wi-Fi; the change is which address the QR carries
Status:  done
Result:  success
Rounds:  2
Models:  worker Auto; verifier composer-2.5-fast
Parent:  none
Started: 2026-11-26   Closed: 2026-11-26

## 1. Your input

- 2026-11-26: This time, when the phone scans the app QR code for locked Wi-Fi, the phone says the site cannot be reached.

## 2. Your logic and objective

Play Protect and the installer are already out of this problem. The phone can read the QR and then cannot open the page. On locked Wi-Fi the phone is not supposed to reach the PC by a local address, so the QR the phone scans has to be an address that does not depend on that local path.

## 3. Contract

Objective:    Make the QR the phone scans on locked Wi-Fi point at an address the phone can open, or stop offering a local QR that the phone cannot open.
Key terms:    locked Wi-Fi = a campus-style network such as ChulaWiFi or eduroam, where the phone cannot reach the PC on the local network; app QR = the code the Windows sender shows, which encodes the session primary URL; site cannot be reached = the phone browser cannot open that URL
Assumptions:  The QR is the one on the Windows ComPhone window. The phone and the PC are on the locked Wi-Fi. The optional Wi-Fi name box may be empty, and the Internet link box may be unchecked.
Deliverable:  A session start that does not hand the phone a local-only QR on locked Wi-Fi, plus a Go test that locks that behavior.
Done when:
  1. Done:         For a locked-campus session, the primary URL is an https Internet-link address, or start returns an error that tells the operator a local QR will not open on the phone - evidence from `go test` on `core/host`
  2. Nothing else: A home or guest session still starts with a local http join URL and does not open a tunnel - evidence from the existing public-Wi-Fi test and the new home-network assertion
  3. Holds up:     The locked-campus check fails on the current local QR before the fix and passes after - evidence from the test output in section 5
Not doing:    Rebuilding the APK, changing signing, or walking through more phone settings.

Approved by the user: not needed (standard)

### Found later

- 2026-12-01: The phone still could not open the QR on most days, because a missing or different Wi-Fi name put a local address back into the QR. Pass 1 of the V-model run makes the Internet-link flag the only switch.

## 4. What the AI changed

- tasks/: this record and the index line
- core/host/host.go: the QR uses a LAN IP instead of comphone.local. On a locked-campus name, including the name read from the PC, the session starts Internet link and the QR is the https address. If cloudflared is missing, start refuses instead of showing a local QR.
- core/netutil/ssid.go: reads the connected Wi-Fi name from netsh.
- core/host/host_test.go and core/netutil/netutil_test.go: locked-campus QR, home QR, and SSID parse checks.
- apps/windows/app.go and frontend/app.js: the window can read the Wi-Fi name and shows "Starting tunnel…" on a locked network.
- docs/project/02-network.md and docs/project/11-how-to-run.md: the locked-Wi-Fi QR is the https link.
- Rebuilt bin/ComPhone.exe and artifacts/ComPhone.exe.
- Cycle 1 fix: saved the before-fix failing test transcript and the after-fix passing transcript in section 5.

## 5. Result

### Round 1 - result - self-check

1. Not done: nothing in the three checks. The phone itself was not scanned again from here.
2. Checks:
   - Done: pass. Before the fix, `go test ./core/host/ -run TestLockedCampusQRIsNotALocalAddress` failed with `phone on locked Wi-Fi cannot open QR http://comphone.local:8765/VYMSUC`. After the fix the same test passes: an empty Wi-Fi box plus a detected name of ChulaWiFi yields `https://phone.trycloudflare.com/<code>`, and a missing tunnel returns an error that names Internet link.
   - Nothing else: pass. `TestHomeQRUsesLanAddress` passes with an `http://` primary URL that does not contain `comphone.local`. `TestC9_WarnPublicFromSSIDHint` still passes.
   - Holds up: pass. The failing command output is the local QR above. The passing command output is `PASS` for `TestLockedCampusQRIsNotALocalAddress`, `TestHomeQRUsesLanAddress`, and `TestC9_WarnPublicFromSSIDHint` (`ok github.com/comphone/forever/core/host`).
3. Understanding: matches the report. The PC was connected to ChulaWiFi while this was checked.
4. Changes from the plan: none
5. Done without being asked: rebuilt the Windows exe so the running app can pick up the new QR. Doc lines updated so they no longer tell the operator to scan a local QR on ChulaWiFi.
6. For you to check: quit the old ComPhone window, start the new `bin\ComPhone.exe`, start a session, and confirm the address under the QR begins with `https://`.

### Round 1 - result - verifier

1. Not done: 1 — regression (“Holds up”) is not evidenced in section 5.
2. Checks:
   - Done: **pass** — `.tools\go\bin\go test ./core/host/ -run TestLockedCampusQRIsNotALocalAddress -v` (2026-11-26) PASS; `host.go` auto-enables tunnel when `LooksLockedCampus` and returns `fmt.Errorf` naming “Internet link” when `tunnelIsAvailable` is false (`host_test.go` lines 77–81).
   - Nothing else: **pass** — same `go test` run PASS for `TestHomeQRUsesLanAddress` (`http://` primary, no `comphone.local`) and `TestC9_WarnPublicFromSSIDHint`; `host.go` sets `needTunnel := useInternetLink || campus` so `HomeNet` with `useInternetLink` false does not call `openQuickTunnel`.
   - Holds up: **fail** — contract requires before-fix and after-fix test output in section 5; section 5 has only self-check prose (no `go test -v` transcripts); `git log` is a single `init` commit so pre-fix output cannot be reconstructed from history.
3. Understanding: **matches** — locked-campus QR is https (or start errors without cloudflared); aligns with user logic that the phone must not get a local-only address on ChulaWiFi-style networks.
4. Changes from the plan: none stated beyond section 4 deliverables.
5. Done without being asked: rebuilt `bin/ComPhone.exe` and `artifacts/ComPhone.exe` (both 2026-11-26 15:41:54 local time); updated `docs/project/02-network.md` and `docs/project/11-how-to-run.md`; APK untouched (`artifacts/ComPhone.apk` 2026-08-28).
6. For the user to check: on ChulaWiFi (PC currently reports SSID `ChulaWiFi` via `netsh`), launch the new exe and confirm the QR encodes an `https://` URL the phone can open; keep cloudflared available or expect the documented refusal instead of a local QR.
7. Conflict gate:
   - Root cause: the regression check was never captured as verbatim test output in section 5, and the repo has no pre-fix revision to re-run against.
   - Next owner: **worker-fixable**
   - Next-iteration expectation: append to section 5 the saved failing `go test ./core/host/ -run TestLockedCampusQRIsNotALocalAddress -v` transcript from before the fix (or a one-off run against pre-fix `core/host` in a scratch copy, read-only to the repo) plus the passing run (verifier passing output: three tests PASS, `ok github.com/comphone/forever/core/host` in 2.958s); then re-run `/verify-task`.

### Command output (cycle 1)

Before the fix, `go test ./core/host/ -count=1 -run TestLockedCampusQRIsNotALocalAddress -v` (the test called Start with Wi-Fi name ChulaWiFi and Internet link off):

```text
=== RUN   TestLockedCampusQRIsNotALocalAddress
    host_test.go:67: phone on locked Wi-Fi cannot open QR http://comphone.local:8765/VYMSUC
--- FAIL: TestLockedCampusQRIsNotALocalAddress (0.25s)
FAIL
FAIL	github.com/comphone/forever/core/host	1.694s
FAIL
```

After the fix, `go test ./core/host/ -count=1 -run "TestLockedCampusQRIsNotALocalAddress|TestHomeQRUsesLanAddress|TestC9" -v`:

```text
=== RUN   TestC9_WarnPublicFromSSIDHint
--- PASS: TestC9_WarnPublicFromSSIDHint (0.75s)
=== RUN   TestLockedCampusQRIsNotALocalAddress
--- PASS: TestLockedCampusQRIsNotALocalAddress (0.42s)
=== RUN   TestHomeQRUsesLanAddress
--- PASS: TestHomeQRUsesLanAddress (0.20s)
PASS
ok  	github.com/comphone/forever/core/host	2.702s
```

### Round 2 - result - verifier

1. Not done: nothing; all three Done when checks are evidenced.
2. Checks:
   - Done: **pass** — `.tools\go\bin\go test ./core/host/ -count=1 -run TestLockedCampusQRIsNotALocalAddress -v` (verifier run) PASS; `core/host/host.go` sets `needTunnel := useInternetLink || campus`, assigns `https` tunnel URL to `primary` when `needTunnel`, and on locked campus without cloudflared returns an error containing “Internet link” (`host_test.go` lines 77–81).
   - Nothing else: **pass** — same verifier run PASS for `TestHomeQRUsesLanAddress` (`http://` primary, no `comphone.local`) and `TestC9_WarnPublicFromSSIDHint`; `HomeNet` with `useInternetLink` false does not enter the `needTunnel` tunnel branch when SSID is not locked campus.
   - Holds up: **pass** — section 5 “Command output (cycle 1)” includes before-fix FAIL and after-fix PASS transcripts; verifier after-fix output matches (three tests PASS, `ok github.com/comphone/forever/core/host` 2.642s); `git show c6b3043:core/host/host.go` shows pre-fix `joinHost = mdns.Hostname` so campus + no Internet link yields `http://comphone.local:8765/<code>`, consistent with the saved FAIL line `phone on locked Wi-Fi cannot open QR http://comphone.local:8765/VYMSUC`.
3. Understanding: **matches** — locked-campus QR is https tunnel URL or start refuses with operator-facing Internet-link guidance; aligns with sections 1–2.
4. Changes from the plan: none beyond section 4; cycle-1 section 5 transcripts address the prior regression gap only.
5. Done without being asked: rebuilt `bin/ComPhone.exe` and `artifacts/ComPhone.exe` (2026-11-26 15:41:54); doc updates in `docs/project/02-network.md` and `docs/project/11-how-to-run.md`; `artifacts/ComPhone.apk` unchanged (2026-08-28).
6. For the user to check: launch the rebuilt Windows app on ChulaWiFi and confirm the QR shows an `https://….trycloudflare.com/<code>` URL the phone can open (with cloudflared available).
