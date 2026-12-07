package gxprog

import "testing"

func TestSnapshotRoundTrip(t *testing.T) {
	s := Snapshot{Season: 1, XP: 12345, Premium: true, Streak: 7, Title: 3, Achieved: 1<<17 | 5,
		Daily: PickDailies(42, 100), DailyHave: [3]uint32{1, 2, 3}, DailyDone: [3]bool{true, false, true}, DailyDay: 100,
		Week: 14, WeeklyHave: [3]uint32{9, 8, 7}, WeeklyDone: [3]bool{false, true, false}, Rerolled: true, Quests: 77}
	d, ok := DecodeSnapshot(s.Encode())
	if !ok || d != s {
		t.Fatalf("round trip = %v %+v", ok, d)
	}
}

func TestDailiesAreDistinct(t *testing.T) {
	for c := uint32(1); c < 200; c++ {
		p := PickDailies(c, int(c)*3)
		if p[0] == p[1] || p[1] == p[2] || p[0] == p[2] {
			t.Fatalf("character %d: %v", c, p)
		}
	}
}

func TestMilestonesAndTiers(t *testing.T) {
	if MilestoneIndex(49) != 0 || MilestoneIndex(50) != 1 || MilestoneIndex(5000) != len(Milestones) {
		t.Fatal("milestone index")
	}
	if NextMilestone(120) != 200 || NextMilestone(5000) != 0 {
		t.Fatal("next milestone")
	}
	if TierOf(999) != 0 || TierOf(1000) != 1 || TierOf(1<<30) != Tiers {
		t.Fatal("tier")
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

func TestReroll(t *testing.T) {
	for c := uint32(1); c < 100; c++ {
		cur := PickDailies(c, 5)
		k := RerollKind(cur, 1, c, 5)
		if k == cur[0] || k == cur[1] || k == cur[2] {
			t.Fatalf("reroll kept a current mission: %v -> %v", cur, k)
		}
	}
}
