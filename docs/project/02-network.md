# Network

← [sub-project.md](../../sub-project.md)

## Preference

1. Use **same Wi‑Fi** when devices can reach each other.
2. On **public / guest-like** networks: **warn** and suggest hotspot (user confirms).
3. On **campus / locked Wi‑Fi** (e.g. ChulaWiFi, eduroam): peer LAN is often blocked. A new session starts with **Internet link** on, on Windows and on Android, even when the Wi-Fi name is missing or is not a campus name. The QR is that https address. Clear the box only for the session that is starting, when the phone has joined a network that can open a local address. The next session starts with the box on again. If the link does not start and the box is still on, the session does not show a local QR. A personal hotspot remains the other fallback.
4. Hotspot is **always available** as a fallback.

## Internet link (campus)

- Windows sender can enable **Internet link** when `cloudflared` is installed.
- The Android sender passes the phone's DNS servers into its bundled cloudflared. A loopback address such as `[::1]` is not used. That program cannot read the phone's certificate store, so the app also gives it a bundled file of public certificates. Without that file, the link is not created and the error says the certificate was signed by an unknown authority.
- Receiver opens the `https://….trycloudflare.com` URL + join code. `api.trycloudflare.com` is not a join URL.
- If cloudflared exits before a hostname, the app tries again a few times, then the dialog includes cloudflared’s reason.
- Both devices only need outbound internet (typical on ChulaWiFi).

## Hotspot ownership

- If the shared network works → stay on it.
- If not → **sender** provides hotspot, or use Internet link.

## Hotspot control (v1)

- Manual enable by the user (OS settings).
- App detects interfaces and shows the correct join URL/code.

## Out of this ref

- Bluetooth is excluded in v1 — see [v1 non-goals](10-v1-non-goals.md).

## See also

- [Security](03-security.md)
- [How to run](11-how-to-run.md)
