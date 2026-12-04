# Teleport runes

Set item **Special** to **47** and **ReqVg** (Variant/Vg) to the index of a
`[Rune_N]` section in the server's `data/game/TeleportRunes.ini`. Use the
same values in the client's `Item.SData` and in SQLite's `PS_GameDefs_Items`.
Several items may share a section. World loads the file at startup.

Each section contains `Light=(MapID, X, Y, Z)` and
`Fury=(MapID, X, Y, Z)`. The supplied configuration keeps these destinations.

| Index | Item ID | Rune | Light map | Fury map |
| ---: | ---: | --- | ---: | ---: |
| 1 | 100131 | Capital Recall Rune | 35 | 36 |
| 2 | 100132 | Bootleggery Recall Rune | 42 | 42 |
| 3 | 100133 | Arena Recall Rune | 40 | 40 |
| 4 | 100138 | Guild House Teleport Stone | 51 | 52 |
| 5 | 100169 | Legacy transport rune | 200 | 200 |

Map 200 is absent from the standard GX installation, so travel to it fails.
Travel takes five seconds. World checks map access and consumes the rune
when it saves the transfer. A guild house destination opens or reuses the
member's private instance when the guild has purchased and enabled its house.

## Editing and upgrading

Edit the two destinations in `TeleportRunes.ini` and restart GX World.
Migration 47 restores the five item indices in SQLite.

To carry over a customized installation from the gatekeeper-based version,
stage its server catalog using the command below. This extracts both faction
destinations to `TeleportRunes.ini` and removes the five former transport
gatekeepers from the staged `NpcQuest.SData`.

```sh
go run ./cmd/preparetransport \
  -npc /path/to/server/data/game/NpcQuest.SData \
  -out /path/to/new-server-staging-directory
```

Run the same command against the client NPC catalog separately to preserve
its localized strings. Pass `-items /path/to/client/data/Item/Item.SData`
to stage the matching client item indices too. With backups in place, install
the staged files in their respective client and server data directories.
Use the INI extracted from the server catalog for GX World.
