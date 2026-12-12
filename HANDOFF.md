# Handoff: my-star-activity

Discord Rich Presence program. It shows "Playing with my_star" with my_star's live avatar.
Repo: github.com/Horali/my-star-activity (private). Read `README.md` for setup.

## Active tasks

- First real run on Discord: `handoffs/first-live-run.md`

## Key facts

- Node 26, ES modules. Library: `@xhayper/discord-rpc` (supports `detailsUrl`, `stateUrl`, `largeImageUrl`).
- `index.js`: reads `.env` (CLIENT_ID, BOT_TOKEN, FRIEND_ID) and `config.json`.
- Avatar comes from `GET /users/{id}` with the bot token, every `refreshMinutes`.
- Headline: the activity `name` field (`with <display name>`). Discord uses it over the app name. It does NOT hide the
  voice list icon (tested 2026-12-12). The icon loss came from a double send (see below). Horali.exe does not send `name`.
- Card layout (both cards): name line = username, button = display name. Horaya swaps the two
  profile fields for Horali.exe (`horali.py` ProfileCache), so no new exe was needed.
- Never use a user token (selfbot). Never commit `.env`.
- `OWNER_ID` in `.env`: the card shows only on that account. Discord closes the RPC link on an account switch,
  and "ready" then gives the new account.

- Send the card ONCE per connect. A second send (the old startup `resend` flag) removed the voice list icon
  (fixed 2026-12-12). Re-sends on a real change are fine.

- The voice list tooltip ("Playing ...") shows the Discord APP name, not the card `name`. The API cannot change an app name,
  so it is set by hand in the Developer Portal (now "with my_star", the stable username, 2026-12-12). The card headline follows the display name by itself.

## Activity Controller

- `controller-client.mjs` (a copy from DiscordActivityController) checks in at `127.0.0.1:47400` every 2 s.
- The card shows only when Horaya says on AND the light is green or `none` (no controller). The controller switch sets Horaya's My Star state (`POST /mystar`), so it is one switch with `/mystar`.

## Horali.exe (friend version, done 2026-11-29)

- Go app in `horali/` (about 6 MB, no console). Build: `npm run build:horali` -> `dist/Horali.exe` (never commit).
  Settings go in with `-ldflags -X` from `.env`: HORALI_CLIENT_ID, HORAYA_URL, HORALI_KEY.
- HORAYA_URL is `https://horaya.wispbyte.app` (a name, not an IP: Wispbyte IPs change). Horaya side: `../DiscordBot/horali.py`.
- Live test passed on the user's profile: install, `/horali power:on`, card, power off, uninstall.
- On the user's PC, My Star and the Claude Code card (Run entry ClaudeRPC) hide the Horali card: Discord shows the newest card only.
- Sync Windows pipes block a write while a read waits: no background reader. `cmd.exe` needs `SysProcAttr.CmdLine`.
- `HORALI_ONLY_USER` in `.env` = the friend's ID (259945602018705408); a Horaya 404 turns the card off.
  The manifest (`horali.rc` -> `rsrc_windows_amd64.syso`, built with msys2 windres) stops the PCA box.
- Card text cannot render custom emotes (plain text). Idea, not built: emote as `small_image` from the emoji CDN.
- To add a friend: add the ID to HORALI_USERS on Wispbyte and restart Horaya. Friend steps: `horali/FRIEND.md`.

## Where to look

- `index.js`, `config.json`, `README.md`, `.env.example`
