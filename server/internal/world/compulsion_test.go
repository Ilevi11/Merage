package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestCompulsionPvPHitAndExpiry(t *testing.T) {
	s, wire := potentialSession(t)
	ch := *s.char
	ch.ID, ch.PosX = 894174, ch.PosX+8
	caster := RegisterPlayer(ch, nil, false, FactionDark, s.out, s.logger)
	caster.SetAlive(true)
	t.Cleanup(caster.Unregister)

	s.autoAttack = true
	def := &db.SkillDef{SkillID: 348, SkillLevel: 1, TypeEffect: typeEffectDebuff,
		TypeDetail: proto.SkillDetailCompulsion, KeepSeconds: 5}
	s.applyUserSkillHit(pendingUserHit{AttackerID: ch.ID, Skill: def}, CharacterStats{})
	r := proto.NewReader(waitWorldPacket(t, wire, proto.GXCompulsion))
	if id, mob := r.U32(), r.U8(); id != ch.ID || mob != 0 {
		t.Fatalf("source packet = %d, %d", id, mob)
	}
	if !s.cannotAct() || s.actionBlocked() || s.autoAttack || s.speeds().move == 255 {
		t.Fatal("expected attack and spell lock without disabling locomotion or item use")
	}
	x, z := s.char.PosX, s.char.PosZ
	if !s.compulsionMoveAllowed(x+1, z) || s.compulsionMoveAllowed(x-1, z) || s.compulsionMoveAllowed(x, z+1) {
		t.Fatal("only movement toward the caster should be accepted")
	}
	if len(s.buffSnapshot()) != 0 {
		t.Fatal("forced movement should not be saved without its source")
	}
	s.processBuffsAt(time.Now().Add(6 * time.Second))
	r = proto.NewReader(waitWorldPacket(t, wire, proto.GXCompulsion))
	if r.U32() != 0 || s.cannotAct() || !s.compulsionMoveAllowed(x-1, z) {
		t.Fatal("compulsion did not clear on expiry")
	}
}

func TestEnergyBlackholeDamagesMobsWithoutCompellingThem(t *testing.T) {
	s, _ := lapisSession(t)
	defs := loadEP5CatalogFixture(t)
	id, _ := lapisMob(t, s, defs)
	m, _ := MobByID(s.char.MapID, id)
	s.char.PosX, s.char.PosY, s.char.PosZ = m.PosX, m.PosY, m.PosZ
	def := defs.Skill(341, 1)
	if def == nil || def.TypeDetail != proto.SkillDetailCompulsion {
		t.Fatal("missing Energy Blackhole definition")
	}
	k := db.CharacterSkill{SkillID: def.SkillID, Level: def.SkillLevel}
	for i := 0; i < 10; i++ {
		s.skillStrike(id, def, k, false)
		hit, _ := MobByID(s.char.MapID, id)
		if hit.CurrentHP < m.CurrentHP {
			if len(hit.Effects) != 0 {
				t.Fatalf("Energy Blackhole left a debuff on the mob: %+v", hit.Effects)
			}
			return
		}
	}
	t.Fatal("Energy Blackhole dealt no mob damage")
}
