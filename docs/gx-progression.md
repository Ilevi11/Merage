# GX progression

GX adds a progression layer on top of the original game. It is opened with
**J** (Arabic layout: **ت**) and has four tabs. The server applies every rule;
the client only draws it. Both sides share the rules in `internal/gxprog`.

## Battle pass (season)

- 50 tiers of 1,000 pass XP each. Season 1: "Claudian Awakening".
- Pass XP comes from monster kills (2 + level/10; bosses +150), player kills
  (40), quests (60), daily missions (250), achievements (100) and mastery
  milestones.
  Monsters more than 20 levels below the character give no pass XP.
- The free track pays gold every tier and items or cash points every few
  tiers. The premium track (1,500 cash points, `/gxp premium`) pays cash
  points every tier plus better items. It also pays the tiers already reached.
- Kill streak bonus: +5% pass XP for every 20 chained kills, up to +50%.
- Peak hour (server time 21:00–22:00): pass XP ×2.
- Rewards are paid automatically. Items that do not fit the bags wait and are
  delivered as soon as there is room (retried every minute, or `/gxp claim`).
  An item missing from the server catalog is paid as 20,000 gold.

## Monster mastery

Every monster has its own kill counter. Reaching 50, 100, 200, 500, 1,000,
2,500 and 5,000 kills of the same monster pays a reward, each larger than the
last. A monster more than 20 levels below the character pays gold only.
Each milestone also adds +2% damage against that monster (up to +14%),
applied by the server to basic attacks and the first hit of skills.
The "monster log" tab lists the counters and the next milestone.

## Kill streaks, bosses and bounties

- Kills chained within 90 seconds build a streak; death or a pause breaks it.
  Streaks of 50, 100, 250, 500 and 1,000 pay a bonus; 250+ is announced.
- The first kill of each boss pays a one-time reward.
- Player kills count only when the victim is at most 20 levels lower and was
  not killed by the same player in the last ten minutes.
- Five player kills without dying put a bounty on the player (10 points per
  kill, up to 300). Whoever kills them collects it; it is announced.

## Daily missions and achievements

- Three missions a day, picked per character. Each pays gold and pass XP.
  One unfinished mission a day can be swapped for gold (`/gxp reroll N`);
  finishing all three pays a bonus.
- Three weekly missions (Monday to Sunday, the same for everyone): 2,500
  monster kills, 5 bosses and 10 daily missions. Each pays cash points, pass
  XP and a lucky bag; finishing all three pays a bigger bonus.
- Boss kills are announced to every player.
- 22 achievements (kills, bosses, PvP, streaks, dailies, quests, pass tier, monster
  log). Each pays cash points and unlocks a title. The chosen title shows over
  the character's name to everyone on the map.

## Protocol and storage

- The client sends `/gxp sync|mobs|premium|claim|title N` as chat text. The
  server answers with GX GM replies (`0x7F01`) starting with `GXP|`:
  `s` snapshot, `m` monster counters, `toast`/`news` messages, `t`/`tl` titles.
  The client never shows them in chat.
- Each character's progress is one JSON document in `GX_Progress`
  (`CharID`, `Data`) in the game database. It is saved every 30 seconds while
  it changes and when the character leaves the world.
