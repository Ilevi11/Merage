package app

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"

	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX settings: the options of the original window, regrouped as a page of
// the GX menu. Every change applies at once and is saved to CONFIG.INI.

var gxSettingsTabs = []string{"Graphics", "Effects", "Sound", "Interface", "Gameplay", "Keys"}

const (
	rowHeader = iota
	rowToggle
	rowLevel
	rowSlider
	rowButton
	rowDisplay
)

type gxSettingRow struct {
	kind    int
	label   string
	sub     string
	levels  []string
	toggle  *bool
	level   *int
	slider  *float64
	act     func()
	minimum int // rowLevel: value of the first label
}

func (a *App) gxSettingsRows(tab int) []gxSettingRow {
	s := &a.gameMenu.Settings
	onOff := func(label, sub string, v *bool) gxSettingRow {
		return gxSettingRow{kind: rowToggle, label: label, sub: sub, toggle: v}
	}
	lv := func(label, sub string, v *int, labels ...string) gxSettingRow {
		return gxSettingRow{kind: rowLevel, label: label, sub: sub, level: v, levels: labels}
	}
	head := func(label string) gxSettingRow { return gxSettingRow{kind: rowHeader, label: label} }
	q4 := []string{"Off", "Low", "Medium", "High"}
	switch tab {
	case 0:
		return []gxSettingRow{
			head("DISPLAY"),
			{kind: rowDisplay, label: "Resolution", sub: "Applies immediately"},
			lv("Window mode", "", (*int)(&s.ScreenMode), "Windowed", "Borderless", "Fullscreen"),
			onOff("Vertical sync", "Matches the monitor refresh rate", &s.VSync),
			onOff("Frame limit", fmt.Sprintf("Caps the game at %d FPS", ui.FPSCapLimit), &s.FPSCap),
			head("QUALITY"),
			{kind: rowButton, label: "Quality preset", sub: "Sets every enhancement below at once"},
			lv("Render detail", "Resolution scale of the 3D scene", &s.Details, "Low", "Medium", "High"),
			lv("View distance", "", &s.VisualDistance, "Near", "Medium", "Far"),
			lv("Brightness", "", &s.Brightness, "1", "2", "3", "4", "5"),
			lv("Glow", "", &s.Glow, "Off", "Low", "High"),
			onOff("Anti-aliasing", "MSAA 4x", &s.AntiAliasing),
			head("GX ENHANCEMENTS"),
			lv("Sharpening", "", &s.Sharpen, q4...),
			lv("Colour grading", "", &s.ColorGrade, q4...),
			lv("Ambient occlusion", "Soft contact shadows", &s.AO, q4...),
			lv("Bloom", "", &s.Bloom, q4...),
			lv("Sun shadows", "", &s.SunShadow, q4...),
			lv("Atmospheric haze", "", &s.Fog, q4...),
			lv("Sun rays", "", &s.Rays, q4...),
			lv("Drifting clouds", "", &s.Clouds, q4...),
		}
	case 1:
		return []gxSettingRow{
			head("MY CHARACTER"),
			onOff("Shadow", "", &s.Shadows),
			onOff("Skill effects", "", &s.SkillEffects),
			onOff("Enchant glow", "", &s.EnchantEffects),
			onOff("Hide cloak", "", &s.HideCloak),
			onOff("Hide helmet", "", &s.HideHelmet),
			head("OTHER PLAYERS"),
			onOff("Shadows", "", &s.OtherShadows),
			onOff("Skill effects", "", &s.OtherSkillEffects),
			onOff("Enchant glow", "", &s.OtherEnchantEffects),
			onOff("Hide cloaks", "", &s.HideOtherCloak),
			onOff("Hide helmets", "", &s.HideOtherHelmet),
			head("WORLD"),
			onOff("Water reflections", "", &s.Water),
			onOff("Map effects", "Fire, smoke and other map particles", &s.MapEffects),
			onOff("Monster effects", "", &s.MobEffects),
			onOff("Screen shake", "", &s.ShakeScreen),
		}
	case 2:
		return []gxSettingRow{
			head("VOLUME"),
			{kind: rowSlider, label: "Music", slider: &s.Music},
			{kind: rowSlider, label: "Effects", slider: &s.Effects},
			{kind: rowSlider, label: "Ambient", slider: &s.Ambient},
			head("VOICE"),
			onOff("Character voices", "", &s.CharacterSound),
			onOff("Danger warning", "Alert sound when you are in danger", &s.RiskSensor),
		}
	case 3:
		return []gxSettingRow{
			head("NAMES"),
			onOff("My name", "", &s.OwnName),
			onOff("Player names", "", &s.PlayerNames),
			onOff("Monster names", "", &s.MonsterNames),
			head("THEME"),
			{kind: rowToggle, label: "Blue window colours", sub: "Experimental recolour of the original windows; after a restart", toggle: &s.ThemeUI},
			head("SCREEN"),
			{kind: rowLevel, label: "Interface size", sub: "Also Ctrl + mouse wheel", level: &s.UISize, levels: []string{"100%", "120%", "140%", "160%", "180%", "200%"}, minimum: 100},
			onOff("Speech balloons", "", &s.WordBalloon),
			onOff("Hide damage numbers", "", &s.HideDamage),
			onOff("Warning messages", "", &s.WarningMsg),
			head("CHAT"),
			onOff("Transparent chat", "", &s.ChatTransparent),
			onOff("Filter banned words", "", &s.BannedWords),
		}
	}
	return []gxSettingRow{
		head("REQUESTS"),
		onOff("Refuse duels", "", &s.RejectBattle),
		onOff("Refuse party invites", "", &s.RejectParty),
		onOff("Refuse trades", "", &s.RejectTrade),
		head("MOUSE"),
		onOff("Mouse camera", "", &s.UseMouse),
		onOff("Invert Y axis", "", &s.InvertY),
		onOff("Swap mouse buttons", "", &s.SwapMouse),
		lv("Sensitivity", "", &s.MouseSensitivity, "1", "2", "3", "4", "5", "6", "7"),
	}
}

// gxBindingNames label the 30 rebindable slots (platform.KeyBindings).
var gxBindingNames = [...]string{"Turn left", "Turn right", "Move forward", "Move backward", "Strafe left", "Strafe right",
	"Next target", "Auto run", "Sit / stand", "Jump", "Character", "Inventory",
	"Skills", "Actions", "Quests", "Guild", "Settings", "World map", "Mini map", "Menu",
	"Hotbar 2 slot 1", "Hotbar 2 slot 2", "Hotbar 2 slot 3", "Hotbar 2 slot 4", "Hotbar 2 slot 5",
	"Hotbar 2 slot 6", "Hotbar 2 slot 7", "Hotbar 2 slot 8", "Hotbar 2 slot 9", "Hotbar 2 slot 10"}

// drawGXKeys lists the key bindings; clicking a key waits for the new one.
func (a *App) drawGXKeys(u *kUI, px, pw, top, bottom int) {
	m := &a.gxMenu
	b := &a.gameMenu.Settings.Bindings
	pad := 28
	x, w := px+pad, pw-2*pad
	rowH := 44
	heads := map[int]string{0: "MOVEMENT", 6: "ACTIONS", 10: "WINDOWS", 20: "SECOND HOTBAR"}
	content := len(gxBindingNames)*rowH + len(heads)*36 + 60
	off, end := u.vscroll("gxs-keys", px, top, pw, bottom-top, content)
	y := top - off
	for i, name := range gxBindingNames {
		if h, ok := heads[i]; ok {
			if y+36 > top && y < bottom {
				a.kSpaced(0, h, x, y+14, withAlpha(mSilver, .7))
			}
			y += 36
		}
		if y+rowH > top && y < bottom {
			a.kRound(x, y, w, rowH-6, 10, withAlpha(mPanel, .7))
			a.kText(1, name, x+16, y+(rowH-6-a.kFontH(1))/2, kText)
			key := platform.BindingName(b.At(i))
			waiting := m.bindSlot == i+1
			label := key
			if waiting {
				label = "Press a key…"
			}
			bw := max(70, a.kWidth(1, label)+28)
			bx, by := x+w-14-bw, y+(rowH-6-28)/2
			hot := u.hit(bx, by, bw, 28) && u.in.MouseY >= top && u.in.MouseY < bottom
			bg := mPanel2
			if waiting {
				bg = withAlpha(mCyan, .85)
			} else if hot {
				bg = mix(mPanel2, withAlpha(mCyan, .5), .5)
			}
			a.kRound(bx, by, bw, 28, 8, bg)
			tc := kText
			if waiting {
				tc = [4]float32{.03, .06, .1, 1}
			}
			a.kTextC(1, label, bx, by+(28-a.kFontH(1))/2, bw, tc)
			if hot && u.clicked(fmt.Sprintf("gxs-key%d", i), bx, by, bw, 28) {
				m.bindSlot = i + 1
			}
		}
		y += rowH
	}
	if y+40 > top && y < bottom && u.button("gxs-keys-reset", x, y+10, 200, 32, "Default keys", kSecondary) {
		*b = platform.KeyBindings{}
		a.gxSettingsChanged(false)
	}
	end()
}

// gxBindCapture takes the next key for the slot being rebound.
func (a *App) gxBindCapture(in *platform.Input) bool {
	m := &a.gxMenu
	if m.bindSlot == 0 || a.gameMenu == nil {
		return false
	}
	for _, k := range in.KeyPresses {
		if k != platform.PhysicalEscape && a.gameMenu.Settings.Bindings.Bind(m.bindSlot-1, k) {
			a.gxSettingsChanged(false)
			a.playUI()
		}
		m.bindSlot = 0
		return true
	}
	if in.HasKey(platform.KeyEscape) || in.Pressed {
		m.bindSlot = 0
	}
	return true
}

// gxSettingsChanged applies and saves a change.
func (a *App) gxSettingsChanged(display bool) {
	if display {
		a.applyDisplaySettings()
	}
	a.applyClientSettings()
	a.saveClientSettings()
}

// gxQualityPreset sets the GX enhancements and quality levels together.
func (a *App) gxQualityPreset(level int) {
	s := &a.gameMenu.Settings
	s.Sharpen, s.ColorGrade, s.AO, s.Bloom, s.SunShadow = level, level, level, level, level
	s.Fog, s.Rays, s.Clouds = level, level, level
	q := min(level, 2)
	s.Details, s.Glow, s.VisualDistance = max(q, 1), q, max(q, 1)
	s.AntiAliasing = level >= 2
	a.gxSettingsChanged(false)
}

// drawGXSettings draws the settings page inside the menu panel area.
func (a *App) drawGXSettings(u *kUI, px, pw, top, bottom int) {
	m := &a.gxMenu
	if a.gameMenu == nil {
		return
	}
	if a.gameMenu.Page != ui.MenuMain && !a.menuOpen {
		a.gameMenu.DiscardPage()
	}
	pad := 28
	// Tabs.
	tx := px + pad
	for i, t := range gxSettingsTabs {
		w := a.kWidth(1, t) + 26
		active := m.setTab == i
		hot := u.hit(tx, top, w, 34)
		h := u.hover(fmt.Sprintf("gxs-tab%d", i), hot || active)
		if active {
			a.kRound(tx, top, w, 34, 17, withAlpha(mCyan, .16))
			a.kBorder(tx, top, w, 34, 17, withAlpha(mCyan, .6))
		} else if h > .01 {
			a.kRound(tx, top, w, 34, 17, [4]float32{1, 1, 1, .05 * h})
		}
		c := mix(kMuted, kText, h)
		if active {
			c = kText
		}
		a.kTextC(1, t, tx, top+(34-a.kFontH(1))/2, w, c)
		if u.clicked(fmt.Sprintf("gxs-tab%d", i), tx, top, w, 34) {
			m.setTab = i
			u.st.scroll("gxs").target, u.st.scroll("gxs").pos = 0, 0
		}
		tx += w + 6
	}
	top += 48
	if m.setTab == 5 {
		a.drawGXKeys(u, px, pw, top, bottom)
		return
	}
	rows := a.gxSettingsRows(m.setTab)
	rowH := 52
	content := 0
	for _, r := range rows {
		if r.kind == rowHeader {
			content += 40
		} else {
			content += rowH
		}
	}
	off, end := u.vscroll("gxs", px, top, pw, bottom-top, content+8)
	y := top - off
	cw := pw - 2*pad
	for i, r := range rows {
		id := fmt.Sprintf("gxs-%d-%d", m.setTab, i)
		if r.kind == rowHeader {
			if y+40 > top && y < bottom {
				a.kSpaced(0, r.label, px+pad, y+18, withAlpha(mSilver, .7))
				lw := a.kSpacedWidth(0, r.label)
				a.kRect(px+pad+lw+14, y+18+a.kFontH(0)/2, cw-lw-14, 1, mLine)
			}
			y += 40
			continue
		}
		visible := y+rowH > top && y < bottom
		x := px + pad
		if visible {
			hot := u.hit(x, y, cw, rowH-4) && u.in.MouseY >= top && u.in.MouseY < bottom
			h := u.hover(id, hot)
			a.kRound(x, y, cw, rowH-6, 10, mix(withAlpha(mPanel, .7), mPanel2, h))
			ly := y + (rowH-6-a.kFontH(1))/2
			if r.sub != "" {
				ly = y + 6
				a.kText(0, a.kFit(0, r.sub, cw/2), x+16, y+10+a.kFontH(1), kFaint)
			}
			a.kText(1, a.kFit(1, r.label, cw/2-10), x+16, ly, kText)
			a.gxSettingControl(u, id, r, x, y, cw, rowH-6, top, bottom)
		}
		y += rowH
	}
	end()
}

// gxSettingControl draws and runs the control at the right of a row.
func (a *App) gxSettingControl(u *kUI, id string, r gxSettingRow, x, y, w, h, top, bottom int) {
	m := &a.gxMenu
	inside := u.in.MouseY >= top && u.in.MouseY < bottom
	right := x + w - 14
	cy := y + h/2
	switch r.kind {
	case rowToggle:
		on := *r.toggle
		sw, sh := 48, 26
		sx := right - sw
		t := u.hover(id+"-k", on)
		a.kRound(sx, cy-sh/2, sw, sh, sh/2, mix([4]float32{1, 1, 1, .10}, withAlpha(mCyan, .85), t))
		kx := sx + 3 + int(float32(sw-sh)*t)
		a.kCircle(kx+(sh-6)/2, cy, (sh-6)/2, mix(mSilver, [4]float32{1, 1, 1, 1}, t))
		if inside && u.clicked(id, x, y, w, h) {
			*r.toggle = !on
			a.gxSettingsChanged(false)
			a.playUI()
		}
	case rowLevel:
		n := len(r.levels)
		segW := min(86, max(44, (w/2-10)/n))
		if n > 4 {
			segW = min(segW, 54)
		}
		total := segW * n
		sx := right - total
		cur := *r.level
		if r.minimum > 0 {
			cur = (max(cur, r.minimum) - r.minimum) / 20
		}
		a.kRound(sx, cy-15, total, 30, 15, [4]float32{0, 0, 0, .35})
		for i, l := range r.levels {
			bx := sx + i*segW
			hot := inside && u.hit(bx, cy-15, segW, 30)
			hv := u.hover(fmt.Sprintf("%s-%d", id, i), hot)
			if i == cur {
				a.kRound(bx+2, cy-13, segW-4, 26, 13, withAlpha(mCyan, .85))
				a.kTextC(0, l, bx, cy-a.kFontH(0)/2, segW, [4]float32{.03, .06, .1, 1})
			} else {
				if hv > .01 {
					a.kRound(bx+2, cy-13, segW-4, 26, 13, [4]float32{1, 1, 1, .07 * hv})
				}
				a.kTextC(0, l, bx, cy-a.kFontH(0)/2, segW, mix(kMuted, kText, hv))
			}
			if inside && u.clicked(fmt.Sprintf("%s-%d", id, i), bx, cy-15, segW, 30) && i != cur {
				v := i
				if r.minimum > 0 {
					v = r.minimum + i*20
				}
				*r.level = v
				a.gxSettingsChanged(r.level == (*int)(&a.gameMenu.Settings.ScreenMode))
				a.playUI()
			}
		}
	case rowSlider:
		sw := w/2 - 40
		sx := right - sw - 46
		v := *r.slider
		if inside && u.in.Pressed && u.hit(sx-6, cy-12, sw+12, 24) {
			// A click on the track jumps there even without a drag.
			m.slider = id
			*r.slider = math.Max(0, math.Min(1, float64(u.in.MouseX-sx)/float64(sw)))
			v = *r.slider
			a.applyClientSettings()
		}
		if m.slider == id {
			if u.in.MouseDown {
				*r.slider = math.Max(0, math.Min(1, float64(u.in.MouseX-sx)/float64(sw)))
				v = *r.slider
				a.applyClientSettings()
			} else {
				m.slider = ""
				a.gxSettingsChanged(false)
			}
		}
		a.kRound(sx, cy-3, sw, 6, 3, [4]float32{1, 1, 1, .10})
		fw := int(float64(sw) * v)
		if fw > 0 {
			a.kRound(sx, cy-3, fw, 6, 3, withAlpha(mCyan, .9))
		}
		hot := m.slider == id || inside && u.hit(sx-6, cy-12, sw+12, 24)
		kr := 8
		if hot {
			kr = 10
			a.kGlow(sx+fw, cy, 22, withAlpha(mCyan, .25))
		}
		a.kCircle(sx+fw, cy, kr, [4]float32{1, 1, 1, 1})
		a.kTextR(1, fmt.Sprintf("%d%%", int(math.Round(v*100))), right, cy-a.kFontH(1)/2, mSilver)
	case rowButton:
		if r.act == nil { // the quality preset row
			labels := []string{"Low", "Medium", "High", "Ultra"}
			bw := 70
			sx := right - bw*len(labels) - 6*(len(labels)-1)
			for i, l := range labels {
				bx := sx + i*(bw+6)
				// Draw every button; only clicks need the pointer in the list.
				if u.button(fmt.Sprintf("%s-%d", id, i), bx, cy-15, bw, 30, l, kSecondary) && inside {
					a.gxQualityPreset(i)
					a.playUI()
				}
			}
			return
		}
		if u.button(id, right-150, cy-15, 150, 30, "Open", kSecondary) && inside {
			r.act()
		}
	case rowDisplay:
		modes := a.gameMenu.DisplayModes
		s := &a.gameMenu.Settings
		cur := -1
		for i, md := range modes {
			if md == s.DisplayMode {
				cur = i
			}
		}
		label := "Desktop"
		if s.DisplayMode.Width > 0 {
			label = fmt.Sprintf("%d × %d", s.DisplayMode.Width, s.DisplayMode.Height)
		}
		bw := 200
		sx := right - bw
		a.kRound(sx, cy-15, bw, 30, 15, [4]float32{0, 0, 0, .35})
		a.kTextC(1, label, sx, cy-a.kFontH(1)/2, bw, kText)
		step := func(d int, bx int, glyph string) {
			hot := inside && u.hit(bx, cy-15, 30, 30)
			c := kMuted
			if hot {
				c = kText
			}
			a.kTextC(1, glyph, bx, cy-a.kFontH(1)/2, 30, c)
			if inside && u.clicked(fmt.Sprintf("%s-%d", id, d), bx, cy-15, 30, 30) && len(modes) > 0 {
				n := cur + d
				if cur < 0 {
					n = 0
				}
				n = max(0, min(len(modes)-1, n))
				if n != cur {
					s.DisplayMode = modes[n]
					a.gxSettingsChanged(true)
					a.playUI()
				}
			}
		}
		step(-1, sx, "‹")
		step(1, sx+bw-30, "›")
	}
}

// openGXSettings opens the menu on its settings page (O, the bottom bar).
func (a *App) openGXSettings() {
	m := &a.gxMenu
	if !m.open {
		a.toggleGXMenu()
	}
	if m.open {
		m.page = "settings"
	}
}

// gxRestoreSettings returns the options to their defaults; keys, display
// mode, window places and bag locks stay.
func (a *App) gxRestoreSettings() {
	s := &a.gameMenu.Settings
	d := ui.DefaultClientSettings()
	d.Bindings, d.DisplayMode, d.ScreenMode, d.Renderer = s.Bindings, s.DisplayMode, s.ScreenMode, s.Renderer
	d.ChatRows, d.ChatFilters = s.ChatRows, s.ChatFilters
	d.AdminX, d.AdminY, d.AdminW, d.AdminH, d.BagLock = s.AdminX, s.AdminY, s.AdminW, s.AdminH, s.BagLock
	*s = d
	a.gxSettingsChanged(false)
}
