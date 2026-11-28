# Horali.exe (the friend version)

A friend's Discord profile shows **"Playing with Horali"**, with Horali's live avatar and name.
The friend turns it on and off with Horaya's `/horali`. The friend only runs `Horali.exe`. Give them `FRIEND.md`.

Written in Go (not Node): a Node single `.exe` is about 100 MB. This one is about 6 MB, so it fits in a Discord message.

## How it works

- The first run copies the `.exe` to `%LOCALAPPDATA%\Horali`, adds a `HKCU\...\Run` entry named `Horali`, starts
  the copy, and shows "Horali is ready". Running a new `Horali.exe` again also updates the installed copy.
- The installed copy has no window. It talks to the local Discord app over the RPC pipe. The friend's Discord ID
  comes from the RPC login, so the friend types nothing.
- Every 15 seconds it asks Horaya `GET /horali/<friend id>` (header `X-Horali-Key`). Horaya answers with on/off,
  `rev`, the status line and Horali's profile. The card is sent only when something changed.
- One copy only: a lock on `127.0.0.1:47322` (My Star uses 47321). A `quit` line on that port stops the copy.
- Log: `%LOCALAPPDATA%\Horali\horali.log` (moved to `horali.log.old` at 1 MB).
- `Horali.exe --uninstall` stops the copy and removes the Run entry and the folder.
- No secrets in the `.exe`. Horaya reads Horali's profile with its own bot token.

## Build

You need Go and the repo `.env` with `HORAYA_URL`, `HORALI_CLIENT_ID` and `HORALI_KEY` (see `.env.example`).

1. Run `npm run build:horali`. The result is `dist/Horali.exe`. Never commit it.
2. To check the card data for a Discord ID, run `npm run dry:horali -- <discord id>`.

## Horaya side

Horaya's host `.env` needs `HORALI_KEY` (the same value), `HORALI_USERS` (comma list of allowed Discord IDs) and
`HORALI_DEFAULT_STATUS`. To add a friend, add their ID to `HORALI_USERS` and restart Horaya.

## Discord app

The Discord application must be named `with Horali`: the name is the card headline. Its icon is the small picture
in voice channels; set it to Horali's avatar by hand in the Developer Portal.
