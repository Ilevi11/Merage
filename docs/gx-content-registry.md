# GX content registry (provisional)

Everything below is **placeholder content** added while the systems were
being built. Bosses, rewards, drop lists, numbers and events are all expected
to be redesigned together before launch. This file is the single list of what
exists today, where it lives in the code, and what it currently gives, so
each item can be reviewed and changed one by one.

Status legend: **On** = active now, **Off** = built but switched off,
**GM** = only by GM command.

## 1. Events and announcements

| Event | Status | Where | What it does now |
|---|---|---|---|
| Claudian Hunt (world boss) | Off (`gxEventsEnabled = false`); GM: `/bossevent [mobid]` | `server/internal/world/gx_boss_event.go` | Every 2 h (first after 30 min) one Claudian boss awakens in its home map for 90 min; location and killer are announced. |
| Account daily login points | Off (same switch) | `server/internal/world/gx_daily.go` | 100 cash points once per account per day. |
| Daily check-in calendar | On | `gxprog.AttendReward`, `/gxp attend` | See section 5. |
| Peak hour | On | `gxprog.PeakHour = 21` | Double battle pass XP from 21:00 to 22:00 server time. |
| Season start news | On | `gx_season.go` | "Season N has begun!" when a GM starts a new season. |
| Boss kill news | On | `gxCreditKill` | "X has slain the boss Y!" for any boss kill. |
| Kill streak news | On | `gx_progress.go` | Announced at streak 50, 100, 250, 500, 1000. |
| PvP bounty / WANTED | On | `gx_progress.go` | A player with 5+ PvP kills in a row gets a bounty; announced; collector announced. |
| Title news | On | `gxCheckAchievements` | Announced for the titles of achievements 4, 7, 10, 12, 16, 21 (1-based). |
| Check-in milestone news | On | `/gxp attend` | Days 7, 14, 21 and 28 are announced. |

### Bosses (Claudian Hunt list)

`claudianBosses` (mob id → home map): 5047 → 62 Kalamus Cave, 5048 → 63
Aurizen Ruins, 5050 → 68 Skulleron, 5052 → 69 Astenes, 5054 → 70 Kanos
Illium, 5055 → 71 Valdemar Regnum, 5056 → 72 Palaion Regnum, 5057 → 74
Cryptic One's Throne, 5059 → 75 Stable Erde, 5061 → 76 Hypnosis Ruins,
5062 → 77 Arcanus Ruins, 5063 → 78 Arcanus Ruins 2F, 5065 → 81 Greed Valley.

A monster also counts as a boss (`gxIsBoss`) when it is in that list, or has
a respawn of 1 h or more, level 15+ and 20,000+ HP.

## 2. Battle pass (season)

Configured from the admin console (Season & Battle Pass), stored in table
`GX_Season`. Defaults (`gxprog.DefaultSeason`):

- Season 1 "Claudian Awakening", 50 tiers, 1,000 XP per tier, premium 1,500 points, no end date.
- Free tier t: 3,000 × t gold; every 5th tier a Mini Sun EXP Stone (Small after 25); t%5==2 Great Healing Potion ×20; t%5==4 Health Remedy ×3; every 10th tier 10 × t points + Lucky Bag; tier 50: 500 points, Big Lucky Bag, Sun EXP Stone.
- Premium tier t: 15 points + 2,000 × t gold; even tiers cycle Etain Potion, Mini Sun Stone, Teleport Stone, Mysterious Charm, Small Sun Stone, Victory Firework, Linking Hammer Lv1, Lucky Bag; tier 10 Linking Hammer Lv1 + Lucky Bag + Dragon Charm; 20 Lapis Pocket + Tiger Charm; 30 Hard Pocket + Phoenix Charm + Linking Hammer Lv3; 40 Linking Hammer Lv5 + Big Lucky Bag; 50: 1,000 points + Ultimate Pocket + Lapis Pocket + Sun Stone.

Pass XP sources (`gxprog` constants): monster 2 + level-based, boss 150,
first kill of a boss 300, PvP kill 40, daily mission 250, achievement 100,
quest 60. Monsters 20+ levels below give nothing. Kill streak bonus +5 % per
20 kills (max +50 %), streak window 90 s.

## 3. Monster mastery (bestiary)

Milestones per monster: 50, 100, 200, 500, 1,000, 2,500, 5,000 kills.
Each milestone gives +2 % damage against that monster (max +14 %) and
`MasteryReward`: gold (level + 10) × 150 × k², 40 × k pass XP, plus:

| Milestone | Extra |
|---|---|
| 100 | Mini Sun EXP Stone |
| 200 | Small Sun EXP Stone, Great Healing ×20 |
| 500 | 20 points, Sun EXP Stone |
| 1,000 | 50 points, Lucky Bag, Linking Hammer Lv1 |
| 2,500 | 100 points, Lapis Pocket, Hard Pocket |
| 5,000 | 250 points, Big Lucky Bag, Ultimate Pocket |

Monsters far below the character only pay the gold.

## 4. Streaks, bosses and PvP

- Kill streak milestones 50, 100, 250, 500, 1,000: gold (level + 10) × 300 × k, 50 × k XP, points 10 × k from the third.
- First kill of each boss: 50 points, 300 XP, Lucky Bag.
- PvP bounty from a 5-kill streak: 10 points per kill in the streak (max 300) to whoever ends it.
- PvP anti-farm: no credit for victims more than 20 levels apart or killed in the last 10 minutes.

## 5. Daily check-in (28 days)

`gxprog.AttendReward(day)`: 20,000 + 2,500 × day gold, plus

| Day | Extra |
|---|---|
| 7 | 50 points, Lucky Bag |
| 14 | 100 points, Lapis Pocket |
| 21 | 150 points, Big Lucky Bag |
| 28 | 300 points, Ultimate Pocket, Big Lucky Bag |
| day % 7 == 3 | Small Sun EXP Stone |
| day % 7 == 5 | Linking Hammer Lv1 |
| other even days | Great Healing ×20 |
| other odd days | Mini Sun EXP Stone |

Missed days never reset the calendar.

## 6. Missions

Daily (3 picked per character per day from): slay 150, slay 400, defeat a
boss, defeat 3 players, 75 kill streak, a mastery milestone, earn 1,500 pass
XP, complete 3 quests. Each pays level × 400 + 5,000 gold and 250 XP; all
three: 30 points + Mini Sun EXP Stone. One swap per day for level × 1,000 +
10,000 gold.

Weekly (same for everyone): slay 2,500, defeat 5 bosses, complete 10 daily
missions. Each: 60 points, 1,000 XP, Lucky Bag; all three: 100 points, Big
Lucky Bag, Small Sun EXP Stone.

## 7. Achievements and titles

22 achievements (`gxprog.Achievements`), each giving its points + 100 pass
XP and unlocking a title. Grades in the journal: the 1st goal of a kind is
Bronze, then Silver, Gold, Platinum.

Hunter 100 kills (10) · Monster Slayer 1,000 (30) · Exterminator 10,000 (100)
· Legend of the Hunt 50,000 (300) · Boss Breaker 1 boss (20) · Titan Bane 25
(80) · Lord of Bosses 100 (200) · Warrior 10 players (20) · Warlord 100 (80) ·
Conqueror 1,000 (300) · Unstoppable 100 streak (30) · Hurricane 500 streak
(150) · Dedicated 7 dailies (20) · Devoted 30 (80) · Season Star tier 25 (50)
· Season Champion tier 50 (200) · Scholar of Beasts 25 first milestones (100)
· Beast Expert 1 mastered monster (100) · Adventurer 25 quests (40) · Wayfarer
150 quests (150) · Beastmaster 10 mastered monsters (300) · Living Legend 100
dailies (250).

## 8. Interface systems

- GX menu (Esc, dock button, O for settings): every window as a draggable tile; GM tiles; settings page; check-in page.
- Forge without NPC: Lapisia, Lapis and Recreation Rune open from the menu (the forge NPCs can be removed).
- Battle Pass window (Y), Journal (J: achievements, bestiary, leaderboards), dock buttons, tier-up splash, toasts.
- Admin console (F12): dashboard and season editor.
- Window theme: optional recolour of the original window art to the GX night blue (`internal/app/gx_theme.go`), off by default; Settings > Interface > Blue window colours, after a restart.
- Inventory rebuilt in the GX style (`internal/app/gx_inventory.go`, layout in `internal/ui/inventory.go`). Next windows to rebuild: skills, character status, quests, guild, warehouse, shops.

## 9. Engagement systems (GX menu > Events & Rewards)

All in `internal/gxprog/gxevents.go` (values) and
`server/internal/world/gx_events.go` (state, stored as GX_Season ID 2).

- **Golden hour** (On): every day a random 30-minute window between 12:00 and 23:00 server time doubles battle pass XP (stacks with the 21:00 peak hour); announced when it starts.
- **Wanted monster** (On): one regular monster of level 10-80 per day, the same for everyone; the first hunter gets (level + 10) × 2,000 gold, 50 points, 500 XP and a Lucky Bag; announced.
- **Weekly server challenge** (On): 100,000 monster kills by the whole server per week; every player with 50+ kills that week collects 100 points, 1,500 XP, Big Lucky Bag and Small Sun EXP Stone.
- **Boss timetable**: the Claudian bosses and every boss slain since the server started, with respawn countdowns and last killer (in memory, resets with the server).
- **Lucky wheel** (On): one spin per day. Weights: 30K gold 30, Healing ×20 18, Mini Sun Stone 15, 100K gold 12, 20 points 9, Linking Hammer 7, Lucky Bag 5, 100 points 3, Ultimate Pocket 1. The two rarest are announced.
- **GX Journey** (On): 10 steps in order (100 kills, tier 3, 5 quests, 3 dailies, a boss, 5 bestiary milestones, 1,000 kills, tier 10, 5 PvP kills, 1 mastered monster), each with a reward; completion announced.
- **Collections** (On): Healer's Satchel (+1 %), Sun Seeker (+2 %), Fortune's Favour (+1 %), Smith's Hammers (+2 %), Treasure Hunter (+3 %), Guardian Charms (+2 %). Registering uses the item up; a complete set adds its % damage against monsters permanently; completion announced.
- **Rare drop news** (On): picking up a monster drop whose name contains Heroic, Dread, Legendary, Ultimate, Divine, Ancient or Epic is announced.
- **Player card**: click a player in the leaderboards (online players only).
- **Guild leaderboard**: guilds ranked by members' kills + 50 × bosses + 5 × PvP kills.
