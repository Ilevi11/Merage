//go:build integration

package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/skilltiming"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
	"os"
	"testing"
	"time"
)

func TestSharedCombatSpeedAgainstIsolatedGX(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_SHARED_SPEED") != "1" {
		t.Skip("requires isolated Ext. Fast opposing-faction fixtures")
	}
	st, wire, send, wait := testworld.Enter(t)
	other, _, _, waitOther := testworld.EnterAs(t, os.Getenv("SHAIYA_TEST_PARTNER"), os.Getenv("SHAIYA_TEST_PARTNER_PASSWORD"))
	wait(func() bool {
		return st.Self.Speed != nil && st.Self.Speed.Attack == 9 && st.Entities[other.SelfID] != nil
	})
	waitOther(func() bool { return other.Entities[st.SelfID] != nil })
	arc, err := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	raw, err := arc.ReadFile("Character/Skill.SData")
	if err != nil {
		t.Fatal(err)
	}
	defs, err := sdata.ParseSkills(raw)
	if err != nil {
		t.Fatal(err)
	}
	a := inputApp()
	a.state, a.world, a.arc, a.skillDefs = st, wire, arc, defs
	started := time.Now()
	var stamps []time.Time
	var kinds []proto.Opcode
	var ids []uint16
	pump := func(d time.Duration) {
		t.Helper()
		end := time.Now().Add(d)
		for time.Now().Before(end) {
			a.clock = time.Since(started).Seconds()
			select {
			case p, ok := <-wire.Packets:
				if !ok {
					t.Fatal("closed shared-combat connection")
				}
				event, err := st.Apply(p)
				if err != nil {
					t.Fatal(err)
				}
				a.confirmedSkills(event.Op)
				a.confirmedAnimation(p)
				accepted := event.Op == proto.CharacterUserAutoAttack && st.LastAttack.Source == st.SelfID
				skill := uint16(0)
				if (event.Op == proto.SkillUse || event.Op == proto.SkillUseNoTarget) && st.LastSkill.Source == st.SelfID && st.LastSkill.Result <= 4 {
					accepted = true
					skill = st.LastSkill.ID
				}
				if accepted {
					stamps = append(stamps, time.Now())
					kinds = append(kinds, event.Op)
					ids = append(ids, skill)
				}
			default:
				time.Sleep(time.Millisecond)
			}
		}
	}
	next := func(count int) {
		t.Helper()
		end := time.Now().Add(4 * time.Second)
		for len(stamps) < count && time.Now().Before(end) {
			pump(5 * time.Millisecond)
		}
		if len(stamps) != count {
			t.Fatal("missing shared-cadence action", len(stamps), count, st.LastSkill)
		}
	}
	send(proto.UserAttackPacket(other.SelfID))
	next(1)
	if kinds[0] != proto.CharacterUserAutoAttack {
		t.Fatal("first action was not basic")
	}
	for range 40 {
		send(proto.UseSkillPacket(43, st.SelfID, true))
	}
	pump(150 * time.Millisecond)
	if len(stamps) != 1 {
		t.Fatal("packet flood bypassed recovery")
	}
	next(2)
	if ids[1] != 31 {
		t.Fatal("latest server-buffered skill did not release", ids)
	}
	// The raw requests above bypassed local recording. The next normal client
	// request can leave immediately, and the server must hold it until due.
	second := proto.UseSkillPacket(42, st.SelfID, true)
	if !a.prepareSkillMovement(second) {
		t.Fatal("client did not prepare the second skill")
	}
	send(second)
	next(3)
	if ids[2] != 30 {
		t.Fatal("queued second skill did not release", ids)
	}
	next(4)
	send(proto.StopAttackPacket())
	if kinds[3] != proto.CharacterUserAutoAttack {
		t.Fatal("basic did not resume after skill", kinds, ids)
	}
	interval, _ := skilltiming.IntervalFor(st.Self.Speed.Attack, 5, true)
	for i := 1; i < len(stamps); i++ {
		gap := stamps[i].Sub(stamps[i-1])
		expected := interval
		if kinds[i] == proto.CharacterUserAutoAttack {
			expected, _ = skilltiming.Interval(st.Self.Speed.Attack)
		}
		if gap < expected-60*time.Millisecond || gap > expected+500*time.Millisecond {
			t.Fatalf("Ext. Fast action %d took %v, want %v", i, gap, expected)
		}
	}
	t.Log("encrypted basic -> buffered spell -> buffered spell -> basic: skill recovery and native basic interval; raw packet flooding produced just one buffered skill")
}
