package app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
)

// graphicsCommand handles "/gfx": GX scene enhancement levels 0-3.
//
//	/gfx                 show the current levels
//	/gfx sharp|color|ao|bloom N set one effect (0 = off, 3 = strongest)
//	/gfx off | /gfx on   all off / all back to 2
func (a *App) graphicsCommand(text string) bool {
	fields := strings.Fields(strings.ToLower(text))
	if len(fields) == 0 || fields[0] != "/gfx" {
		return false
	}
	if a.gameMenu == nil {
		return true
	}
	s := &a.gameMenu.Settings
	say := func(line string) { a.state.AddChat(game.ChatLine{Text: line}) }
	switch {
	case len(fields) == 2 && (fields[1] == "off" || fields[1] == "on"):
		level := 0
		if fields[1] == "on" {
			level = 2
		}
		s.Sharpen, s.ColorGrade, s.AO, s.Bloom, s.SunShadow = level, level, level, level, level
		s.Fog, s.Rays, s.Clouds = level, level, level
	case len(fields) == 3:
		n, err := strconv.Atoi(fields[2])
		if err != nil || n < 0 || n > 3 {
			say("الرقم من 0 إلى 3")
			return true
		}
		switch fields[1] {
		case "sharp", "sharpen":
			s.Sharpen = n
		case "color", "colour", "grade":
			s.ColorGrade = n
		case "ao", "ssao":
			s.AO = n
		case "shadow", "shadows", "sun":
			s.SunShadow = n
		case "bloom", "glow":
			s.Bloom = n
		default:
			say("الاستخدام: /gfx sharp|color|ao|bloom|shadow 0-3 ، /gfx on ، /gfx off")
			return true
		}
	case len(fields) != 1:
		say("الاستخدام: /gfx sharp|color|ao|bloom|shadow 0-3 ، /gfx on ، /gfx off")
		return true
	}
	if len(fields) > 1 {
		a.saveClientSettings()
	}
	say(fmt.Sprintf("الحدة: %d   الألوان: %d   الظلال العميقة: %d   التوهج: %d   ظلال الشمس: %d   (0 = مطفي، 3 = أقوى)", s.Sharpen, s.ColorGrade, s.AO, s.Bloom, s.SunShadow))
	return true
}
