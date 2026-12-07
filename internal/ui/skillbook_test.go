package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"testing"
)

func TestSkillBookRowsAndControls(t *testing.T) {
	for _, tc := range []struct{ row, y int }{{0, 78}, {8, 422}} {
		x, y, ok := SkillBookRow(tc.row)
		if !ok || x != 46 || y != tc.y {
			t.Fatal("native row", tc.row, x, y)
		}
		if row, ok := SkillBookHit(x+31, y+31); !ok || row != tc.row {
			t.Fatal("row hit")
		}
		if _, ok := SkillBookHit(x, y+32); ok {
			t.Fatal("row gap selected")
		}
	}
	b, err := NewSkillBook(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	x, y := SkillBookOrigin(1024, 768)
	category, offset := 0, 0
	enabled := [SkillBookRows]bool{true}
	click := func(cx, cy int) SkillBookAction {
		b.Update(&platform.Input{MouseX: x + cx, MouseY: y + cy, Pressed: true, MouseDown: true}, 1024, 768, category, offset, 24, enabled)
		a := b.Update(&platform.Input{MouseX: x + cx, MouseY: y + cy, Clicked: true}, 1024, 768, category, offset, 24, enabled)
		category, offset = a.Category, a.Offset
		return a
	}
	if a := click(279, 85); a.Learn != 0 {
		t.Fatal("learn hit", a)
	}
	enabled[0] = false
	if a := click(279, 85); a.Learn != -1 {
		t.Fatal("disabled learn activated", a)
	}
	if a := click(4, 199); a.Category != 2 || a.Offset != 0 {
		t.Fatal("combat category", a)
	}
	a := b.Update(&platform.Input{MouseX: x + 100, MouseY: y + 200, Wheel: -120}, 1024, 768, category, 0, 24, enabled)
	if a.Offset != 1 {
		t.Fatal("scroll should advance one row", a)
	}
	if a := click(304, 9); !a.Close {
		t.Fatal("close did not activate")
	}
}

// Only the skill icon picks a skill up; the name and the rest of the row move
// the window like its background (0x502604..0x502626).
func TestSkillBookRowTextMovesTheWindow(t *testing.T) {
	b, err := NewSkillBook(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	x, y := SkillBookOrigin(1024, 768)
	rx, ry, _ := SkillBookRow(2)
	if row, ok := SkillBookIconHit(rx+32, ry+32); !ok || row != 2 {
		t.Fatal("the icon corner did not pick the skill", row, ok)
	}
	if b.FreeAt(x+rx+10, y+ry+10, 1024, 768) {
		t.Fatal("a press on the icon would move the window")
	}
	if _, ok := SkillBookIconHit(rx+60, ry+10); ok {
		t.Fatal("the skill name picked the skill up")
	}
	if !b.FreeAt(x+rx+60, y+ry+10, 1024, 768) {
		t.Fatal("a press on the skill name does not move the window")
	}
}

func TestSkillBookSelectionRequiresPressAndReleaseOnSameIcon(t *testing.T) {
	const w, h = 1024, 768
	for _, tc := range []struct {
		name                               string
		pressX, releaseX, releaseRow, want int
	}{
		{"same icon", 31, 32, 0, 0},
		{"release on name", 31, 34, 0, -1},
		{"press on name", 34, 31, 0, -1},
		{"different icon", 31, 31, 1, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := NewSkillBook(marketTextures{})
			if err != nil {
				t.Fatal(err)
			}
			x, y := b.Origin(w, h)
			rx, ry, _ := SkillBookRow(0)
			_, releaseY, _ := SkillBookRow(tc.releaseRow)
			b.Update(&platform.Input{MouseX: x + rx + tc.pressX, MouseY: y + ry + 10, Pressed: true, MouseDown: true}, w, h, 0, 0, 2, [SkillBookRows]bool{})
			got := b.Update(&platform.Input{MouseX: x + rx + tc.releaseX, MouseY: y + releaseY + 10, Clicked: true}, w, h, 0, 0, 2, [SkillBookRows]bool{})
			if got.Select != tc.want {
				t.Fatalf("selected row %d, want %d", got.Select, tc.want)
			}
		})
	}
}
