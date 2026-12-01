# Bootstrap UX

← [sub-project.md](../../sub-project.md)

## Priority

**PC as receiver** is the polished path (Phone→PC, PC→PC). PC→Phone (QR) uses the same engine.

## How the receiver joins

| Receiver | Bootstrap |
|----------|-----------|
| **Phone** | Scan QR on sender |
| **PC** | Open one link (code in path), or press **Scan QR with camera**. That button opens a real webcam (it skips a virtual camera such as EOS Webcam Utility when a built-in camera is present), shows the picture, and opens an http or https QR. The camera stays off until the button is on, and the tracks stop when it is turned off. |

## Payload (typical)

- Often **3–4 mixed files** (pptx, installer, images, videos)
- Multi-file list on receive page; **optional zip** for browser convenience

## Receive page

- Fast, light HTML/CSS/JS — no heavy SPA
- Must feel instant on a new PC

## See also

- [Roles & modes](04-roles-modes.md)
- [ComPhone workflow](09-comphone-workflow.md)
