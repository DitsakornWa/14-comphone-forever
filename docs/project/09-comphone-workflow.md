# ComPhone workflow

← [sub-project.md](../../sub-project.md)

Sender app — entry for a transfer session. Operator: pick files → share code/QR → receiver joins → optional install.

```mermaid
flowchart TD
  start[Sender_picks_files] --> warn{Public_or_guest_WiFi}
  warn -->|yes| suggest[Warn_suggest_hotspot]
  warn -->|no| host
  suggest --> host[Sender_starts_HTTP_session]
  host --> show[Show_QR_and_URL_code]
  show --> join{Receiver_join}
  join -->|phone| qr[Scan_QR]
  join -->|PC| code[Open_URL_enter_code]
  qr --> xfer[Encrypted_download_or_upload]
  code --> xfer
  xfer --> opt{Want_app_next_time}
  opt -->|yes| inst[Download_installer_from_page]
  opt -->|no| done[Session_ends_or_TTL]
  inst --> done
```

## See also

- [ComPhone spec](08-comphone-spec.md)
- [Bootstrap UX](05-bootstrap-ux.md)
