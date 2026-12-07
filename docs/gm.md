# GM commands

The maintained GM guide has moved to the
[GitHub Wiki — GM commands](https://github.com/Spelunkern/Shaiya-GX/wiki/GM-Commands).
It covers authority, syntax, examples, limits, transient spawns and protocol.

The editable documentation source is [docs/wiki/gm-commands.md](wiki/gm-commands.md).

A GM can preview rain with `/weather 1` or snow with `/weather 2`. The preview lasts ten minutes and applies only to their session. `/weather 0` cancels the preview and restores the map’s scheduled weather.

`/notice message` broadcasts custom text. `/notice index1` broadcasts notice 1 from the SQLite catalog.

`/cure` restores HP, MP and SP, clears active debuffs, and resets skill, consumable and mount cooldowns.

Clicking the map or minimap as a GM moves the character directly. The destination
map still loads when it changes. The click skips the portal effect and keeps the
current camera mode and orbit. If the landing is inside a portal, it activates
only when the character leaves and enters again. The client resolves a walkable
floor in the destination collision geometry, then the server uses that height as the
starting point for movement and fall damage. An unsupported destination
returns the character to the source.

## GX admin panel (F12)

GM characters open the in-game admin panel with F12 (other players keep F12
as a screenshot key). Every panel action is one of the GM commands below, so
the server keeps checking the GM role; structured answers are `GXA|` GM
replies that the client hides from chat.

| Command | Effect |
| --- | --- |
| `/give name type id [qty]` | Item to an online character |
| `/money name amount` | Set an online character's money |
| `/points name amount` | Set an account's cash points (online or offline) |
| `/kick name [reason]` | Disconnect a character |
| `/ban name reason` / `/unban name` / `/bans` | Account bans with reason (`GX_Bans`) |
| `/players` / `/pinfo name` | Online list; stats, money, points and items |
| `/mmakeat mobid qty x z` | Spawn monsters around a point of the current map |
| `/tp x z [mapid]` | Teleport to world coordinates |
| `/bossevent [mobid]` | Start a Claudian Hunt now (random GX boss when no id) |

Fly mode is client presentation for turbo GMs: no gravity, Space rises, Ctrl sinks.

## Claudian Hunt (off until launch planning)

Thirty minutes after start and then every two hours (while players are
online), one of the GX Claudian bosses awakens in its home map and a server
notice tells everyone where. The boss does not respawn and leaves after 90
minutes; the player who kills it is announced to the world.

## Daily login reward

The first character entry of an account on a new server-local day adds 100
cash points (`GX_DailyReward` keeps the last claimed day) and shows a notice.
