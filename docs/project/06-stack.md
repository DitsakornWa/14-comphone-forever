# Stack

← [sub-project.md](../../sub-project.md)

## Components

| Piece | Tech |
|-------|------|
| Transfer core | **Go** (session, crypto, HTTP, files) |
| Windows GUI | **Wails** (no CLI) |
| Android app | **Kotlin** |
| Receive site | Plain **HTML/CSS/JS** embedded/served by Go |

## Constraints

- GUI on both platforms — no CLI product surface
- Receive website must load fast and stay non-laggy

## See also

- [Distribution](07-distribution.md)
- [How to run](11-how-to-run.md)
