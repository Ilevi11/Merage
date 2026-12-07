package platform

import (
	"testing"

	"github.com/go-gl/glfw/v3.4/glfw"
)

func TestBindingsRemapMovementPanelAndExtraBar(t *testing.T) {
	var bindings KeyBindings
	if !bindings.Bind(2, glfw.KeyJ) || !bindings.Bind(10, glfw.KeyKP1) || !bindings.Valid() {
		t.Fatal("configured movement or panel/two-way binding rejected")
	}
	in := Input{
		physical:    true,
		Down:        "WJT",
		Chars:       []rune("jwt1"),
		charKeys:    []PhysicalKey{glfw.KeyJ, glfw.KeyW, glfw.KeyT, glfw.KeyKP1},
		KeyPresses:  []PhysicalKey{glfw.KeyW, glfw.KeyT, glfw.KeyKP1},
		keyReleases: []PhysicalKey{glfw.KeyJ},
		heldKeys:    bindingKeyBit(glfw.KeyW) | bindingKeyBit(glfw.KeyJ) | bindingKeyBit(glfw.KeyT),
		ActionHeld:  1<<10 | 1<<20,
		Actions:     []int{0, 10, 20},
	}
	got := in.WithBindings(bindings)
	if got.Down != "W" || got.Released != "W" || string(got.Chars) != "t" ||
		got.ActionHeld != 1<<10|1<<20 || len(got.Actions) != 3 || got.Actions[0] != 0 || got.Actions[1] != 20 || got.Actions[2] != 10 {
		t.Fatalf("wrong mapped gameplay input: %+v", got)
	}
	if string(in.Chars) != "jwt1" || bindings.Bind(2, glfw.KeyH) {
		t.Fatal("raw text or the debug key was changed")
	}
}

func TestPersonalLightUsesUnboundLPress(t *testing.T) {
	in := Input{physical: true, KeyPresses: []PhysicalKey{glfw.KeyL}, heldKeys: bindingKeyBit(glfw.KeyL)}
	var bindings KeyBindings
	if controls := in.WithBindings(bindings); !controls.HasKey(KeyPersonalLight) {
		t.Fatal("L press did not toggle the light")
	}
	if !bindings.Bind(2, glfw.KeyL) {
		t.Fatal("could not remap movement to L")
	}
	if controls := in.WithBindings(bindings); controls.HasKey(KeyPersonalLight) || controls.Down != "W" {
		t.Fatalf("light interfered with movement remapped to L: %+v", controls)
	}
	in.KeyPresses = nil
	if controls := in.WithBindings(KeyBindings{}); controls.HasKey(KeyPersonalLight) {
		t.Fatal("holding L toggled the light again")
	}
}

func TestCharRepeatsStayParallelToChars(t *testing.T) {
	var bindings KeyBindings
	bindings.Bind(2, glfw.KeyJ)
	in := Input{
		physical:    true,
		Chars:       []rune("j55"),
		CharRepeats: []bool{false, false, true},
		charKeys:    []PhysicalKey{glfw.KeyJ, glfw.Key5, glfw.Key5},
	}
	got := in.WithBindings(bindings)
	if string(got.Chars) != "55" || len(got.CharRepeats) != 2 || got.CharRepeats[0] || !got.CharRepeats[1] {
		t.Fatalf("repeat flags lost their characters: %q %v", string(got.Chars), got.CharRepeats)
	}
}

func TestPostureRequiresBoundPhysicalPress(t *testing.T) {
	text := Input{physical: true, Chars: []rune{'c', 'C'}}
	if got := text.WithBindings(KeyBindings{}); len(got.Chars) != 0 {
		t.Fatalf("text composition triggered the posture shortcut: %q", got.Chars)
	}
	text.KeyPresses = []PhysicalKey{glfw.KeyC}
	if got := text.WithBindings(KeyBindings{}); string(got.Chars) != "c" {
		t.Fatalf("fresh posture press produced %q, want one c", got.Chars)
	}
	var rebound KeyBindings
	if !rebound.Bind(8, glfw.KeyJ) {
		t.Fatal("failed to remap posture")
	}
	if got := text.WithBindings(rebound); len(got.Chars) != 0 {
		t.Fatalf("old posture key produced %q after remap", got.Chars)
	}
	text.KeyPresses = []PhysicalKey{glfw.KeyJ}
	if got := text.WithBindings(rebound); string(got.Chars) != "c" {
		t.Fatalf("remapped posture key produced %q", got.Chars)
	}
}

func TestNumberRowActionRouting(t *testing.T) {
	for _, tc := range []struct {
		key  glfw.Key
		mods glfw.ModifierKey
		want int
	}{
		{glfw.Key1, 0, 0},
		{glfw.Key0, 0, 9},
		{glfw.Key1, glfw.ModShift, 0},
		{glfw.Key1, glfw.ModControl, 20},
		{glfw.Key0, glfw.ModControl, 29},
		{glfw.Key1, glfw.ModAlt, -1},
		{glfw.Key1, glfw.ModControl | glfw.ModAlt, -1},
		{glfw.KeyKP1, 0, -1},
	} {
		if got := numberRowAction(tc.key, tc.mods); got != tc.want {
			t.Errorf("key %d modifiers %d routed to %d, want %d", tc.key, tc.mods, got, tc.want)
		}
	}
}
