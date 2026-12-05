package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestQueuedAttackInterruptsLogoutAtDeadline(t *testing.T) {
	ch := db.Character{ID: 930120, MapID: 60051, Level: 1, CurrentHP: 100}
	s, wire := gmWireSession(t, ch, false)
	s.faction = FactionLight
	s.player = RegisterPlayer(ch, nil, false, s.faction, s.out, s.logger, s)
	t.Cleanup(s.player.Unregister)
	s.player.SetSitting(true)
	s.lastRegenAt = time.Now()
	s.buffs = []ActiveBuff{{Effect: typeEffectBuff, Detail: 92, EndsAt: time.Now().Add(time.Minute)}}
	s.requestLogout()
	s.logoutAt = time.Now().Add(-time.Millisecond)
	if !s.player.QueueUserHit(pendingUserHit{AttackerID: 930121, Kind: attackMelee}) {
		t.Fatal("could not queue attack")
	}

	s.tick(false)
	if s.char == nil || !s.logoutAt.IsZero() || s.player.IsSitting() || s.char.CurrentHP != ch.CurrentHP {
		t.Fatalf("blocked attack should cancel logout without damage: char=%+v, deadline=%v", s.char, s.logoutAt)
	}
	motion, err := proto.DecodeCharacterMotion(waitWorldPacket(t, wire, proto.CharacterMotion))
	if err != nil || motion.ID != ch.ID || motion.Motion != proto.MotionStandUp {
		t.Fatalf("logout interruption did not echo stand-up: %+v, %v", motion, err)
	}
}

func TestDisconnectedCharacterStopsActionsAndTakesDamage(t *testing.T) {
	fixture, _ := forgeRuleSession(t)
	s, _ := gmWireSession(t, *fixture.char, false)
	s.player = RegisterPlayer(*s.char, nil, false, FactionLight, s.out, s.logger, s)
	t.Cleanup(s.player.Unregister)
	s.autoAttack = true
	s.cast = &pendingCast{}
	s.pendingSkill = &pendingSkillUse{}
	s.lastRegenAt = time.Now()
	s.requestLogout()
	if !s.beginDisconnectHold() {
		t.Fatal("registered character entered no disconnect hold")
	}
	if !s.logoutAt.IsZero() || s.cast != nil || s.pendingSkill != nil || s.autoAttack {
		t.Fatal("disconnect left player actions pending")
	}
	if !s.player.QueueUserHit(pendingUserHit{AttackerID: 930121, Reflected: true, Damage: [3]uint32{12}}) {
		t.Fatal("could not queue a hit on the disconnected character")
	}
	hp := s.char.CurrentHP
	s.tickDisconnected()
	if s.char.CurrentHP != hp-12 || FindPlayerByID(s.char.ID) != s.player {
		t.Fatalf("disconnected character did not stay targetable: HP %d, want %d", s.char.CurrentHP, hp-12)
	}
}
