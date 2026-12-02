# 06 - Unit testing

Workflow version: test-4
Pass: 3

## Result

Pass, against the module design.

`go test ./core/host/ ./core/netutil/ -count=1` passed. The host test checks a four-character code, the paired form in the address, and the typeable address with `http://` removed.

The Android test `WifiSessionTest` passed. It checks `192.168.43.1/K7-M2` as the typeable address and checks that an empty Windows file is not a program.
