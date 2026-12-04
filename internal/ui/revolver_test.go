package ui

import "testing"

func TestRevolverEditorDoesNotMoveCompactFrame(t *testing.T) {
	const w, h = 800, 600
	for _, vertical := range []bool{false, true} {
		for _, moved := range []bool{false, true} {
			p := WindowPosition{Vertical: vertical}
			if moved {
				width, height := revolverMainSize(vertical)
				p.Move(w-width, h-height, w, h, width, height)
			}
			compact := NewRevolverLayout(p, w, h, 3, false)
			for count := 3; count <= RevolverSlots; count++ {
				editor := NewRevolverLayout(p, w, h, count, true)
				if editor.Main != compact.Main || editor.Cell(1, false) != compact.Cell(1, false) {
					t.Fatalf("editor count %d moved compact frame from %v to %v", count, compact.Main, editor.Main)
				}
				if vertical && editor.Editor.X+editor.Editor.W != editor.Main.X ||
					!vertical && editor.Editor.Y != editor.Main.Y+editor.Main.H {
					t.Fatalf("editor is not attached to the main frame: %+v", editor)
				}
			}
		}
	}
}
