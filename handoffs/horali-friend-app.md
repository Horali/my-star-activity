Status: active
Needs user: Make the "with Horali" Discord app and give its Application ID. Pick the default status line.
Updated: 2026-11-29
Agent: Claude desktop app, Opus 5.5
Touches: DiscordBot (Horali/Horaya-Bot): new horali.py, bot.py

## Goal and why

A friend gets one `Horali.exe`. Their profile shows "Playing with Horali" (ID 371275541862678528).
They control it with Horaya's `/horali`, the same as `/mystar`. All hard setup stays with the user.

## Current state

- Plan written: `docs/plans/2026-11-29-horali-friend-app.md`. No code yet.

## Next steps

1. Start a fresh session. Follow "Steps for the build session" in the plan.

## Open problems

- Unsigned `.exe` shows a SmartScreen warning. The friend must click "Run anyway".

## Decisions and lessons (keep)

- No secrets in the `.exe`. Horaya reads Horali's profile with its own bot token.
- The friend's ID comes from the RPC login, so the friend types nothing.
- One friend for now; an allow-list (`HORALI_USERS`) makes more friends a one-line change.

## Where to look

- The plan above, `index.js`, `../DiscordBot/mystar.py`, `../DiscordBot/HANDOFF.md`
