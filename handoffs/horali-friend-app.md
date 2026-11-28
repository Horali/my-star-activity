Status: waiting
Needs user: OK to stop My Star for a moment (Discord shows only one app card; My Star hides Horali on the user's PC). Paste the Horali lines into the Wispbyte `.env` when the node is back.
App: "with Horali", ID 1576303556221468762 (in `.env` as HORALI_CLIENT_ID), icon = Horali's avatar. Local test: Horali.exe connected, Horaya local said on, "Card on" with no Discord error, but the profile shows only "with my_star".
Updated: 2026-11-29 01:30
Friend ID: 259945602018705408. Default status: "Just vibing" (changeable with /horali status).
Horaya down: Wispbyte node FREE-EU-RO-15 is offline (their outage). Panel power/console/files do not work until it is back.
Agent: Claude desktop app, Opus 5.5
Touches: DiscordBot (Horali/Horaya-Bot): horali.py, bot.py, tests/test_horali.py, README.md

## Goal and why

A friend gets one `Horali.exe`. Their profile shows "Playing with Horali" (ID 371275541862678528).
They control it with Horaya's `/horali`, the same as `/mystar`. All hard setup stays with the user.

## Current state

- Horaya: `/horali` and `GET /horali/<id>` are done, tested (8 tests) and pushed. Not deployed (no restart yet).
- This repo: `horali/` (Go app, `build.mjs`, `README.md`, `FRIEND.md`), `npm run build:horali`, `npm run dry:horali`.
- Tested on the user's PC with a fake app ID: hidden, install + Run entry, one copy only, uninstall, RPC pipe
  handshake (Discord answered "Invalid Client ID", as expected). `--dry` against a local Flask copy of horali.py.
- Repo `.env` has `HORALI_KEY` (generated) and an empty `HORALI_CLIENT_ID`.

## Next steps

1. User gives the Application ID. Put it in `.env` as `HORALI_CLIENT_ID`. Run `npm run build:horali`.
2. Card test before any deploy: run a local Flask with `horali.register_web` (HORALI_KEY = the `.env` value,
   HORALI_USERS = 371275541862678528), build with `HORAYA_URL=http://127.0.0.1:5055`, run it, `horali.run(...)` on.
3. Ask the user, then add to Wispbyte `.env`: `HORALI_KEY`, `HORALI_USERS` (user's ID first), `HORALI_DEFAULT_STATUS`.
   Restart Horaya. Rebuild with the real `HORAYA_URL`. Test `/horali power:on`, `status`, `power:off`.
4. Add the friend's ID to `HORALI_USERS`. Send `dist/Horali.exe` and `horali/FRIEND.md`.
5. When done: remove this file and its line in `HANDOFF.md`; move lasting facts to `HANDOFF.md`.

## Open problems

- Unsigned `.exe`: SmartScreen warning; the friend clicks "More info > Run anyway". Antivirus can flag it.
- The app icon (voice-channel icon) is set by hand; no icon sync.

## Decisions and lessons (keep)

- Go, not Node SEA: Node 26 `.exe` is about 100 MB; Go with `-H windowsgui -s -w` is about 6 MB and hidden.
- No background reader on the pipe: a sync Windows pipe blocks a write while a read waits. Each call writes and
  then reads, with a 10 s limit. A ping each tick finds a dead link after a Discord reload.
- `cmd.exe` does not read Go's `\"` quoting: use `SysProcAttr.CmdLine` for the delete-after-exit command.
- Settings go in with `-ldflags -X` from `.env`, so the Horaya address and key are not in git.

## Where to look

- `horali/README.md`, `horali/main.go`, `horali/rpc.go`, `../DiscordBot/horali.py`
