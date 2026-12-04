package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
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
