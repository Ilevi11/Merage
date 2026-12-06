package ui

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// 0x46b786..0x46b7a8: Delete is disabled for a character waiting for
// deletion, and Game Start too.
func TestDeletedCharacterDisablesDeleteAndStart(t *testing.T) {
	c := &CharSelect{Create: &Button{}, Delete: &Button{}, Option: &Button{}, Exit: &Button{}, Start: &Button{}, Selected: 0}
	for i := range c.Slots {
		c.Slots[i] = &Button{}
	}
	c.Chars[0] = &proto.CharacterSlot{ID: 1, PendingDelete: true}
	c.Chars[1] = &proto.CharacterSlot{ID: 2}
	c.controls(1024, 768)
	if !c.Delete.Disabled || !c.Start.Disabled {
		t.Fatal("Delete or Game Start stayed enabled for a deleted character")
	}
	c.Selected = 1
	c.controls(1024, 768)
	if c.Delete.Disabled || c.Start.Disabled {
		t.Fatal("Delete or Game Start disabled for a normal character")
	}
}

// After a deletion nothing is selected until a slot is clicked, even though
// the roster is refreshed every frame.
func TestClearedSelectionStaysEmpty(t *testing.T) {
	c := &CharSelect{Selected: 0}
	c.Chars[0] = &proto.CharacterSlot{ID: 1}
	c.ClearSelection()
	c.SetChars(map[uint8]proto.CharacterSlot{0: {ID: 1, PendingDelete: true}, 1: {ID: 2}})
	if c.Selected != -1 {
		t.Fatal("the roster selected a character after a deletion", c.Selected)
	}
	c.cleared = false // a slot click
	c.SetChars(map[uint8]proto.CharacterSlot{0: {ID: 1, PendingDelete: true}, 1: {ID: 2}})
	if c.Selected != 0 {
		t.Fatal("the roster lost its arrival selection", c.Selected)
	}
}
