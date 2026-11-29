Status: blocked
Needs user: no. Blocked on Wispbyte: during its incident only "game server ports" take outside connections, and TCP to 14797 times out.
Updated: 2026-11-29 19:20
Agent: Claude desktop app, Opus 5.5
Touches: DiscordBot (Horali/Horaya-Bot): horali.py, bot.py, tests/test_horali.py, README.md

## Goal and why

A friend gets one `Horali.exe`. Their profile shows "Playing with Horali" (ID 371275541862678528).
They control it with Horaya's `/horali`, the same as `/mystar`. All hard setup stays with the user.

## Current state

- Discord app "with Horali": ID 1576303556221468762 (`.env` HORALI_CLIENT_ID), icon = Horali's avatar.
- Friend ID: 259945602018705408. Default status: "Just vibing".
- Horaya is live with `/horali` (Wispbyte `.env` has HORALI_KEY, HORALI_USERS, HORALI_DEFAULT_STATUS; restarted
  2026-11-29 16:45, "Synced 4 slash command(s)"). `/horali` in #admin answered "Horali activity is off".
- Wispbyte moved Romania servers to a temporary network: IP 143.20.185.206 (old 78.154.103.20 is dead).
  I made the subdomain `horaya.wispbyte.app` (it follows the node). DNS goes through Cloudflare.
- Repo `.env` HORAYA_URL = `http://horaya.wispbyte.app:14797`. `dist/Horali.exe` is built with it.
- 2026-11-29 19:17: full local test passed on the user's profile (install, card "with Horali", power off,
  uninstall), with a fake Horaya on 127.0.0.1. Not tested yet: the `.exe` against live Horaya.
- Claude Code RPC (Run entry ClaudeRPC) and My Star both hide the card on the user's PC; stop both for a test.
- My Star runs with a preload that empties HORAYA_URL (card always on) while Horaya's web port is blocked.

## Next steps

1. When the port opens: test `GET /horali/371275541862678528` (header X-Horali-Key) on
   `http://horaya.wispbyte.app:14797`, `https://horaya.wispbyte.app` and `http://143.20.185.206:14797`.
   Put the one that works in `.env` HORAYA_URL (prefer the subdomain), then `npm run build:horali`.
2. Live test with the user's account: install `dist/Horali.exe`, `/horali power:on`, check the card, power off,
   then `Horali.exe --uninstall` (My Star hides the card on the user's PC; stop it during the test).
3. Restart My Star normally: `start-hidden.vbs` (it now uses the new HORAYA_URL).
4. The user sends `dist/Horali.exe` and the steps in `horali/FRIEND.md` to the friend.
5. When done: remove this file and its line in `HANDOFF.md`; move lasting facts to `HANDOFF.md`.

## Open problems

- Unsigned `.exe`: SmartScreen warning; the friend clicks "More info > Run anyway". Antivirus can flag it.
- Discord shows one app card: the one that changed last. Not a problem for the friend.

## Decisions and lessons (keep)

- Go, not Node SEA: Node 26 `.exe` is about 100 MB; Go with `-H windowsgui -s -w` is about 6 MB and hidden.
- No background reader on the pipe: a sync Windows pipe blocks a write while a read waits. Each call writes and
  then reads, with a 10 s limit. A ping each tick finds a dead link after a Discord reload.
- `cmd.exe` does not read Go's `\"` quoting: use `SysProcAttr.CmdLine` for the delete-after-exit command.
- Settings go in with `-ldflags -X` from `.env`, so the Horaya address and key are not in git.
- Bake a name, not an IP, into the `.exe`: Wispbyte IPs can change.

## Where to look

- `horali/README.md`, `horali/main.go`, `horali/rpc.go`, `../DiscordBot/horali.py`
