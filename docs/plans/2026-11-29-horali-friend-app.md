# Plan: Horali.exe (the friend version)

Date: 2026-11-29. Task file: `handoffs/horali-friend-app.md`.

## Goal

One friend gets one file, `Horali.exe`. They double-click it one time. After that, their Discord profile can show
**"Playing with Horali"** with Horali's live avatar, name, profile links and a status line. This is the same card as
"Playing with my_star", but for Horali.

The friend turns it on and off with Horaya's `/horali` command. It works exactly like `/mystar`:
`power:on|off`, `status:<text>`, `reset_status:True`, and no options shows the state.

The friend never touches `.env`, Node, or the Discord Developer Portal. All secrets stay on Horaya's host.

## Fixed facts

- Horali's Discord ID (the profile on the card): `371275541862678528`.
- Only one friend for now. Only the Horali card. Build it so that a second friend needs only one `.env` change.
- Horaya: repo `C:\Users\child\PROJECTS\DiscordBot` (GitHub `Horali/Horaya-Bot`), Flask + discord.py,
  hosted on Wispbyte. Read its `HANDOFF.md` and `mystar.py` first. Ask the user before a deploy.
- A bot cannot set a user's activity. The friend's PC must run a program that talks to the local Discord app (RPC).

## Design

### Horaya side (`DiscordBot` repo, new file `horali.py`, copy the shape of `mystar.py`)

1. `/horali` slash command, same options and replies as `/mystar`. Only IDs in `HORALI_USERS` (host `.env`,
   comma list) can use it. Others get the usual "Sorry, i only serve rara".
2. State is per user: `{user_id: {on, rev, status, at}}` in one JSON file. Default off.
3. `GET /horali/<user_id>` with header `X-Horali-Key`. It returns the state plus the card data:
   `{on, rev, status, profile: {displayName, username, avatar}}`. 404 for unknown users or a wrong key.
4. Horaya gets Horali's profile with its own bot token (`GET /users/371275541862678528`), cached for 10 minutes.
   Animated hash (`a_`) -> `.gif`, else `.png`, `?size=512`. Same rule as `avatarUrl()` in `index.js`.
5. `HORALI_KEY` is baked into the `.exe`, so it is not a real secret. It only stops random scans. The real guard
   is the `HORALI_USERS` allow-list. Never put a bot token in the `.exe`.
6. Tests in `tests/test_horali.py`, like `tests/test_mystar.py`.

### Friend side (this repo, new folder `horali/`)

1. `horali/horali.js`: a copy of `index.js` with these changes:
   - `CLIENT_ID` and `HORAYA_URL` and `HORALI_KEY` are constants in the code. No `.env`.
   - No bot token, no `fetchFriend()`, no `syncAppIcon()`. The card data comes from `GET /horali/<id>`.
   - The friend's ID comes from the RPC link after login (`client.user.id`). The friend types nothing.
   - Keep: the send queue, send-only-on-change, reconnect on a dead link, the `rev` re-send.
   - Single-instance lock on `127.0.0.1:47322` (not 47321, so it can run next to My Star on the user's PC).
   - No Activity Controller client.
   - Log to `%LOCALAPPDATA%\Horali\horali.log`, small, rotate at about 1 MB.
2. Install on first run: copy itself to `%LOCALAPPDATA%\Horali\Horali.exe`, add a `HKCU\...\Run` entry,
   start, and show one message box: "Horali is ready. Use /horali power:on in Horaya."
   `Horali.exe --uninstall` removes the Run entry and the folder.
3. No console window. Build a single `.exe` (Node SEA or `bun build --compile`) and set the Windows GUI subsystem.
   Pick the one that gives a working hidden `.exe`; write the choice in the task file.
4. `npm run build:horali` makes `dist/Horali.exe`. `dist/` is in `.gitignore`. Never commit the `.exe`.

### Discord app (the user does this; needs hCaptcha)

1. New application named `with Horali`. The name is the card headline.
2. Upload Horali's avatar as the app icon one time (the voice-channel icon). No icon sync in v1.
3. Give the Application ID to the build session. It is public and goes into the code.

## Steps for the build session

1. Horaya: `horali.py` + tests + register in `bot.py`. Small commits. Do not deploy yet.
2. This repo: `horali/horali.js` with a `--dry` mode that prints the card for a test user ID.
3. Build `Horali.exe`. Check: no window, one copy only, install and uninstall work.
4. Ask the user: add `HORALI_KEY` and `HORALI_USERS` (the user's own ID first, for a test) to the Wispbyte `.env`,
   then deploy.
5. Test on the user's PC with the user's own account: `/horali power:on`, check the card, `status`, `power:off`.
6. The user adds the friend's ID to `HORALI_USERS` and sends `Horali.exe`.
7. Write `horali/FRIEND.md`: 4 short steps for the friend, with the "More info -> Run anyway" warning.

## Catches

- Unsigned `.exe`: Windows SmartScreen shows "Windows protected your PC". The friend clicks More info, Run anyway.
  Some antivirus programs can flag a new unsigned `.exe`.
- Works only with the Discord desktop app on Windows, with "Share my activity" on.
- The friend must be in the Horaya server to use `/horali`.
- Horaya runs on plain HTTP (`IP:port`). The data is not secret, so this is acceptable for v1.

## Open questions for the user

- The default status line when the friend has not set one (Horaya `.env` `HORALI_DEFAULT_STATUS`).
- The friend's Discord ID (for `HORALI_USERS`).
