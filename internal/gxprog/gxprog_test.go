package gxprog

import (
	"reflect"
	"testing"
)

func TestSnapshotRoundTrip(t *testing.T) {
	s := Snapshot{Season: 2, XP: 12345, Premium: true, Streak: 7, Title: 3, Achieved: 1<<17 | 5,
		Daily: PickDailies(42, 100), DailyHave: [3]uint32{1, 2, 3}, DailyDone: [3]bool{true, false, true}, DailyDay: 100,
		Week: 14, WeeklyHave: [3]uint32{9, 8, 7}, WeeklyDone: [3]bool{false, true, false}, Rerolled: true, Quests: 77}
	SetClaimed(&s.ClaimedFree, 1)
	SetClaimed(&s.ClaimedPrem, 100)
	d, ok := DecodeSnapshot(s.Encode())
	if !ok || !reflect.DeepEqual(d, s) {
		t.Fatalf("round trip = %v %+v", ok, d)
	}
	if !Claimed(d.ClaimedFree, 1) || Claimed(d.ClaimedFree, 2) || !Claimed(d.ClaimedPrem, 100) {
		t.Fatal("claimed bits")
	}
}

func TestSeasonConfig(t *testing.T) {
	c := DefaultSeason()
	if c.TierCount() != 50 || c.TierOf(999) != 0 || c.TierOf(1000) != 1 || c.TierOf(1<<30) != 50 {
		t.Fatal("tiers")
	}
	d, ok := DecodeSeason(c.Encode())
	if !ok || d.Encode() != c.Encode() {
		t.Fatalf("season round trip %v", ok)
	}
	items, ok := ParseItems("100:108:2,44:187")
	if !ok || len(items) != 2 || items[0].Count != 2 || items[1].Count != 1 || FormatItems(items) != "100:108:2,44:187:1" {
		t.Fatalf("items %v %v", ok, items)
	}
	if _, ok := ParseItems("1:2:3:4"); ok {
		t.Fatal("bad items accepted")
	}
}

func TestDailiesAreDistinct(t *testing.T) {
	for c := uint32(1); c < 200; c++ {
		p := PickDailies(c, int(c)*3)
		if p[0] == p[1] || p[1] == p[2] || p[0] == p[2] {
			t.Fatalf("character %d: %v", c, p)
		}
		k := RerollKind(p, 1, c, 5)
		if k == p[0] || k == p[1] || k == p[2] {
			t.Fatalf("reroll kept a current mission: %v -> %v", p, k)
		}
	}
}

func TestMilestones(t *testing.T) {
	if MilestoneIndex(49) != 0 || MilestoneIndex(50) != 1 || MilestoneIndex(5000) != len(Milestones) {
		t.Fatal("milestone index")
	}
	if NextMilestone(120) != 200 || NextMilestone(5000) != 0 {
		t.Fatal("next milestone")
	}
	for i := 1; i < len(Milestones); i++ {
		if MasteryReward(i, 60, false).Money <= MasteryReward(i-1, 60, false).Money {
			t.Fatalf("milestone %d does not grow", i)
		}
	}
	if len(Achievements) > 64 {
		t.Fatal("achievement bits")
	}
}

func TestAttendRewards(t *testing.T) {
	for d := 1; d <= AttendDays; d++ {
		r := AttendReward(d)
		if r.Money == 0 {
			t.Fatalf("day %d has no gold", d)
		}
		if d%7 == 0 && r.Points == 0 {
			t.Fatalf("milestone day %d has no points", d)
		}
	}
	if AttendReward(29).Money != AttendReward(1).Money {
		t.Fatal("the cycle does not wrap")
	}
}
