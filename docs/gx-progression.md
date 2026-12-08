# GX progression

> All rewards, bosses and events listed here are provisional; the full list to review before launch is in `docs/gx-content-registry.md`.

GX adds a progression layer on top of the original game. The server applies
every rule; the client only draws it. Both sides share the rules in
`internal/gxprog`.

- **Battle Pass** window: **Y** (Arabic layout **غ**).
- **Journal** window: **J** (Arabic layout **ت**). It holds achievements and titles, the bestiary and the leaderboards.

## Battle pass (season)

The season is one document that GMs edit in the admin console (F12 →
*Season & Battle Pass*). It holds:

- the name and subtitle;
- the banner picture;
- the number of tiers (1–100) and the XP per tier;
- the premium price in cash points;
- the end date;
- the free and the premium reward of every tier.

Each reward can hold gold, points and up to four items. The built-in first
season, *Claudian Awakening*, has 50 tiers.

**Claiming rewards.** Players claim each reached reward by clicking it, or
take them all with *Claim All*. Premium rewards need the premium pass. Buying
the pass later still lets a player claim the premium rewards of every tier
already reached. Items that do not fit the bags wait and arrive when there is
room (*Deliver*, or a retry every minute). An item missing from the server
catalog is paid as 20,000 gold.

**Pass XP sources:**

| Source | Pass XP |
| --- | --- |
| Monster kill | 2, plus 1 per 10 monster levels (none from monsters 20+ levels below) |
| Boss kill | +150 |
| Player kill | 40 |
| Quest | 60 |
| Daily mission | 250 |
| Weekly mission | 1,000 |
| Achievement | 100 |
| Mastery milestone | 40 or more |

**Bonuses:**

- Kill streaks add 5% pass XP for every 20 chained kills, up to +50%.
- During the peak hour (21:00–22:00 server time), monster and player-kill pass XP is doubled.

**Season end and new seasons.** After the end date no pass XP is earned, but
reached rewards can still be claimed. *Start Season N* raises the season
number. Every player's pass then restarts at tier 0; mastery, statistics,
achievements and titles are kept.

**Banners.** *Choose picture from PC...* opens the Windows file dialog. The
picture (PNG or JPEG) is scaled to at most 1920 pixels wide and saved as
`data/interface/gx/season/banner_<time>.png` beside the client. Other clients
need the same file in their data folder to show it; without it they show the
default picture.

## Monster mastery

Every monster has its own kill counter. Reaching 50, 100, 200, 500, 1,000,
2,500 and 5,000 kills of the same monster pays a reward, each larger than the
last. A monster more than 20 levels below the character pays gold only.

Each milestone also adds +2% damage against that monster, up to +14%. The
server applies it to basic attacks and to the first hit of skills.

## Kill streaks, bosses and bounties

- **Kill streaks.**
  - Kills chained within 90 seconds build a streak; death or a pause breaks it.
  - Streaks of 50, 100, 250, 500 and 1,000 pay a bonus.
  - Streaks of 250 and more are announced.
- **Bosses.** The first kill of each boss pays a one-time reward, and every boss kill is announced.
- **Player kills.**
  - A kill only counts when the victim is at most 20 levels lower and the same player has not killed them in the last ten minutes.
  - Five counted kills without dying put a bounty on the player: 10 points per kill, up to 300.
  - Whoever kills them collects the bounty, and it is announced.

## Missions and achievements

- **Daily missions.**
  - Three missions a day, picked per character. Each pays gold and pass XP, and finishing all three pays a bonus.
  - One unfinished mission a day can be swapped for gold (`/gxp reroll N`).
- **Weekly missions.**
  - Three missions per week (Monday to Sunday), the same for everyone: 2,500 monster kills, 5 bosses and 10 daily missions.
  - Each pays cash points, pass XP and a lucky bag; finishing all three pays a bigger bonus.
- **Achievements.**
  - 22 achievements cover kills, bosses, PvP, streaks, missions, quests, pass tier and the bestiary.
  - Each pays cash points and unlocks a title.
  - The equipped title shows over the character's name to everyone on the map.

## Protocol and storage

- **Client commands.** The client sends these commands as chat text: `/gxp sync|mobs|season|premium|deliver|claimall`, `/gxp claim f|p N`, `/gxp title N`, `/gxp top N` and `/gxp reroll N`.
- **Server replies.** The server answers with GX GM replies (`0x7F01`) starting with `GXP|`. The client never shows them in chat.

  | Record | Content |
  | --- | --- |
  | `s` | snapshot (JSON) |
  | `cfg` | season (JSON) |
  | `m` | monster counters |
  | `top` | leaderboard |
  | `toast` | notification, as `kind~title~body` |
  | `t`, `tl` | titles |

- **GM season commands.**
  - `/gxseason name|sub|tiers|xp|price|days|ends|banner <value>`
  - `/gxseason tier <n> f|p <gold> <points> <type:id:count,...>`
  - `/gxseason new`
  - `/gxseason default`
- **Storage.**
  - Each character's progress is one JSON document in `GX_Progress` (`CharID`, `Data`), saved every 30 seconds while it changes and when the character leaves the world.
  - The season is stored in `GX_Season` (`ID` 1).

## GX menu (Escape)

Escape opens a side menu listing every window as a tile: Character,
Inventory, Skills, Actions, Quests, Battle Pass, Achievements, Bestiary,
Leaderboards, the forge pages (Lapisia, Lapis, Recreation Rune), World Map,
Guild, Item Mall and, for GMs only, the Admin Console and Season Editor.
Tiles can be dragged to another position or section; the order is stored per
computer in `<user config>/shaiya-go/gx_menu.json` and "Reset layout" restores
the default. The footer opens Settings (still also on O), Character Select
and Exit. When another window is open, Escape closes it first.

The forge tiles open the blacksmith window on that page without an NPC
(`gxForge`); the server's enchant, link and recreation handlers never required
NPC proximity, so the forge NPCs can be removed.

## Settings page and daily check-in

The GX menu's Settings page (also O and the bottom-bar Options button)
regroups the original options as Graphics, Effects, Sound, Interface and
Gameplay tabs. Changes apply at once and are saved to CONFIG.INI; "Restore
defaults" keeps key bindings, display mode, window places and bag locks. Key
bindings still open the original key page.

Daily check-in (`/gxp attend`, menu tile "Check-in"): one gift per server
day along a 28-day calendar (`gxprog.AttendReward`). Missed days never reset
progress; days 7, 14, 21 and 28 give points and pockets and are announced.
Progress is stored as `attend` / `attendLast` in the character's GX_Progress
JSON and sent in the snapshot as `attend` / `attendToday`.
