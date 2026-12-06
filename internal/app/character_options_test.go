package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// The character window's Options button opens the options window and closes
// it when pressed again.
func TestCharacterOptionsButtonToggles(t *testing.T) {
	a := inputApp()
	a.screen = screenCharacters
	a.toggleCharacterOptions(&platform.Input{})
	if !a.menuOpen {
		t.Fatal("Options did not open the options window")
	}
	a.toggleCharacterOptions(&platform.Input{})
	if a.menuOpen {
		t.Fatal("Options pressed again did not close the options window")
	}
}
