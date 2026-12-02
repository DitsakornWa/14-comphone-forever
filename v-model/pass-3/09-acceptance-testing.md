# 09 - Acceptance testing

Workflow version: test-4
Pass: 3

## Test record

The phone in the earlier screenshot is still Android 0.1.4. That package does not contain the Windows program, so its Windows button has nothing to give. Install `artifacts\ComPhone.apk` from this folder over that app. It is version 0.1.6.

Start a session on the phone, or start `bin\ComPhone.exe` on the computer. The address on the screen has no `http://`. The code is four characters in two pairs, and that same code is the last part of the address. An example shape is `192.168.1.20:8765/K7-M2`. The QR code still holds the full address.

On the receive page, the Windows button reads `Windows app v0.1.6`. The download is the Windows program, about 14 MB, not an empty file. If the program is missing, the button stays hidden.

Your pass or fail is still open.
