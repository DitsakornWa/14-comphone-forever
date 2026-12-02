# 02 - System analysis

Workflow version: test-4
Pass: 3

## What the system must do

A phone session serves `ComPhone.exe` only when that file is a real program: at least 500000 bytes and a Windows header. The Android package carries that program and copies it into the session when the session starts. If the copy is missing or empty, the Windows button stays hidden. When the button is shown, its label includes the version.

A new session uses a four-character code. The screen shows that code as two pairs, for example `K7-M2`, and shows the address without `http://`. An `https` tunnel address keeps `https://`. Port 80 is omitted. The usual port stays 8765. The QR code still contains the full address, including the scheme, so a camera can open it.
