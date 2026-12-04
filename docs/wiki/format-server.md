# Server data formats

[Format catalog](data-formats.md) · [Client world formats](format-world.md) · [Server storage](server-storage.md)

[SVMAP](#svmap) · [JSON](#json) · [INI](#ini) · [SData](#sdata) · [Lua](#lua) · [SQLite](#sqlite) · [Runtime environment](#runtime-environment)

## SVMAP

GX World loads `data/maps/<numeric-map-id>.svmap` at startup and reads it
again when constructing an instance. The file defines the walkability mask,
monster placement, NPC routes, portal destinations and rebirth volumes.
The client uses the WLD and associated assets for the same world ID.

![Top-down visualization of mask, monster areas, NPCs, portals and rebirth boxes parsed from map 1](media/svmap-map-1.png)

*Projection of the real [map 1 file](../../server/data/maps/1.svmap).
Areas and points are projected onto X/Z. NPC route segments connect stored
waypoints. Markers indicate server positions and areas, independent of the
client minimap art.*

All scalar values are little-endian. `vec3` is three float32 values in X/Y/Z
order. A box is two vectors. Top-level record counts are signed int32.

| Block, in read order | Layout | How GX uses it |
|---|---|---|
| Map size and mask | int32 side, then `side²/8` packed bytes | Index `floor(z) * side + floor(x)`, least-significant bit first in each byte. Zero means walkable. Used by mask navigation and spawn placement. |
| Cell size | int32 | Native cell-size metadata retained by the loader. |
| Ladder records | Count then 12 bytes per record | The SVMAP reader advances past these records. GX ladder placements come from the native ladder catalog embedded in `internal/mapgeometry`. |
| Monster areas | Count then, per area, lower/upper vec3, record count and pairs of uint32 mob ID and quantity | Places mobs from definitions inside area bounds, prefers walkable mask cells and tracks respawn groups. |
| NPCs | Count then int32 type, int32 definition ID, point count and points of vec3 plus float32 yaw | Builds authoritative NPC placement and patrol. GX converts yaw in radians to its game angle. |
| Portals | Count then vec3 origin, int32 faction or portal ID, uint16 min and max level, uint32 target map, vec3 destination | Validates and routes transitions. The row order determines the portal index. Optional portal bounds supply server contact volumes. |
| Rebirth areas | Group count. Each group has int32 box count, faction and unused word, then that many boxes | Supplies faction-specific bind/rebirth areas. |
| Named areas | Count then 32 bytes per record | The SVMAP reader advances past the records. Client labels use the WLD. |

[SVMAP loader](../../server/internal/world/svmap.go) · [Walk-mask rule](../../server/internal/world/entities.go) · [Portal bounds](../../server/internal/world/portal_bounds.go)

## JSON

`PortalBounds.json` keys the outer object by map ID and each inner
object by portal index. Each value has a uint16 `target`, float32
triples `min` and `max`, and optional float32 `arrival_y`.

[Portal bounds](../../server/internal/world/portal_bounds.go)

## INI

![The default zone section of the distributed Map.ini file](media/samples/server-ini.png)

*Default zone settings from the distributed server Map.ini.*

Sectioned gameplay catalogs. `Map.ini` controls map rules and starts. `SafeZones.INI` supplies protected areas. `WorldDrops.ini`, `ItemBoxes.ini` and `ItemEnchant.ini` supply economy rules. `GuildHouse.ini`, `Obelisk.ini` and `KillStatus.ini` supply their feature rules. `Notices.ini` and `MobAIMessages.ini` supply text and related settings. [Teleport runes](teleport-runes.md) reference faction destinations in `TeleportRunes.ini`.

[World catalog loader](../../server/internal/world/gameini.go) · [Distributed gameplay catalogs](../../server/data/game)

## SData

![GX Studio NPC dialog editor showing the NPC and quest data layer](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-npc-dialogue.png)

*Studio displays the shared NPC and quest record family. The server's deployed copy governs quest rules.*

Authoritative NPC and quest definition catalog loaded by GX World. Keep its IDs aligned with the client presentation catalog and map NPC records. [NPC/quest binary layout](format-tables.md#npc-and-quest-catalog)

## Lua

![GX Server AI catalog excerpt](media/samples/lua.png)

*Excerpt of the authoritative AI catalog.*

GX mob AI definitions, behavior modules and catalog. The server supplies the host API and execution limits. [Lua AI](../../server/ai/README.md)

## SQLite

![Column names and types from the product table](media/samples/sqlite.png)

*Schema from the distributed seed.*

Authoritative SQLite database for accounts, characters, items, quests, guilds and world state. Templates and other managed definitions also use SQLite tables. The portable seed manifest validates the distributed database. [SQLite storage](server-storage.md)

## Runtime environment

```dotenv
# Local overrides use one KEY=VALUE assignment per line.
KEY=VALUE
```

Optional local KEY=VALUE configuration read by server executables. Scope and accepted keys are documented in the operations guide. [Server operations](server-operations.md)
