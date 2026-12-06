package ui

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// Game.exe's login logic (0x4bd680) reads Tab, Backspace, Enter and F2 but
// not Escape, so Escape on the login screen does not leave the game.
func TestLoginEscapeDoesNotQuit(t *testing.T) {
	l, err := NewLogin(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	if act := l.Update(&platform.Input{Keys: []platform.Key{platform.KeyEscape}}, 1024, 768, 1.0/60); act == LoginQuit {
		t.Fatal("Escape quit the game from the login screen")
	}
}
