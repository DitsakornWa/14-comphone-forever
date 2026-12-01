# Scope

← [sub-project.md](../../../sub-project.md)

## Purpose

ComPhone Forever transfers files on a local wireless link between an Android phone and a Windows computer.

## Platforms (version 1)

- **Phone:** Android only
- **Computer:** Windows only

## Audience

- You, family, and a few friends
- Not multi-tenant or enterprise shared use

## Accounts

- No cloud accounts
- No relay servers; transfers stay on the local link

## In scope

- The Windows app, the Android app, the receive page, and the Go core in this folder

## Out of scope

- Direct edits to `inventory_db` (humans apply changes in Access or Haxter)
- Cloud accounts and relay servers

## Hub links (do not duplicate)

- Database: [Hub database connection](../../../../docs/project/shared/02-database-connection.md)
- Isolation: [Hub sub-project rules](../../../../docs/project/shared/04-sub-project-rules.md)

## See also

- [Network](../02-network.md)
- [Version 1 non-goals](../10-v1-non-goals.md)
- Hub [project.md](../../../../project.md)
