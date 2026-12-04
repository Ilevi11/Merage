package world

import (
	"fmt"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

func TestEP5ForcedHeadingLocksActionsAndFleesFromCastPosition(t *testing.T) {
	s, wire := potentialSession(t)
	ch := *s.char
	ch.ID, ch.PosX = 894175, ch.PosX+3
	caster := RegisterPlayer(ch, nil, false, FactionDark, s.out, s.logger)
	caster.SetAlive(true)
	t.Cleanup(caster.Unregister)
	for _, detail := range []uint16{proto.SkillDetailFear, proto.SkillDetailConfusion} {
		def := db.SkillDef{SkillID: uint16(900 + detail), SkillLevel: 1, TypeEffect: typeEffectDebuff, TypeDetail: detail, KeepSeconds: 7}
		if _, ok := s.addEffect(&def, 0, ch.ID); !ok {
			t.Fatal("unable to apply forced movement")
		}
		p := waitWorldPacket(t, wire, proto.GXCompulsion)
		r := proto.NewReader(p)
		x, z := s.char.PosX, s.char.PosZ
		if len(p) != 16 || r.U32() != ch.ID || r.U8() != 0 || r.U8() != uint8(detail) {
			t.Fatalf("incorrect forced movement packet: %x", p)
		}
		dx, dz := r.F32(), r.F32()
		if !s.cannotAct() || s.actionBlocked() || !s.compulsionMoveAllowed(x+dx, z+dz) || s.compulsionMoveAllowed(x-dx, z-dz) {
			t.Fatalf("invalid lock or heading on detail %d", detail)
		}
		if detail == proto.SkillDetailFear && (dx != -1 || dz != 0) {
			t.Fatalf("fear heading should point away from the caster: %g, %g", dx, dz)
		}
		if detail == proto.SkillDetailConfusion {
			b := s.activeCompulsion()
			now := b.nextHeadingAt
			if delay := time.Until(now); delay <= 0 || delay > 5*time.Second {
				t.Fatalf("unexpected confusion direction interval: %s", delay)
			}
			s.tickCompulsion(now)
			if s.activeCompulsion().nextHeadingAt.Equal(now) {
				t.Fatal("confusion did not schedule its next turn")
			}
			waitWorldPacket(t, wire, proto.GXCompulsion)
		}
	}
	s.processBuffsAt(time.Now().Add(8 * time.Second))
	if s.compelled() {
		t.Fatal("forced movement survived expiry")
	}
}

func TestEP5DanceShieldAbsorptionAndREC(t *testing.T) {
	s, _ := potentialSession(t)
	s.buffs = []ActiveBuff{{Effect: typeEffectBuff, Detail: detailDanceOfDeath}, {Effect: typeEffectBuff, Detail: detailEtainShield}}
	def := &db.SkillDef{PrevSkillID: 555}
	if !s.previousSkillCooling(def) || !s.skillReady(def.PrevSkillID) {
		t.Fatal("Dance of Death should bypass the chain without creating a cooldown")
	}
	def.TypeEffect = typeEffectDebuff
	if !s.blocksDebuff(def) || s.canAddEffect(def) {
		t.Fatal("Etain Shield should block both the hostile hit and direct application")
	}
	def.TypeEffect = typeEffectAttack
	if s.blocksDebuff(def) {
		t.Fatal("Etain Shield blocked an ordinary attack skill")
	}
	e := EquipmentStats{}
	if !applyAbility(&e, typeEffectBuff, 48, 35) || e.Absorption != 35 {
		t.Fatal("ability 48 did not contribute to absorption")
	}
	h := hitDamage{attack: 600, guard: 100, levelPercent: 100}
	for _, tc := range []struct {
		mode        uint8
		value, want int32
	}{{6, 3, 650}, {7, 100, 650}} {
		d := db.SkillDef{DamageType: tc.mode, DamageHP: tc.value}
		got, _ := h.skillHitWithREC(&d, damagePools{}, damagePools{}, damagePools{}, 50)
		if got[0] != tc.want {
			t.Fatalf("damage type %d hit = %d, want %d", tc.mode, got[0], tc.want)
		}
	}
}

func TestEP5MassAmbushAndMentalImpact(t *testing.T) {
	s, wire := potentialSession(t)
	ch := *s.char
	ch.ID, ch.PosX = 894176, ch.PosX+1
	ally := RegisterPlayer(ch, nil, false, s.faction, s.out, s.logger)
	t.Cleanup(ally.Unregister)
	ch.ID, ch.PosX = 894177, ch.PosX+1
	enemy := RegisterPlayer(ch, nil, false, s.faction^1, s.out, s.logger)
	t.Cleanup(enemy.Unregister)
	ambush := db.SkillDef{SkillID: 358, SkillLevel: 1, TypeEffect: typeEffectBuff, TypeDetail: detailMassAmbush, ApplyRange: 15, KeepSeconds: 60}
	recipients, area, ok := s.friendlyTargets(&ambush, 0)
	if !ok || !area || len(recipients) != 2 || recipients[0] != s.player || recipients[1] != ally {
		t.Fatal("Mass Ambush should include the caster and the nearby ungrouped ally")
	}
	if _, ok := s.addEffect(&ambush, 0, s.char.ID); !ok || !s.player.hidden.Load() {
		t.Fatal("Mass Ambush should use normal concealment")
	}
	s.breakMassAmbush()
	if s.player.hidden.Load() {
		t.Fatal("Mass Ambush should reveal the moving player")
	}

	impact := db.SkillDef{SkillID: 343, SkillLevel: 1, TypeEffect: typeEffectDebuff, TypeDetail: proto.SkillDetailMentalImpact}
	s.applyUserSkillHit(pendingUserHit{AttackerID: enemy.CharacterID, Skill: &impact}, CharacterStats{})
	if id := proto.NewReader(waitWorldPacket(t, wire, proto.GXForcedTarget)).U32(); id != enemy.CharacterID || s.cannotAct() || s.hasBuff(343) {
		t.Fatal("Mental Impact should change the target immediately without a lasting control lock")
	}
}

// Use the shipped ranks and the normal incoming skill path on both sides of
// Etain Shield, including the independently applied extra damage of Blackhole.
func TestEP5CatalogPvPDebuffsAllRanks(t *testing.T) {
	victim, wire := potentialSession(t)
	ch := *victim.char
	ch.ID, ch.PosX = 894178, ch.PosX+3
	caster := RegisterPlayer(ch, nil, false, FactionDark, victim.out, victim.logger)
	t.Cleanup(caster.Unregister)
	defs := loadEP5CatalogFixture(t)
	for _, id := range []uint16{341, 343, 348, 349, 350, 352, 354} {
		for rank := uint8(1); rank <= 3; rank++ {
			t.Run(fmt.Sprintf("%d/%d", id, rank), func(t *testing.T) {
				skill := defs.Skill(id, rank)
				shield := defs.Skill(366, rank)
				if skill == nil || shield == nil || skill.TypeEffect != typeEffectDebuff {
					t.Fatal("missing shipped skill definition")
				}
				victim.char.CurrentHP = 15000
				// Match all attack categories while retaining the catalog chance.
				attack := CharacterStats{Attack: [3]int32{700, 700, 700}}
				hit := pendingUserHit{AttackerID: ch.ID, Skill: skill, Stats: attack}
				if _, ok := victim.addEffect(shield, 0, victim.char.ID); !ok {
					t.Fatal("Etain Shield was rejected")
				}
				for range 3 {
					victim.applyUserSkillHit(hit, victim.stats())
				}
				if victim.char.CurrentHP != 15000 || victim.hasBuff(id) || victim.compelled() {
					t.Fatal("Etain Shield allowed an incoming debuff or its damage")
				}
				victim.removeEffects(func(b *ActiveBuff) bool { return b.SkillID == 366 }, "test shield removal")

				landed := false
				for range 45 {
					victim.applyUserSkillHit(hit, CharacterStats{})
					landed = victim.hasBuff(id) || id == 343 && victim.char.CurrentHP < 15000
					if landed {
						break
					}
				}
				if !landed {
					t.Fatal("shipped skill never landed in 45 tries")
				}
				if id == 343 {
					if target := proto.NewReader(waitWorldPacket(t, wire, proto.GXForcedTarget)).U32(); target != ch.ID || victim.hasBuff(id) {
						t.Fatalf("Mental Impact target = %d, buffs = %v", target, victim.buffs)
					}
				} else {
					b := victim.buffs[len(victim.buffs)-1]
					if b.CasterUser != ch.ID || b.Detail != uint8(skill.TypeDetail) {
						t.Fatalf("wrong effect or attribution: %+v", b)
					}
					if proto.ForcedMovementDetail(skill.TypeDetail) && (!victim.cannotAct() || victim.actionBlocked()) {
						t.Fatal("forced movement did not preserve the distinction between spells and items")
					}
					if id == 350 && victim.cannotAct() {
						t.Fatal("Distortion should leave character controls available")
					}
				}
				victim.removeEffects(func(*ActiveBuff) bool { return true }, "test cleanup")
			})
		}
	}
}

func TestEP5CatalogRECAbsorptionAndDanceAllRanks(t *testing.T) {
	s, _ := potentialSession(t)
	defs := loadEP5CatalogFixture(t)
	for rank := uint8(1); rank <= 3; rank++ {
		for _, id := range []uint16{343, 344} {
			def := defs.Skill(id, rank)
			h := hitDamage{attack: 600, guard: 100, levelPercent: 100}
			got, _ := h.skillHitWithREC(def, damagePools{}, damagePools{}, damagePools{}, 50)
			want := int32(500 + 50*int(rank))
			if id == 343 {
				want = 550 + []int32{100, 244, 707}[rank-1]
			}
			if got[0] != want {
				t.Fatalf("skill %d rank %d damage = %d, want %d", id, rank, got[0], want)
			}
		}
		aura, dance := defs.Skill(346, rank), defs.Skill(347, rank)
		base := s.stats().Absorption
		s.addEffect(aura, 0, s.char.ID)
		if got := s.stats().Absorption - base; got != uint32(aura.AbilityValue[0]) || got == 0 {
			t.Fatalf("Absorption Aura rank %d bonus = %d", rank, got)
		}
		s.addEffect(dance, 0, s.char.ID)
		chain := &db.SkillDef{PrevSkillID: 555}
		if !s.previousSkillCooling(chain) || !s.skillReady(555) {
			t.Fatalf("Dance of Death rank %d changed a cooldown or retained the chain", rank)
		}
		s.removeEffects(func(*ActiveBuff) bool { return true }, "test cleanup")
		if s.stats().Absorption != base || s.previousSkillCooling(chain) {
			t.Fatal("absorption or chain bypass survived removal")
		}
	}
}

func TestEP5DanceOfDeathReleasesPreparedChainImmediately(t *testing.T) {
	s := cadenceSession(t, 8)
	_, spell, _ := s.knownSkill(1)
	spell.PrevSkillID, spell.ResetTimeSeconds = 555, 25
	dance := &db.SkillDef{SkillID: 347, SkillLevel: 1, TypeEffect: typeEffectBuff, TypeDetail: detailDanceOfDeath, KeepSeconds: 9}
	if _, ok := s.addEffect(dance, 0, s.char.ID); !ok {
		t.Fatal("Dance of Death was rejected")
	}
	s.handleUseSkill(packet.SkillUseNoTarget, proto.UseSkillPacket(1, s.char.ID, true))
	if s.cast != nil || s.char.CurrentHP <= 1 {
		t.Fatal("Dance of Death did not release the chained spell immediately")
	}
	delay := time.Until(s.skillCooldowns[spell.SkillID])
	if delay < 24*time.Second || delay > 25*time.Second {
		t.Fatalf("cooldown changed while Dance of Death was active: %v", delay)
	}
}

func TestEP5MentalImpactTurnsMobAndFrostBarrierPulses(t *testing.T) {
	s, _ := lapisSession(t)
	defs := loadEP5CatalogFixture(t)
	id, _ := lapisMob(t, s, defs)
	m, _ := MobByID(s.char.MapID, id)
	s.char.PosX, s.char.PosY, s.char.PosZ = m.PosX, m.PosY, m.PosZ
	for rank := uint8(1); rank <= 3; rank++ {
		impact := defs.Skill(343, rank)
		ForceMobTarget(s.char.MapID, id, 895343)
		k := db.CharacterSkill{SkillID: impact.SkillID, Level: rank}
		if !s.skillHit(id, impact, k, true) {
			t.Fatalf("Mental Impact rank %d failed to hit the mob", rank)
		}
		hit, _ := MobByID(s.char.MapID, id)
		if hit.AggroTarget != s.char.ID || len(hit.Effects) != 0 || hit.CurrentHP >= m.CurrentHP {
			t.Fatalf("rank %d should hurt and turn the mob once: old HP %d, new HP %d, aggro %d", rank, m.CurrentHP, hit.CurrentHP, hit.AggroTarget)
		}
		barrier := defs.Skill(364, rank)
		buff, ok := s.addEffect(barrier, 0, s.char.ID)
		if !ok {
			t.Fatalf("Frost Barrier rank %d did not apply", rank)
		}
		s.tickFireThorn(buff.nextTickAt.Add(-time.Millisecond))
		before, _ := MobByID(s.char.MapID, id)
		s.tickFireThorn(buff.nextTickAt)
		after, _ := MobByID(s.char.MapID, id)
		if before.CurrentHP != hit.CurrentHP || before.CurrentHP-after.CurrentHP != uint32(barrier.DamageHP) {
			t.Fatalf("Frost Barrier rank %d should pulse for %d HP on schedule: %d -> %d", rank, barrier.DamageHP, before.CurrentHP, after.CurrentHP)
		}
		s.removeEffects(func(b *ActiveBuff) bool { return b.SkillID == 364 }, "test cleanup")
		m = after
	}
}
