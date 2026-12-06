package app

import (
	"math"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestMouseAndKeyboardMovement(t *testing.T) {
	for _, tc := range []struct {
		in            platform.Input
		forward, back bool
		side, turn    int
	}{
		{in: platform.Input{Down: "A"}, turn: 1},
		{in: platform.Input{Down: "D"}, turn: -1},
		{in: platform.Input{Down: "A", RightDown: true}, turn: 1},
		{in: platform.Input{Down: "D", RightDown: true}, turn: -1},
		{in: platform.Input{MouseDown: true, RightDown: true}, forward: true},
		{in: platform.Input{Down: "WQ"}, forward: true, side: -1},
		{in: platform.Input{Down: "SQ"}, side: -1},
		{in: platform.Input{Down: "SE"}, side: 1},
		{in: platform.Input{Down: "WASD", RightDown: true, MouseDown: true, SuppressAutoRun: true}},
	} {
		got := characterControls(&tc.in, false)
		if got.forward != tc.forward || got.back != tc.back || got.side != tc.side || got.turn != tc.turn {
			t.Fatalf("%+v: %+v", tc.in, got)
		}
	}
	heading := render.V3{0, 0, 1}
	for _, keys := range []string{"W", "WQ", "WE", "S", "SQ", "SE", "Q", "E"} {
		d := controlVector(heading, render.V3{1, 0, 0}, characterControls(&platform.Input{Down: keys}, false))
		if math.Abs(float64(d.Len()-1)) > .00001 {
			t.Fatal("diagonal changes speed", keys, d)
		}
	}
	if d := controlVector(heading, render.V3{1, 0, 0}, characterControls(&platform.Input{Down: "WSQE"}, false)); d.Len() != 0 {
		t.Fatal("opposed keys did not cancel", d)
	}
	if playerMovementSpeed(&proto.CharacterSpeed{Move: 255}, true) != 0 {
		t.Fatal("mount bypassed server movement lock")
	}
}

func TestDiagonalMovementKeepsHeadingWhileCameraTurns(t *testing.T) {
	for _, tc := range []struct {
		keys string
		side float32
	}{
		{keys: "WQ", side: -1},
		{keys: "WE", side: 1},
	} {
		t.Run(tc.keys, func(t *testing.T) {
			a := inputApp()
			v := a.wv
			v.facing = render.V3{0, 0, 1}
			v.eye = render.V3{-5, 2, 0}
			v.moving, v.motion, v.sendT = true, 1, 1 // No movement packet is due.
			checkStep := func(in platform.Input, direction render.V3) {
				t.Helper()
				start := v.pos
				a.updateWorld(&in, 1.0/60)
				want := direction.Norm().Scale(runSpeed / 60)
				if moved := v.pos.Sub(start); moved.Sub(want).Len() > .001 {
					t.Fatalf("%+v: moved %v, want %v", in, moved, want)
				}
			}

			startDirection := render.V3{tc.side, 0, 1}
			checkStep(platform.Input{Down: tc.keys}, startDirection)
			checkStep(platform.Input{Down: tc.keys, MiddlePressed: true}, startDirection)
			checkStep(platform.Input{Down: "W"}, render.V3{-1, 0, 0})
			checkStep(platform.Input{Down: tc.keys}, render.V3{-1, 0, tc.side})
		})
	}
}

func TestStrafeKeepsHeadingWhileRightDragTurnsCamera(t *testing.T) {
	for _, tc := range []struct {
		key  string
		side float32
	}{
		{key: "Q", side: -1},
		{key: "E", side: 1},
	} {
		t.Run(tc.key, func(t *testing.T) {
			a := inputApp()
			v := a.wv
			v.facing = render.V3{0, 0, 1}
			v.eye = render.V3{0, 2, -5}
			v.moving, v.motion, v.sendT = true, 1, 1 // No movement packet is due.
			want := render.V3{tc.side, 0, 0}
			for frame := range 30 {
				start := v.pos
				in := platform.Input{Down: tc.key, RightDown: true, MouseLook: true, MouseDX: 40}
				a.updateWorld(&in, 1.0/60)
				moved := v.pos.Sub(start)
				moved[1] = 0
				if moved.Len() < .0001 || moved.Norm().Sub(want).Len() > .001 {
					t.Fatalf("frame %d: strafe moved %v, want along %v", frame, moved, want)
				}
				if v.facing.Sub(render.V3{0, 0, 1}).Len() > .001 {
					t.Fatalf("frame %d: camera drag turned the character to %v", frame, v.facing)
				}
			}
		})
	}
}

func TestGameMenuKeepsMovementAndOwnsOnlyItsPointer(t *testing.T) {
	a := inputApp()
	a.wv.autoRun, a.wv.travel = true, true
	controls := a.worldControls(&platform.Input{Down: "W", Keys: []platform.Key{platform.KeyEscape}}, 1024, 768)
	if !a.menuOpen || controls.SuppressAutoRun || controls.Down != "W" || !a.wv.autoRun || !a.wv.travel {
		t.Fatal("opening options stopped travel", controls)
	}
	x, y := a.gameMenu.Origin(1024, 768)
	controls = a.worldControls(&platform.Input{MouseX: x + 80, MouseY: y + 80, Pressed: true, MouseDown: true, Down: "W"}, 1024, 768)
	if controls.Pressed || controls.MouseDown || controls.Down != "W" || controls.SuppressAutoRun {
		t.Fatal("options did not separate pointer and movement", controls)
	}
	controls = a.worldControls(&platform.Input{MouseX: 750, MouseY: 400, Clicked: true, Down: "W"}, 1024, 768)
	if controls.Clicked || controls.Down != "W" {
		t.Fatal("options release reached world", controls)
	}
	controls = a.worldControls(&platform.Input{MouseX: 750, MouseY: 400, Pressed: true, MouseDown: true, Down: "W"}, 1024, 768)
	if !controls.Pressed || !controls.MouseDown || controls.Down != "W" {
		t.Fatal("options blocked world outside", controls)
	}
	a.wv.mouselook = true
	controls, captured := a.gameMenuControls(&platform.Input{MouseX: x + 80, MouseY: y + 80, RightDown: true, MouseLook: true, MouseDX: 12}, 1024, 768)
	if captured || !controls.RightDown || controls.MouseDX != 12 {
		t.Fatal("options captured a camera drag started outside", controls)
	}
	a.worldControls(&platform.Input{Keys: []platform.Key{platform.KeyEscape}}, 1024, 768)
	if a.menuOpen || a.state == nil || !a.wv.autoRun || !a.wv.travel {
		t.Fatal("closing options changed travel/session")
	}
}

func TestCombatFacingDoesNotRedirectMovementHeading(t *testing.T) {
	v := &worldView{facing: render.V3{0, 0, 1}}
	v.faceCombatTarget(render.V3{1, 0, 0})
	v.faceCombatTarget(render.V3{-1, 0, 0})
	v.restoreMovementHeading()
	if v.facing != (render.V3{0, 0, 1}) || v.combatHeading.Len() != 0 {
		t.Fatal("combat replaced movement heading", v.facing, v.combatHeading)
	}
}

func TestOptionsLetsInventoryKeepRightPress(t *testing.T) {
	a := inputApp()
	a.screen = screenWorld
	a.openGameMenu()
	a.inventory.open = true
	a.inventoryUI.Position.Move(750, 0, 1024, 768, ui.InventoryWidth, ui.InventoryHeight)
	press := platform.Input{MouseX: 780, MouseY: 40, RightPressed: true, RightDown: true}
	if a.menuBlocksPointer(press.MouseX, press.MouseY, 1024, 768) {
		t.Fatal("options blocked hover over the uncovered inventory")
	}
	a.worldControls(&press, 1024, 768)
	if !a.wv.uiRight || !a.wv.uiRightWindow || a.wv.menuRight {
		t.Fatal("inventory did not receive the right press")
	}
	held := platform.Input{MouseX: 800, MouseY: 42, RightDown: true}
	if controls := a.worldControls(&held, 1024, 768); !controls.RightDown {
		t.Fatal("options intercepted the inventory camera drag")
	}

	a.menuConfirm.Visible = true
	if !a.menuBlocksPointer(press.MouseX, press.MouseY, 1024, 768) {
		t.Fatal("modal confirmation left background hover enabled")
	}
}

func TestOpposedStepsWalkRightInPlace(t *testing.T) {
	c := characterControls(&platform.Input{Down: "QE"}, false)
	if c.side != 0 || c.forward || c.back {
		t.Fatal("Q+E did not cancel the lateral step", c)
	}
	if !opposedStepsInPlace(&platform.Input{Down: "QE"}, false, false, false, 0) {
		t.Fatal("Q+E did not keep the right-step pose")
	}
	for _, tc := range []struct {
		in                    platform.Input
		moving, forward, back bool
	}{
		{in: platform.Input{Down: "Q"}},
		{in: platform.Input{Down: "E"}},
		{in: platform.Input{Down: "WQE"}, moving: true, forward: true},
		{in: platform.Input{Down: "SQE"}, moving: true, back: true},
		{in: platform.Input{Down: "QE", SuppressAutoRun: true}},
	} {
		if opposedStepsInPlace(&tc.in, tc.moving, tc.forward, tc.back, 0) {
			t.Fatal("in-place step outside Q+E alone", tc.in.Down)
		}
	}

	a := inputApp()
	v := a.wv
	v.facing = render.V3{0, 0, 1}
	v.moving, v.motion, v.sendT = true, 1, 1
	start := v.pos
	in := platform.Input{Down: "QE"}
	a.updateWorld(&in, 1.0/60)
	if v.pos != start {
		t.Fatal("Q+E moved the character", v.pos.Sub(start))
	}
}

// The drawn character turns toward a new heading over several frames
// (0x43c2e6..0x43c4b6) instead of snapping to it: at the base speed of 5 the
// angular step is 2.5 radians per second.
func TestDrawnFacingEasesTowardHeading(t *testing.T) {
	v := &worldView{}
	north, east := render.V3{0, 0, 1}, render.V3{1, 0, 0}
	if got := v.easeDrawnFacing(north, 2.5/60); got != north {
		t.Fatal("first frame did not start at the heading", got)
	}
	angle := func(d render.V3) float64 { return math.Atan2(float64(d[0]), float64(d[2])) * 180 / math.Pi }
	var got render.V3
	for range 15 { // a quarter second
		got = v.easeDrawnFacing(east, 2.5/60)
	}
	if a := angle(got); a <= 5 || a >= 85 {
		t.Fatal("a quarter turn should be under way after 0.25 s", a)
	}
	for range 45 {
		got = v.easeDrawnFacing(east, 2.5/60)
	}
	if got != east {
		t.Fatal("a quarter turn did not finish within a second", angle(got))
	}
}

func TestMovementTakesOverEvasions(t *testing.T) {
	for _, tc := range []struct {
		down   string
		action int
		want   bool
	}{
		{"WQ", 13, true},
		{"W", 13, true},
		{"E", 13, true},
		{"", 13, false},
		{"S", 13, false},
		{"W", 14, true}, // the side rolls hand over to W
		{"W", 15, true},
		{"WE", 14, true},
		{"E", 14, false}, // but not to a side key
		{"Q", 15, false},
		{"", 15, false},
		{"W", 11, false},
	} {
		c := characterControls(&platform.Input{Down: tc.down}, false)
		if got := evadeHandsBack(tc.action, c); got != tc.want {
			t.Fatal("evasion hand-back", tc.down, tc.action, got)
		}
	}
}

func TestDrawnFacingEasesThroughHalfTurn(t *testing.T) {
	v := &worldView{}
	north, south := render.V3{0, 0, 1}, render.V3{0, 0, -1}
	v.easeDrawnFacing(north, 2.5/60)
	const step = 2.5 / 60
	for frame := 1; frame <= 76; frame++ {
		got := v.easeDrawnFacing(south, step)
		angle := math.Atan2(float64(got[0]), float64(got[2]))
		want := min(float64(frame)*step, math.Pi)
		if math.Abs(angle-want) > 1e-5 {
			t.Fatalf("frame %d: heading %.5f rad, want %.5f", frame, angle, want)
		}
	}
	if v.drawnFacing != south {
		t.Fatalf("half turn ended at %v, want %v", v.drawnFacing, south)
	}
}
