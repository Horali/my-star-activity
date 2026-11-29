Status: waiting
Needs user: Paste the 3 Horali lines in Wispbyte Configuration > Environment > Paste, click Import, say so.
Wispbyte is back on a temporary network: new IP 143.20.185.206:14797 (old IP dead). Web port did not answer yet.
Update HORAYA_URL in `.env` here (and in the Activity Controller's `horaya.json`), then rebuild Horali.exe.
Updated: 2026-11-29 01:40
Agent: Claude desktop app, Opus 5.5
Touches: DiscordBot (Horali/Horaya-Bot): horali.py, bot.py, tests/test_horali.py, README.md

## Goal and why

A friend gets one `Horali.exe`. Their profile shows "Playing with Horali" (ID 371275541862678528).
They control it with Horaya's `/horali`, the same as `/mystar`. All hard setup stays with the user.

## Current state

- Discord app "with Horali": ID 1576303556221468762 (`.env` HORALI_CLIENT_ID), icon = Horali's avatar.
- Friend ID: 259945602018705408. Default status: "Just vibing".
- Horaya: `/horali` and `GET /horali/<id>` done, 8 tests, pushed. Not live: Wispbyte node FREE-EU-RO-15 is
  offline (their outage, 2026-11-29). Panel power/console/files do not work until it is back.
- Host `.env` lines (not pasted yet): `HORALI_KEY=<repo .env value>`,
  `HORALI_USERS=371275541862678528,259945602018705408`, `HORALI_DEFAULT_STATUS=Just vibing`.
- Local test on the user's PC passed: card "with Horali / Horali / Just vibing" with the avatar showed on the
  user's profile; status change and power off worked. Test copy removed. My Star was restarted.
- `dist/Horali.exe` is built with the real app ID, Horaya URL and key. Do not send it before Horaya is live.

## Next steps

1. After the paste: Start/Restart Horaya in the Wispbyte panel. Check the log for "Synced N slash command(s)".
2. `curl <HORAYA_URL>/horali/371275541862678528` with `X-Horali-Key` must answer 200 with the real profile.
3. The user runs `/horali` (no options) in Discord: it must say "Horali activity is off".
4. Tell the user to send `dist/Horali.exe` and the steps in `horali/FRIEND.md` to the friend.
5. When done: remove this file and its line in `HANDOFF.md`; move lasting facts to `HANDOFF.md`.

## Open problems

- Unsigned `.exe`: SmartScreen warning; the friend clicks "More info > Run anyway". Antivirus can flag it.
- Discord shows one app card: the one that changed last. On the user's PC, My Star and Claude Code RPC compete.
  Not a problem for the friend.
- My Star starts with the card off while Horaya is offline (it waits for Horaya's answer). During the outage it
  runs with a preload that empties HORAYA_URL (card always on, `/mystar` ignored). After Horaya is back,
  restart it normally with `start-hidden.vbs`.

## Decisions and lessons (keep)

- Go, not Node SEA: Node 26 `.exe` is about 100 MB; Go with `-H windowsgui -s -w` is about 6 MB and hidden.
- No background reader on the pipe: a sync Windows pipe blocks a write while a read waits. Each call writes and
  then reads, with a 10 s limit. A ping each tick finds a dead link after a Discord reload.
- `cmd.exe` does not read Go's `\"` quoting: use `SysProcAttr.CmdLine` for the delete-after-exit command.
- Settings go in with `-ldflags -X` from `.env`, so the Horaya address and key are not in git.

## Where to look

- `horali/README.md`, `horali/main.go`, `horali/rpc.go`, `../DiscordBot/horali.py`
