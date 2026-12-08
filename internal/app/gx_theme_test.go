package app

import "testing"

func TestGXRecolorPixel(t *testing.T) {
	// Warm gold turns cool.
	r, g, b := gxRecolorPixel(200, 150, 60)
	if b <= r {
		t.Fatalf("gold stayed warm: %d %d %d", r, g, b)
	}
	// Health red, mana blue, green and greys are untouched.
	for _, c := range [][3]uint8{{220, 20, 20}, {30, 60, 220}, {40, 200, 60}, {128, 128, 128}, {255, 255, 255}} {
		if r, g, b := gxRecolorPixel(c[0], c[1], c[2]); r != c[0] || g != c[1] || b != c[2] {
			t.Fatalf("%v changed to %d %d %d", c, r, g, b)
		}
	}
}

func TestGXThemed(t *testing.T) {
	for name, want := range map[string]bool{
		"inven.png": true, "skill.png": true, "icon/icon_skill.png": false,
		"main_map.png": false, "login.png": false, "main_stats_bar.png": false, "LOGIN.PNG": false,
	} {
		if gxThemed(name) != want {
			t.Fatalf("gxThemed(%q) != %v", name, want)
		}
	}
}
