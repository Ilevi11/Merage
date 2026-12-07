# Skill targeting, reuse and target effects

The timing rules below describe current GX behavior. The
[original spell-timing investigation](spell-fluidity-research.md) records
confirmed differences in scheduling, prepared-cast recovery, one-second reuse,
the two Wind Spins and Stinger. Full native timing parity is not established.

## EP5 class skills for testing

The temporary EP5 class-skill rows (340–366 except 357) have been removed
from the player catalog. GX still implements the mechanics described below.
Use the [Wiki skill format reference](wiki/format-tables.md#editing-skill-behavior-in-gx-studio)
to author skills with these parameters. The historical test definitions are
available to the isolated regression suite.

Detail 74 makes an affected player run toward the caster until the effect
expires or is removed. Movement input, attacks and spells are blocked during
that time. Players can still use potions and consumables and change equipment.
Pursuit stops within 1.5 units and resumes if the caster moves out of reach.
A missing or dead caster pauses pursuit for the remaining duration. Energy
Blackhole (341) can pull hostile players in its caster-centered area and deals
damage to monsters. Mental Storm - Lure (348) targets one hostile player at
every rank. Blackhole's magic release uses the normal firing cue from EP5.

Detail 75 (Mental Storm - Confusion) chooses a random horizontal heading and
changes it after 1–5 seconds. Detail 76 (Soul Menace) sends the victim away
from the caster's position at impact along a fixed heading. Both effects use
the same combat and inventory rules as detail 74. Detail 77 (Mental Storm -
Distortion) animates the original 27 × 20 scene-warp grid before the HUD in
Vulkan. The fade and UV offsets follow the EP5 client routines
`0x54f9a0`, `0x54fa20` and `0x54fba0`. The extracted ranks have
`SuccessType = 0`, so their stored success percentages do not add a separate
success roll. Normal accuracy and evasion still apply.

Dance of Death (96) bypasses preparation and chain requirements for its
duration and uses each skill's normal reuse. Mass Ambush (97) conceals the
caster and allies in range. An affected player reveals themselves on moving
or performing an attack or skill. Etain Shield (98) blocks incoming debuff
skills before damage or status application.

Mental Impact (126) selects the caster once on the affected player's client.
A hit on a monster changes its target immediately, with subsequent target
selection governed by its hate ledger. Ability 48 adds flat absorption.
Detonation adds effective REC times its rank multiplier (damage type 6).
Mental Impact adds effective REC plus the rank's fixed amount (damage type 7).
Both additions follow the regular hit calculated for the skill's attack class.

Single-target heals and buffs use the caster when an enemy is selected. The
combat selection remains on the enemy, so an offensive skill can follow without
reselecting it. Valid friendly players keep their selected recipient; stale,
dead or out-of-range friendly recipients still fail normally. The server resolves
this fallback before preparing a cast, retaining the resolved recipient even if
the selected enemy subsequently disappears. Server team/duel rules remain final.

Player skills with authored reset times of zero or one second have no reuse
cooldown. Reset times above one second retain their full duration, including a
one-second *remaining* portion of a longer cooldown. Entry snapshots, server
reuse validation/persistence, confirmed client timers and action-bar duration
use this same rule. Mob AI reuse is unchanged.

Basic attacks use the absolute server deadline from the
[original attack-speed table](wiki/attack-speed.md). GX skill recovery uses the
live attack index, the weapon-relative animation rate and any clip floor set by
the previous instant skill. `GX_ANIMATION_CADENCE=off` uses the native interval
in place of the weapon-relative interval for skill recovery.

An instant skill starts skill recovery at release. For a prepared spell, skill
recovery starts at the beginning of preparation. A successful release of either
kind also reserves the next basic attack interval. Authored preparation and
per-skill reuse still apply. Both actions trigger the 800 ms movement pause.
An active auto-attack order retains its target while a queued skill takes the
next action slot, during preparation, and through skill recovery. Basic attacks
resume when the target remains valid and the next swing is due.

Wind Spin and Reinforced Wind Spin repeat their native action-102 cycle for
up to two seconds. After the first contact (ALT frame 4 at 30 fps), another
**distinct** spin or an instant hostile area centred on the caster can replace
the spin and execute before ordinary recovery ends. Both endpoints enforce the
same eligibility and contact boundary; each skill keeps its own cooldown,
costs, targeting and obstruction checks. Recasting the same spin, ordinary
attacks, buffs and prepared spells cannot use this exception. The server retains
one early eligible follow-up until contact, replacing rather than accumulating
requests. Movement or another committed action invalidates that pending intent.
This implements the user's observed combo behavior; the exact cancellation
boundary is based on recovered first-contact metadata, not a measured native
server combo interval.

Stinger (ID 56) has its native action-101 windup, 100 units/s dash and
race/gender contact frames. The server captures a validated destination, sweeps
collision, simulates travel and publishes a trajectory/terminal notification
through GX 0x7F11. Self and remote clients present the same frozen travel pose.
Client move packets do not move the actor during the dash; no free movement
credit remains afterwards. Walls reject launch before costs and reuse; a dynamic
obstruction or disabling effect can stop travel. Matching client/server builds
are required. See [the recovered state machines](spell-fluidity-research.md).

The client retains only the latest spell pressed during recovery. It stops basic
auto-repeat, then revalidates and sends that spell when skill recovery
permits it. This avoids automatic basics consuming every
available action slot. Manual movement, death, mounting, expiry or a changed
non-self recipient cancel the queued intent; repeated keys replace it rather than
building a burst. Buff cancellation and ordinary item reuse are unaffected.
Ordered instant predictions keep older acknowledgments from restarting the next
combo animation; area/multi-hit replies likewise preserve newer predictions.
Real cast times, MP/SP costs, action restrictions and each longer skill cooldown
remain server-authoritative. Casting a sequence keeps renewing the movement
pause; it does not permit attacking while moving.

Reach failures use the client's runtime SysMsg table: **458**, "There is an
obstacle.", for blocked spell line of sight; **312**, "Insufficient range", for
range failures. The previous hardcoded combined center-screen message is gone.
`GXSkillFailure` (`0x7F0E`) is a server-only notification carrying skill ID and
native message ID, each uint16 after the opcode. It uses ordinary framing and
avoids assigning invented meanings to native skill-result codes. No resource
cost or cooldown starts on a reach refusal.

Sacrificial attacks such as Eraser (TypeDetail 23) consume the caster's whole
HP after an accepted cast resolves its targets. This applies to single-target
and area casts against monsters and players, even if every hit misses. A
refused cast leaves the caster alive.

## Native debuff pulse

The original `0x4c0267–0x4c02c4` folds a one-second phase at 0.5, then multiplies
by 255 and truncates to the overlay alpha byte. The visible pulse is consequently
0 → 127/255 → 0. It is not an opaque, descending sawtooth. Own negative-effect
icons and selected-target negative effects share this pulse. Native type-effect 3
and NPC wire-level 100 mark negative icons; ordinary healing effects do not flash. Adding or refreshing
an effect does not reset the global phase or its authoritative lifetime.

## Effects below the selected target

The native target HUD `0x50b6a0` draws 16×16 skill icons at 18px pitch, wrapping
after eight icons over its 140px bar. The recovered frame-local anchor is
(40,54), from `0x50c979–0x50c994` and floats `0x70af4c/0x70af50`. GX applies its
existing 8px target-art inset, placing this row at frame origin + (40,62), below
its current HP bar. Tooltips show skill information and remaining time. These
icons cannot cancel another actor's effects.

Native reader `0x5667a0` supports the following server payloads after the opcode:

| Opcode | Fields |
| --- | --- |
| `0x030B` snapshot | kind uint8, target uint32, count uint8; each entry: skill uint16, level uint8, remaining seconds uint32 |
| `0x030C` add/refresh | kind uint8, target uint32, skill uint16, level uint8 |
| `0x030D` remove | kind uint8, target uint32, skill uint16, level uint8 |

Kind 1 is a player; kind 2 is a mob. GX explicitly requests the selected actor
using `GXTargetEffectsQuery` (`0x7F0F`): kind uint8 + target uint32. Kind/ID zero
clears the subscription. This request is a GX extension; no native request opcode
is claimed. The server replies using the recovered native snapshot layout.

Only the selected, visible actor on the same map may be queried. The server
tracks actual player buffs or mob applied effects, rechecks visibility/life, and
sends changed snapshots at most four times per second. Expiry, cure, replacement,
death and disappearance clear the displayed state through server snapshots;
local countdowns never invent application or removal. Switching selection clears
the old row immediately, and late snapshots cannot appear under a different target.

Checks cover enemy-to-self fallback, prepared-cast recipient stability, reuse
restoration/chaining, localized framed obstacle failures, the native alpha
curve, native target-effect codecs, visibility filtering and removal. GL checks
use original icons; the disposable N2 suite queries real player and mob effects
through the encrypted connection.

## Doubling poison

Periodic damage type 12 (detail 61) uses the configured Time Damage values
for its first pulse after two seconds. Each subsequent pulse doubles that
damage, up to 30,000 per affected pool. Only full intervals count, including
a pulse due exactly at expiry. Reapplying the effect starts a new sequence.
Deadly Poison Shot uses this rule on player and monster targets.

### Elemental skins

Flame Skin, Aqua Skin, Earth Skin and Storm Skin (359–362) use detail 95 to
set the caster's effective defense element. Expiry or removal restores the
equipped chest armor's element, or neutral defense if there is no armor.
Etain Shield's tooltip shows its rank's duration and describes incoming
debuff damage and status protection.
