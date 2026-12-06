package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
	"testing"
	"time"
)

func TestMissAcquiresIdleReactiveMobWithoutDamage(t *testing.T) {
	_, h := luaWorldFixture(t, 0)
	recordMobAIMiss(h.mapID, h.mob.ID, 99)
	if h.mob.AggroTarget != 99 || h.mob.CurrentHP != 1000 || !h.mob.lua.attacked {
		t.Fatal("miss did not enter combat without damage")
	}
	eventOK(t, h, "idle")
	eventOK(t, h, "combat", 100, 0)
	if len(h.tick.Attacks) != 1 {
		t.Fatal("reactive mob did not retaliate after miss")
	}
}

func TestBasicMissWakesMobWithoutAddingAggro(t *testing.T) {
	s, defs := lapisSession(t)
	id, md := lapisMob(t, s, defs)
	s.char.PosX, s.char.PosZ = 1, 1
	md.Dex = 65535
	if _, ok := ApplyMobEffect(s.char.MapID, id, s.char.ID, defs.NPCSkill(241)); !ok {
		t.Fatal("failed to put the mob to sleep")
	}
	combat := mobCombatFor(md)
	stats := s.stats()
	if chance := playerHitChance(&stats, &combat, attackMelee); chance != 0 {
		t.Fatalf("expected a guaranteed miss, got chance %d", chance)
	}
	now := time.Now()
	s.lastActionAt, s.clipFloorAt, s.clipFloor = now, now, 5*time.Second
	if !s.autoAttackSwing(id) {
		t.Fatal("the attack on the sleeping mob was rejected")
	}
	deadline := s.nextBasicAttackAt
	if s.lastActionAt.Before(now) || deadline.Sub(s.lastActionAt) != 2*time.Second {
		t.Fatalf("accepted normal-speed miss did not reserve 2s: %v", deadline.Sub(s.lastActionAt))
	}
	if !s.autoAttackSwing(id) || !s.nextBasicAttackAt.Equal(deadline) {
		t.Fatal("repeated basic attack changed the committed deadline")
	}
	mob, _ := MobByID(s.char.MapID, id)
	if mob.CurrentHP != md.MaxHP || mob.AggroTarget != 0 || len(mob.aggro) != 0 || mob.mods().Sleep != 0 {
		t.Fatalf("basic miss left HP=%d target=%d aggro=%v sleep=%d", mob.CurrentHP, mob.AggroTarget, mob.aggro, mob.mods().Sleep)
	}
}

func TestMagicSpotForcedMissReturnsPacketAndAcquiresMob(t *testing.T) {
	_, h := luaWorldFixture(t, 0)
	s, packets := gmWireSession(t, db.Character{ID: 99, Level: 40, MapID: h.mapID, PosX: 102, PosZ: 100, CurrentHP: 500}, false)
	s.player = RegisterPlayer(*s.char, nil, false, 0, s.out, s.logger)
	t.Cleanup(s.player.Unregister)
	def := &db.SkillDef{SkillID: 137, SkillLevel: 3, TypeEffect: 1, TypeDetail: 21, TargetType: 3, SuccessType: 1, SuccessValue: 0, Kind: 2}
	db.MustDefs().Skills = map[db.SkillKey]*db.SkillDef{{SkillID: 137, Level: 3}: def}
	if !s.skillHit(h.mob.ID, def, db.CharacterSkill{SkillID: 137, Level: 3}, true) {
		t.Fatal("miss removed live mob")
	}
	select {
	case p := <-packets:
		r, err := proto.DecodeSkillResult(p)
		if err != nil || proto.Op(p) != proto.SkillUse || r.Result != 3 || r.Target != h.mob.ID || r.ID != 137 {
			t.Fatalf("missing Magic Spot miss packet: %+v %v", r, err)
		}
	case <-time.After(time.Second):
		t.Fatal("miss produced no packet")
	}
	if h.mob.AggroTarget != 99 || h.mob.CurrentHP != 1000 {
		t.Fatal("miss lost aggro or inflicted damage")
	}
}
func TestRejectedSkillCooldownReturnsNativeNotice(t *testing.T) {
	s, _, _ := spellCastRangeFixture(t)
	// The fixture creates a valid learned skill; only its cooldown refuses use.
	s.skillCooldowns[64001] = time.Now().Add(time.Minute)
	// Use a dedicated wire to inspect the rejection without registering viewers.
	wire, packets := gmWireSession(t, *s.char, false)
	wire.skills = s.skills
	wire.skillCooldowns = s.skillCooldowns
	wire.handleUseSkill(packet.SkillUse, proto.UseSkillPacket(1, 64001, false))
	select {
	case p := <-packets:
		v, err := proto.DecodeSkillFailure(p)
		if err != nil || proto.Op(p) != proto.GXSkillFailure || v.Message != 215 {
			t.Fatalf("missing cooldown notice: %+v %v", v, err)
		}
	case <-time.After(time.Second):
		t.Fatal("silent cooldown rejection")
	}
}

func TestReturningMobAcceptsBasicAndSkillAttacksAsMisses(t *testing.T) {
	fixture, defs := lapisSession(t)
	id, md := lapisMob(t, fixture, defs)
	fixture.char.PosX, fixture.char.PosZ = 1, 1
	s, packets := gmWireSession(t, *fixture.char, false)
	s.items = fixture.items
	s.player = RegisterPlayer(*s.char, nil, false, s.faction, s.out, s.logger)
	t.Cleanup(s.player.Unregister)

	sh := shard(s.char.MapID)
	sh.mu.Lock()
	for i := range sh.entities.Mobs {
		if m := &sh.entities.Mobs[i]; m.ID == id {
			m.beginReturnHome()
		}
	}
	sh.mu.Unlock()

	if !s.autoAttackSwing(id) || s.nextBasicAttackAt.IsZero() {
		t.Fatal("returning mob cancelled the basic attack")
	}
	basic, err := proto.DecodeAttackResult(waitWorldPacket(t, packets, 0x0503))
	if err != nil || basic.Target != id || basic.Result != attackResultMiss || basic.HP != 0 {
		t.Fatalf("basic attack result = %+v, %v", basic, err)
	}

	def := &db.SkillDef{TypeEffect: typeEffectAttack, TypeDetail: detailAttack, SuccessType: 1, SuccessValue: 100}
	if !s.skillHit(id, def, db.CharacterSkill{SkillID: 137, Level: 1}, true) {
		t.Fatal("returning mob rejected the skill strike")
	}
	skill, err := proto.DecodeSkillResult(waitWorldPacket(t, packets, proto.SkillUse))
	if err != nil || skill.Target != id || skill.Result != attackResultMiss {
		t.Fatalf("skill attack result = %+v, %v", skill, err)
	}
	mob, _ := MobByID(s.char.MapID, id)
	if !mob.returningHome || mob.CurrentHP != md.MaxHP || mob.AggroTarget != 0 || len(mob.aggro) != 0 {
		t.Fatal("attack affected a returning mob")
	}
}
