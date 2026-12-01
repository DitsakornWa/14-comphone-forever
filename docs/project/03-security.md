# Security

← [sub-project.md](../../sub-project.md)

## Goal

Confidentiality on the wire so neighbors on public Wi‑Fi cannot read file contents.

## Zero-install path

- Local **HTTP** (no browser certificate gauntlet).
- Join requires the code; downloads require the join **proof** header.
- Browser downloads use **proof-gated plaintext** (`?plain=1`) because Chrome/Android block WebCrypto on `http://` LAN pages.
- Native clients still use encrypted payloads (AES-GCM, key from join code).
- Join code / QR carries an unguessable session token.

## Session

- Short-lived (default **30 minutes**).
- Expired links stop serving files.

## Native path

- Same join-code key derivation / payload crypto as the browser path.

## See also

- [Roles & modes](04-roles-modes.md)
- [ComPhone spec](08-comphone-spec.md)
