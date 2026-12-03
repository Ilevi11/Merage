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
