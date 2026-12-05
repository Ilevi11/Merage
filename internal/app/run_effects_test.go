package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"testing"
)

func TestRunTrailRequiresConfirmedHasteAndOnFootRunning(t *testing.T) {
	for _, tier := range []uint8{0, 1, 2, 3, 4, 5, 255} {
		sp := &proto.CharacterSpeed{Move: tier}
		if got := runTrailEnabled(sp, true, false, false, false, false); got != (tier == 3 || tier == 4) {
			t.Fatalf("tier %d: %v", tier, got)
		}
		for flag := 0; flag < 5; flag++ {
			args := [5]bool{true, false, false, false, false}
			args[flag] = !args[flag]
			if runTrailEnabled(sp, args[0], args[1], args[2], args[3], args[4]) {
				t.Fatalf("tier %d flag %d bypassed guard", tier, flag)
			}
		}
	}
	if runTrailEnabled(nil, true, false, false, false, false) {
		t.Fatal("unconfirmed speed produced trail")
	}
}

func TestRunTrailStopsWhileJumping(t *testing.T) {
	for motion, want := range map[uint8]bool{
		0: false, 1: true, 2: false, 3: true, 4: true,
		4 | proto.MotionFlag80: false, // jump
		1 | proto.MotionFlag80: false,
	} {
		if got := runTrailMotion(motion); got != want {
			t.Fatalf("motion %#x: trail %v, want %v", motion, got, want)
		}
	}
}
