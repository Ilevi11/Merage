# Client tables, text and configuration

[Format catalog](data-formats.md) · [Server formats](format-server.md)

![Item and equipment records in GX Studio](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-equipment.png)

*An equipment record and its resolved model. The table supplies identity and presentation fields. The linked mesh and texture supply the geometry and pixels.*

[SData](#sdata) · [INI](#ini) · [CFG](#cfg) · [TXT](#txt) · [JSON](#json)

## SData

![SDATA: One record decoded from Character/Skill.SData](media/samples/sdata.png)

*One record decoded from Character/Skill.SData.*

`.SData` is a family of schemas. The selected reader determines group
boundaries, record widths, string encoding and IDs. Use the parser for that
table and episode when editing or importing. [SData readers](../../internal/data/sdata)

| Client file | Contents and use |
|---|---|
| `Item/Item.SData` | Item categories and records keyed by type and type ID. GX loads names, descriptions, icon/model selectors and item attributes for presentation. The server resolves its own definitions and validates inventory changes. [Item reader](../../internal/data/sdata/item.go) |
| `Character/Skill.SData` | EP5 skill groups with nine rank slots. Supplies linked icons, animations, tooltips, costs, targeting and effect metadata. [Skill reader](../../internal/data/sdata/skill.go) |
| `Monster/NpcSkill.SData` | Same nine-slot record family with its own one-based skill IDs. Wire level 100 selects rank one here. [Skill reader](../../internal/data/sdata/skill.go) |
| `Monster/Monster.SData` | Monster definition rows supplying client display and related metadata. MON separately links the model, animation and sound. [Monster reader](../../internal/data/sdata/monster.go) |
| `Npc/NpcQuest.SData` | NPC definitions and service metadata, quest definitions, rewards and item-to-quest relationships. The client uses its local copy to draw NPC and quest UI. [NPC reader](../../internal/data/sdata/npc.go) · [Quest reader](../../internal/data/sdata/quest.go) |
| `Item/Cash.SData` | Native shop product index, categories, icons, prices and bundled item entries. GX accepts the old root path as a fallback. GX Server handles purchases using its server product data. [Cash reader](../../internal/data/sdata/cash.go) · [Item Mall](item-mall.md) |

![Player skill records opened in GX Studio](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-player-skills.png)

*Player skill SData in Studio. Fields belong to one skill rank in its group.*

### SData binary layouts

All lengths and counts in the decoded payload are little-endian signed
32-bit integers. `str` is a byte length followed by that many bytes.
The supported SEED envelope has a 64-byte header. At offset 40 it stores
a checksum word, followed by the decoded length at 44, or at 48 if that
word is zero. Encrypted payload blocks start at 64 and are 16 bytes each.
Plain files start directly at the first count. [Envelope reader](../../internal/data/sdata/seed.go)

| Table | Layout after unpacking |
|---|---|
| Item | `list(list(item))`. Each item has two strings (name, description), then an 81-byte body: `u8 type, id, model, icon; u16 minLevel; u8 country, classes[6], growth, type2, type3; u16 requiredStats[6], reqVG; u8 reqOG, reqIG, range, attackTime, attribute, special, slots; u16 quality, attack, attackAdd, defense, resist, recoveryHP, recoverySP, recoveryMP, stats[6]; u8 speed, expAbsorb; u32 buy, sell; byte[4] grade/drop; u8 server, count`. |
| Skill and NPC skill | `i32 groupCount`, then nine entries per group. Each entry stores `str name, str description, byte[116] payload`. Offsets below are relative to that payload. |
| Monster | `list(str name, u16 model, u16 level, u8 AI, u32 HP, u8 scale, u8 size, u8 element, u32 normalTime, u8 normalStep, u32 chaseTime, u8 chaseStep, (u8 attackType, u8 attackAnimation)[3], u8 attackPlus3, u16 questItem)`. |
| Cash | `list(u32 index, u32 category, u32 icon, u32 cost, (u32 itemID, u8 count)[24], str name, str code, str description)`. There are 136 fixed bytes before the first string. |

### Consumable spell references

For spell-based consumables, item `Range` is the skill ID and `AttackTime`
is the rank. The native Item.SData field stores only the low byte of the ID.
SQLite stores the full ID. GX resolves documented aliases by item identity
when reading either source. The referenced rank must exist in the client
skill catalog and in `PS_GameDefs_Skills`.

### Skill payload offsets

| Offset | Fields |
|---|---|
| 0–16 | Level at 0 (`u8`), icon at 1 (`u16`), animation at 3 (`u8`), NPC visual at 4 (`u16`), player toggle at 5 (`u8`), sound at 6 (`u16`), required level at 8 (`u16`), faction at 10 and six class bytes at 11. |
| 18–39 | Points, show, attack and effect at 18–21. Detail at 22 (`u16`), weapon flags from 24, shield flag at 39. |
| 40–60 | SP at 40 and MP at 42 (`u16`), ready time at 44, reset time at 45 (`u16`), reach at 47, attribute at 49, prerequisite at 52 (`u16`), success type/value at 54–55, target at 56, apply range at 57, multiattack at 58, keep time at 59 (`u16`). |
| 67–95 | Damage type at 67, damage at 68, periodic damage type at 74, periodic damage at 75, extra damage at 81. Damage arrays are three `u16` values. Three ability entries at 87, 90 and 93 each contain `u8 type, i16 value`. |
| 96–115 | Heal at 96 and periodic heal at 102, each three `i16` values. HP limit at 110, fixed range flag at 111, change type at 112 and level at 114 (both `u16`). |

Unlisted bytes are left uninterpreted by this reader. The visual selector
and player toggle views overlap at byte 5. [Skill reader](../../internal/data/sdata/skill.go)

### Editing skill behavior in GX Studio

The group index is the skill ID. The first payload byte is the rank. A blank
rank has rank zero. Keep player and NPC groups separate, especially when an
NPC and a player definition share an ID. Make matching edits in the client
catalog and the server database for fields used by both. Names, descriptions,
icons, animation and visual/audio selectors belong to the client catalog.
Combat and requirements are enforced by World.

| Fields | Meaning |
|---|---|
| `Name`, `Description`, `Icon`, `Animation`, `VisualCode`, `Sound` | Display name and tooltip, icon index, action and visual/audio selectors. Some skill IDs have dedicated client recipes. A numeric selector alone does not create a new effect asset. |
| `ReqLevel`, `Country`, six class flags, `SkillPoint`, `TypeShow` | Learning level, faction, permitted classes, point cost and display category. Show values 0–4 are legacy/hidden, passive, basic, combat and special. |
| `NeedWeapon1`–`NeedWeapon15`, `Shield` | Allowed equipment for the cast. These flags describe a requirement, separate from the attack category. |
| `Grow`, `Disable` | Preserved legacy fields. GX uses unified progression. Use abilities 32–34 for supported combat category locks. |
| `SP`, `MP`, `ReadyTime`, `ResetTime` | Resource costs, preparation in quarter-seconds and reuse in seconds. Authored reuse of 0 or 1 second has no per-skill cooldown in GX. |
| `PrevSkillID` | A chain requires the named skill to be cooling down. Zero leaves the chain unrestricted. Effect 96 bypasses this condition. |
| `TypeAttack`, `TypeEffect`, `TypeDetail` | Roll category, execution family and specific mechanic. Attack values 1, 2 and 3 are melee, ranged and magic. The server uses melee as the default when an active skill uses 0. |
| `SuccessType`, `SuccessValue`, `StateType` | Modes 1–3 use the configured percent as an additional hit roll in the general attack path. Mode 0 uses the normal hit check alone. Specialized effects can interpret these fields differently. State class selects status resistance/protection. |
| `AttackRange`, `ApplyRange`, `TargetType`, `MultiAttack` | Cast reach, area radius, recipients and repeat count. Detail 22 uses the repeat count, capped at 60. |
| `DamageType`, `DamageHP/SP/MP`, `AddDamageHP/SP/MP` | Formula selector and immediate values. Extra damage is a separate component on supported hit paths. |
| `TimeDamageType`, `TimeDamageHP/SP/MP`, `HealHP/SP/MP`, `TimeHealHP/SP/MP` | Periodic damage mode and values, immediate healing amounts and periodic healing amounts. Detail 81 uses periodic healing every three seconds. |
| `KeepTime`, `FixRange` | Duration and persistence mode. Mode 0 uses seconds. Mode 1 uses hours and persists through death. Mode 2 uses seconds and persists through death, subject to effect-specific rules. |
| `AttrType` | Element 0 neutral, 1–4 fire/water/earth/wind, 5–8 advanced fire/water/earth/wind. Used for attack overrides or defense according to the detail. |
| `AbilityType1`–`AbilityType3`, `AbilityValue1`–`AbilityValue3` | Up to three ability selectors and signed amounts. The definition loader converts a zero amount to one for a nonzero selector. Effect-specific interpretation takes precedence. |
| `Weapon1`, `Weapon2`, `Weaponvalue`, `Bag` | Passive weapon categories and magnitude. The legacy backpack mechanic is retired in GX. |
| `Arrow`, `DefenceType`, `DefenceValue`, `LimitHP` | Threat bonus, hit category for blocks, block magnitude or charges per detail, and the HP threshold for a Potential. |
| `ChangeType`, `ChangeLevel` | Transformation selector and companion value, such as a monster ID. Selectors 10–12 are evolutions, 100 is disguise, 101 is degeneration and 102 is monster copy. |

**Execution families.** `TypeEffect` 0 is passive, 1 attack, 2 heal or
dispel, 3 debuff, 4 buff, 5 ground trap or damaging field, and 6 one-time
utility. Other values have no general player cast handler. In
`TargetType`, 0 is the default path, 1 is a field target, 2 the caster,
3 a selected target, 4 and 5 party scopes for supportive effects, 6 enemies
around the caster, 7 an area around the selected target or a selected ally
for supportive skills, and 8 the full raid for supported heals and buffs.
Opcode, effect family and detail also determine whether a target is legal.

`StateType` 0 is unclassified. The catalog labels 1–8 as sleep, stun,
silence, darkness, immobilize, slow, flat damage and Death's Touch.
Values 9–15 are HP/SP/MP periodic damage, Mental Smasher, reduced attack
or defense, Slump Shot and Misfortune. Select the mechanic with
`TypeDetail` even when configuring a matching status class.

`NeedWeapon1`–`NeedWeapon15` map to one-/two-handed sword,
one-/two-handed axe, dual swords, spear, one-/two-handed blunt, reverse
sword, dagger, javelin, staff, bow, crossbow and knuckles, in that order.
The passive weapon selectors also accept 19 for shield.

| Selector | Mode | Behavior in GX |
|---|---:|---|
| `DamageType` | 0 | Fixed configured damage. |
| | 1 | Normal hit with a flat bonus. |
| | 2 | Normal hit with an attack multiplier. |
| | 3 | Configured amount multiplied by the caster's corresponding current pool. |
| | 4 / 5 | Percentage of the target's maximum / current pool. |
| | 6 | Normal hit plus effective REC multiplied by `DamageHP`. |
| | 7 | Normal hit plus effective REC and `DamageHP`. |
| `TimeDamageType` | 0 | Fixed periodic amount. |
| | 3 | Current pool multiplied by the configured amount. |
| | 4 / 5 | Percentage of maximum / current pool. |
| | 12 | First pulse after two seconds at the configured amount. Each later pulse doubles up to 30,000 per pool. Reapplication restarts the sequence. Only full intervals count. |
| | 1 / 2 and other values | No periodic formula in the general GX handler. |

Periodic damage modes 0, 3, 4 and 5 normally tick every three seconds and
can settle a partial interval at expiry. Monster targets use the HP
component of damage over time.

#### Effect details

| Detail | Mechanic and relevant fields |
|---:|---|
| 0 | No specific mechanic. |
| 1 / 8 / 10 | Passive weapon attack, weapon speed or shield defense. Uses `Weapon1/2` and `Weaponvalue` as appropriate. |
| 2 / 5 | Retired backpack and interpretation details. |
| 4 / 6 | Passive ability bonuses and HP-triggered Potentials. Potentials use `LimitHP` and their own duration and reuse. |
| 21–27 | Single hit (21), repeat hits (22), caster sacrifice (23), ignore defense element (24), pool damage (25), generic attack handling (26), drain (27). The formula comes from `DamageType`. |
| 41–43 | Heal, dispel and sacrifice heal. Use heal fields and legal friendly targeting. |
| 61–63 | Periodic damage, ability reduction, and damage on expiry. |
| 64–68 | Stun, immobilize, sleep, disable combat abilities, and remove the effective defense element. |
| 69 / 72 | Taunt and monster target/provoke behavior. `ApplyRange`, `Arrow` and the targeting route matter. |
| 74 | Forced pursuit of the caster. The target stops within 1.5 units and continues if the caster moves out of reach. |
| 75 | Confusion. Forced running with a random heading updated after 1–5 seconds. |
| 76 | Fear. Forced running away from the caster's position at impact. |
| 77 | Distortion. Vulkan warps the affected player's world view with a 27×20 mesh while preserving the HUD. Player targets only. |
| 81 / 82 | Periodic healing / active stat abilities. |
| 83–87 | Reflection, periodic caster aura, magic block, ranged block, and Health Assistant. Reflection uses ability slots per attack category. Aura damage uses `DamageHP`; the Fire Thorn implementation has a fixed six-unit reach. |
| 88 / 89 | Stealth / prevents targeting by mobs. |
| 90 / 91 / 92 / 93 | Transformation, ability exchange, attack protection and nearby stealth detection. |
| 94 / 95 | Apply attack / defense element from `AttrType`. The visible item element and effective character element are separate. |
| 96 | Dance of Death bypasses preparation and linked-skill requirements. Normal reuse still applies. |
| 97 | Mass Ambush conceals nearby allies and the caster. Each character loses it on movement, attacks or skill use. |
| 98 | Etain Shield blocks the damage and status of incoming debuff skills. |
| 101 / 102 | Ground trap / periodic damaging field. |
| 121–125 | Resurrection, Soul Burn, target inspection, one-time success check and return to bind. |
| 126 | Mental Impact selects the caster once for the player. A hit monster immediately turns to the caster and can retarget normally afterward. |
| 1062 | Legacy editor label. There is no general player effect handler for this detail in GX. |

Details 74–76 block manual movement, attacks and spells while allowing
potions, consumables and equipment changes. The archived EP5 Blackhole was
configured to damage mobs without applying forced pursuit to them. A detail
or numeric value absent from the tables has no documented GX behavior.

#### Ability selectors

| Values | Uses |
|---|---|
| 0 | Empty slot. |
| 1–3 | Maximum HP, MP and SP. |
| 4–9 | STR, REC, INT, WIS, DEX and LUC. |
| 10–12 | Sitting recovery for HP, SP and MP. |
| 13–19 | SP cost, MP cost, reach, attack speed, movement speed, critical chance and cooldown reduction. |
| 20–22 / 23–25 | Accuracy / attack power in melee, ranged or magic order. |
| 26–28 / 29–31 | Defense / evasion in melee, ranged or magic order. |
| 32–34 | Prevent melee, ranged or magic actions. |
| 35, 36, 38, 39, 44 | Experience gain, wear protection, death EXP protection, warehouse recall and gold bonus. |
| 37 | Preserved legacy selector. The general stat handler does not apply a modifier. |
| 47 / 48 | Battlefield Rune PvP kill bonus / flat damage absorption. |

The temporary EP5 level 50–60 player rows (340–366 except 357) are retired
from the shipped test catalog. Their gameplay handlers and the GX Studio
controls remain available for authoring skills. For an older asset pack,
`go run ./cmd/skillpatch -ep5-test-skills-only -input Skill.SData -output Skill.clean.SData`
blanks the imported player ranks while keeping group indices stable. Use
distinct input/output files and apply this only to the retired trial data.
The linked skill guide
covers timing, edge cases and examples. [Skill targeting and effects](../skill-targeting-and-effects.md)

### NPC and quest catalog

The NPC block consists of 13 consecutive counted groups. Every row starts
with `u8 type, u16 typeID`. Group 1 then has `u8 merchantType`. Common
fields follow, `i32 model, i32 moveDistance, i32 moveSpeed, i32 faction,
str name, str welcome`. Group 1 adds counted `(u8 type, u8 id)` stock.
Group 2 adds three routes, each `u16 map, f32[3] destination,
str name, u32 cost`. Every row then has two counted arrays of uint16
quest IDs, first start then end. The item links and quest blocks follow. Item links have exactly
65,536 entries in (type, ID) order. Each entry contains counted uint16
arrays of start and end quest IDs. The quest block then begins with its
own int32 count.
[Exact NPC and route reader](../../internal/data/sdata/npc.go) · [Exact item-link and quest reader](../../internal/data/sdata/quest.go)

The quest record's physical field order is as follows. A quest item is
three bytes in type, ID, quantity order.

```text
u16 id, str name, str summary
u16 minLevel, u16 maxLevel
u8 faction, u8 reserved, u8 male, u8 female, u8[6] jobs
u16 HG, i16 VG, u8 CG, u8 OG, u8 IG, u16 previousQuest
u8 requireParty, u8[6] partyJobs
u32 minMinutes, maxMinutes, tickStart, tickKeep, tickReceive
u8 startType, u8 startNPCType, u16 startNPCID, u8 startItemType, u8 startItemID
questItem[3] startItems
u8 endType, u8 endNPCType, u16 endNPCID
questItem[3] farmItems
u8 pvpKills, (u16 id, u8 quantity)[2] mobObjectives
u8 resultType, u8 userSelect
result[3] rewardsAndConditions
str[3] completionMessages, str[4] descriptions

result = u16 needMobID, u8 needMobCount, u8 needItemID, u8 needItemCount,
         u32 needTime, u16 needHG, i16 needVG, u8 needOG,
         u32 experience, u32 money, u8 itemType, u8 itemID, u16 nextQuest
```

## INI

![INI: Map 1 entry from WorldMap.INI](media/samples/ini.png)

*Map 1 entry from WorldMap.INI.*

INI files use `[section]` headers and `key=value` assignments.

- `WorldMap.INI` One section per region with `Country`, `Map`, `Click` and `Image`. Click bounds are in the original 512×512 content space. Migrated from the legacy WorldMap CFG. [Reader](../../internal/data/world/worldmap.go)
- `DungeonMiniMaps.INI` Map-specific X/Z information used to project coordinates onto dungeon minimaps. [Reader](../../internal/data/world/dungeon_minimap.go)
- `MapScreens.INI` Map ID to interface image assignments for loading screens.
- `Tip.INI` UTF-8 `[Tips]` key-value entries selected at random during loading.
- `Filter.INI`, `Vehicle/bones.ini` Chat filter and vehicle bone configuration, each with its own schema.

## CFG

![The original WorldMap.cfg showing a single region record](media/samples/cfg.png)

*Region 0 from the legacy WorldMap.cfg.*

The original WorldMap CFG has a `[WorldMap]` count, then numbered
sections with `Country`, `MapNum`, four `Click_` bounds and the two
`ImgPos_` coordinates in the 512×512 world-map image space. The runtime
uses the converted [INI](#ini). [Runtime data guide](../../docs/data-formats.md)

## TXT

![IDs and names read from sysmsg-uni.txt](media/samples/txt.png)

*UTF-16LE SysMsg rows for map names.*

- `sysmsg-uni.txt` UTF-16 resource strings keyed by numeric message ID. Map names use `11001 + MapID` for IDs 0–199.
- `world/<id>.txt` UTF-16 area captions keyed by the original WLD named-area record position. Leave gaps for records using bitmap captions.

A SysMsg row contains a decimal ID, whitespace and text, optionally surrounded by quotes. GX skips the optional UTF-16LE BOM and decodes the literal `\n` as a line break. [SysMsg reader](../../internal/data/text/sysmsg.go)

## JSON

![Map ID keys and minimap extents in the client JSON file](media/samples/client-json.png)

*Excerpt from the client minimap scale table.*

`interface/MiniMap/map-sizes.json` provides optional minimap scale metadata.
`fonts/fonts.json` maps fallback faces to coverage ranges. Local settings
such as video and sound, UI layout, revolver assignments, quick potions and
local actions use separate JSON files in GX's writable config directory.
They travel independently from the loose asset pack. [Minimap projection](../../internal/app/minimap_projection.go) · [User options](user-options.md) · [Native typography](native-typography.md)

[Example of GX-generated JSON](format-server.md#json).
