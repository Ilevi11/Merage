package app

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX menu (Escape): a side panel in the spirit of modern MMO main menus. It
// lists every window of the game as a tile, grouped in sections; tiles can be
// dragged to another place or section and the order is kept per computer.

// Menu palette: deep night blue with silver and soft gold accents.
var (
	mBg     = [4]float32{.027, .035, .058, .97}
	mPanel  = [4]float32{.06, .075, .11, 1}
	mPanel2 = [4]float32{.085, .105, .15, 1}
	mLine   = [4]float32{.55, .70, .95, .14}
	mSilver = [4]float32{.80, .86, .95, 1}
	mCyan   = [4]float32{.50, .80, 1, 1}
)

type gxMenuItem struct {
	id, label, key string
	desc           string
	act            func(a *App)
	show           func(a *App) bool // nil: always
	on             func(a *App) bool // window currently open
}

type gxMenuSection struct {
	id, title string
	items     []string // default order
}

var gxMenuSections = []gxMenuSection{
	{"character", "CHARACTER", []string{"status", "inventory", "skills", "actions", "quests"}},
	{"growth", "PROGRESSION", []string{"checkin", "pass", "achievements", "bestiary", "ranks"}},
	{"forge", "FORGE", []string{"lapisia", "lapis", "recreation", "warehouse"}},
	{"fun", "EVENTS & REWARDS", []string{"events", "wheel", "journey", "collections"}},
	{"world", "WORLD & SOCIAL", []string{"map", "guild", "mall"}},
	{"admin", "ADMINISTRATION", []string{"admin", "season", "gmevents", "gmtools"}},
}

func gxMenuItems() map[string]gxMenuItem {
	isGM := func(a *App) bool { return a.state != nil && a.state.Self.IsGM }
	journalTab := func(tab int) func(a *App) {
		return func(a *App) {
			if !a.journal.open {
				a.toggleJournal()
			}
			a.journalState.tab, a.gxTop = tab, &a.journal
		}
	}
	list := []gxMenuItem{
		{id: "status", desc: "Stats, equipment and character details", label: "Character", act: func(a *App) { a.toggleStatus() }, on: func(a *App) bool { return a.status.open }},
		{id: "inventory", desc: "Your bags and equipped gear", label: "Inventory", act: func(a *App) { a.toggleInventory() }, on: func(a *App) bool { return a.inventory.open }},
		{id: "skills", desc: "Learn and assign skills", label: "Skills", act: func(a *App) { a.toggleSkills(false) }, on: func(a *App) bool { return a.skills.open }},
		{id: "actions", desc: "Social and basic actions", label: "Actions", act: func(a *App) { a.toggleSubActions() }, on: func(a *App) bool { return a.subActionsOpen }},
		{id: "quests", desc: "Active and available quests", label: "Quests", act: func(a *App) { a.toggleQuestLog() }, on: func(a *App) bool { return a.questLog.open }},
		{id: "checkin", desc: "Collect a gift every day you play", label: "Check-in", act: func(a *App) {
			a.gxMenu.open, a.gxMenu.page = true, "attend"
		}, on: func(a *App) bool { return a.gxMenu.open && a.gxMenu.page == "attend" }},
		{id: "events", desc: "Golden hour, wanted monster, weekly challenge and bosses", label: "Events", act: gxPage("events"), on: gxOnPage("events")},
		{id: "wheel", desc: "Spin once a day for a random prize", label: "Lucky Wheel", act: gxPage("wheel"), on: gxOnPage("wheel")},
		{id: "journey", desc: "Ten steps of the GX adventure, each with a reward", label: "Journey", act: gxPage("journey"), on: gxOnPage("journey")},
		{id: "collections", desc: "Register items for permanent damage bonuses", label: "Collections", act: gxPage("collections"), on: gxOnPage("collections")},
		{id: "pass", desc: "Season rewards, missions and Pass XP", label: "Battle Pass", key: "Y", act: func(a *App) { a.togglePass() }, on: func(a *App) bool { return a.passWin.open }},
		{id: "achievements", desc: "Goals, points and titles", label: "Achievements", key: "J", act: journalTab(0), on: func(a *App) bool { return a.journal.open && a.journalState.tab == 0 }},
		{id: "bestiary", desc: "Monster mastery and kill milestones", label: "Bestiary", act: journalTab(1), on: func(a *App) bool { return a.journal.open && a.journalState.tab == 1 }},
		{id: "ranks", desc: "Top players this season", label: "Leaderboards", act: journalTab(2), on: func(a *App) bool { return a.journal.open && a.journalState.tab == 2 }},
		{id: "lapisia", desc: "Enchant weapons and armor with Lapisia", label: "Lapisia", act: func(a *App) { a.openGXForge(ui.ForgeEnchant) }, on: func(a *App) bool { return a.gxForgeMode(ui.ForgeEnchant) }},
		{id: "lapis", desc: "Link and extract Lapis", label: "Lapis", act: func(a *App) { a.openGXForge(ui.ForgeLapis) }, on: func(a *App) bool { return a.gxForgeMode(ui.ForgeLapis) }},
		{id: "recreation", desc: "Reroll item stats with Recreation Runes", label: "Recreation", act: func(a *App) { a.openGXForge(ui.ForgeRemake) }, on: func(a *App) bool { return a.gxForgeMode(ui.ForgeRemake) }},
		{id: "warehouse", desc: "Open your warehouse anywhere", label: "Warehouse", act: func(a *App) { a.openRemoteWarehouse() }, show: func(a *App) bool { return a.hasWarehouseCall() }, on: func(a *App) bool { return a.remoteWarehouseOpen() }},
		{id: "map", desc: "The world map", label: "World Map", key: "M", act: func(a *App) {
			if v := a.mapState(); v != nil {
				v.click = mapClick{}
				v.full, v.dragging = !v.full, false
			}
		}, on: func(a *App) bool { v := a.mapState(); return v != nil && v.full }},
		{id: "guild", desc: "Your guild, members and notice", label: "Guild", act: func(a *App) { a.toggleGuild() }, on: func(a *App) bool { return a.guild.open }},
		{id: "mall", desc: "Browse the item mall", label: "Item Mall", act: func(a *App) { a.openMall() }},
		{id: "admin", desc: "Players, items, monsters and weather", label: "Admin Console", key: "F12", show: isGM, act: func(a *App) { a.setAdminOpen(true); a.admin.section = 0 }, on: func(a *App) bool { return a.admin.open && a.admin.section == 0 }},
		{id: "season", desc: "Battle pass tiers, rewards and dates", label: "Season Editor", show: isGM, act: func(a *App) { a.setAdminOpen(true); a.admin.section = 1 }, on: func(a *App) bool { return a.admin.open && a.admin.section == 1 }},
		{id: "gmevents", desc: "Switch events on or off, golden hour, wanted monster", label: "Event Control", show: isGM, act: func(a *App) { a.setAdminOpen(true); a.admin.section = 2 }, on: func(a *App) bool { return a.admin.open && a.admin.section == 2 }},
		{id: "gmtools", desc: "One-click GM tools: monsters, weather, notices, travel", label: "World Tools", show: isGM, act: func(a *App) { a.setAdminOpen(true); a.admin.section = 3 }, on: func(a *App) bool { return a.admin.open && a.admin.section == 3 }},
	}
	m := make(map[string]gxMenuItem, len(list))
	for _, it := range list {
		m[it.id] = it
	}
	return m
}

type gxMenuState struct {
	open           bool
	anim           float32
	ui             kitState
	frame          platform.Input
	fresh          bool
	order          map[string][]string
	loaded         bool
	pressID        string
	pressX, pressY int
	dragging       bool
	dropSection    string
	dropAt         int
	resetArm       float64
	page           string // "" tiles, "settings"
	setTab         int
	slider         string // settings slider being dragged
	bindSlot       int    // key binding waiting for a key (1-based)
	search         string // typed filter of the tiles page
}

func gxMenuPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "shaiya-go", "gx_menu.json")
}

// gxMenuLoad reads the saved order and repairs it against the current items.
func (m *gxMenuState) load() {
	m.loaded = true
	m.order = map[string][]string{}
	if p := gxMenuPath(); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &m.order)
		}
	}
	m.repair()
}

func (m *gxMenuState) repair() {
	items := gxMenuItems()
	seen := map[string]bool{}
	valid := map[string]bool{}
	for _, s := range gxMenuSections {
		valid[s.id] = true
	}
	for sec, ids := range m.order {
		if !valid[sec] {
			delete(m.order, sec)
			continue
		}
		m.order[sec] = slices.DeleteFunc(ids, func(id string) bool {
			_, ok := items[id]
			dup := seen[id]
			seen[id] = true
			return !ok || dup
		})
	}
	for _, s := range gxMenuSections {
		for _, id := range s.items {
			if !seen[id] {
				m.order[s.id] = append(m.order[s.id], id)
				seen[id] = true
			}
		}
	}
}

func (m *gxMenuState) save() {
	p := gxMenuPath()
	if p == "" {
		return
	}
	if b, err := json.MarshalIndent(m.order, "", "  "); err == nil {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, b, 0o644)
	}
}

func (a *App) toggleGXMenu() {
	m := &a.gxMenu
	if a.state == nil || a.state.Phase != game.PhaseInWorld {
		m.open = false
		return
	}
	m.open = !m.open
	if m.open {
		if !m.loaded {
			m.load()
		}
		m.anim, m.pressID, m.dragging, m.page, m.search = 0, "", false, "", ""
		a.playWindowSound()
		a.progressCommand("/gxp events")
		a.progress.evAsked = a.clock
	}
}

// openGXForge opens the blacksmith window on one of its pages without an NPC.
func (a *App) openGXForge(mode int) {
	if a.state == nil || a.state.Self.Dead || a.blacksmithUI == nil {
		return
	}
	if a.shop.npcID != 0 {
		a.closeNPC()
	}
	a.remoteBank = false
	a.resetBlacksmith()
	a.blacksmithUI.Mode = mode
	a.gxForge = true
	if !a.inventory.open {
		a.toggleInventory()
	}
	a.playWindowSound()
}

func (a *App) gxForgeOpen() bool {
	return a.gxForge && a.blacksmithUI != nil && a.shop.npcID == 0 && a.state != nil && !a.state.Self.Dead
}

func (a *App) gxForgeMode(mode int) bool {
	return a.gxForgeOpen() && a.blacksmithUI.Mode == mode
}

// gxMenuInput: while the menu is open it owns the pointer and the keyboard.
func (a *App) gxMenuInput(in *platform.Input, w, h int) *platform.Input {
	a.gxEscEaten = false
	m := &a.gxMenu
	if m.open && (a.state == nil || a.state.Phase != game.PhaseInWorld) {
		m.open = false
	}
	if !m.open {
		return in
	}
	m.frame, m.fresh = *in, true
	out := *in
	if a.gxBindCapture(in) {
		out.Keys, out.Chars, out.Actions, out.KeyPresses = nil, nil, nil, nil
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		return &out
	}
	if in.HasKey(platform.KeyEscape) && !a.chatOpen {
		m.open = false
		a.gxEscEaten = true
	}
	out.Keys = slices.DeleteFunc(slices.Clone(in.Keys), func(k platform.Key) bool { return k != platform.KeyF12 })
	out.Chars, out.Actions = nil, nil
	out.Pressed, out.Clicked, out.MouseDown = false, false, false
	out.RightPressed, out.RightDown, out.MiddlePressed = false, false, false
	out.Wheel = 0
	return &out
}

func gxMenuSectionOf(order map[string][]string, id string) (string, int) {
	for sec, ids := range order {
		if i := slices.Index(ids, id); i >= 0 {
			return sec, i
		}
	}
	return "", -1
}

type gxTileRect struct {
	id         string
	sec        string
	index      int
	x, y, w, h int
}

func (a *App) drawGXMenu(sw, sh int) {
	m := &a.gxMenu
	if !m.open || a.state == nil {
		return
	}
	in := m.frame
	if !m.fresh {
		in = platform.Input{MouseX: m.frame.MouseX, MouseY: m.frame.MouseY, MouseDown: m.frame.MouseDown}
	}
	m.fresh = false
	m.anim = min(1, m.anim+float32(a.frameDT)*5)
	ease := 1 - (1-m.anim)*(1-m.anim)*(1-m.anim)
	u := &kUI{a: a, st: &m.ui, in: &in}
	items := gxMenuItems()

	// Dim the world; the panel slides in from the right.
	a.kRect(0, 0, sw, sh, [4]float32{0, .01, .03, .45 * ease})
	pw := min(640, max(460, sw*36/100))
	px := sw - int(float32(pw)*ease)
	if in.Pressed && in.MouseX < px {
		m.open = false
		return
	}
	a.kRect(px, 0, pw, sh, mBg)
	a.kHGrad(px-80, 0, 80, sh, [4]float32{0, 0, 0, .45 * ease}, false)
	a.kVGrad(px, 0, pw, 260, withAlpha(mCyan, .07), true)
	a.kRect(px, 0, 1, sh, withAlpha(mCyan, .35))
	a.kGlow(px, sh/3, 160, withAlpha(mCyan, .05))
	pad := 28

	// ------------------------------------------------------------ header
	y := 26
	name := a.adminSelfName()
	slot, _ := a.selfSlot()
	av := 76
	ax, ay := px+pad, y
	a.kGlow(ax+av/2, ay+av/2, av, withAlpha(mCyan, .12))
	a.kCircle(ax+av/2, ay+av/2, av/2, mPanel2)
	a.kRingCircle(ax+av/2, ay+av/2, av/2, withAlpha(mCyan, .8))
	a.kRingCircle(ax+av/2, ay+av/2, av/2+5, withAlpha(mCyan, .18))
	if name != "" {
		a.kTextC(3, strings.ToUpper(string([]rune(name)[:1])), ax, ay+av/2-a.kFontH(3)/2, av, mSilver)
	}
	tx := ax + av + 20
	a.kText(3, a.kFit(3, name, pw-av-pad*2-90), tx, ay+2, kText)
	cls := ""
	if int(slot.Class) < len(adminClassNames) {
		cls = adminClassNames[slot.Class]
	}
	line := fmt.Sprintf("Lv %d  •  %s", slot.Level, cls)
	if a.wv != nil && a.msg != nil {
		if mn := ui.MapName(a.msg, a.wv.mapID); mn != "" {
			line += "  •  " + mn
		}
	}
	a.kText(1, a.kFit(1, line, pw-av-pad*2-20), tx, ay+8+a.kFontH(3), mSilver)
	if t := gxprog.TitleName(a.progress.snap.Title); t != "" {
		a.kText(0, "« "+t+" »", tx, ay+14+a.kFontH(3)+a.kFontH(1), kGold)
	}
	if u.close("gxm-close", px+pw-pad-30, y) {
		m.open = false
	}
	y += av + 22
	// Gold and season chips.
	cx := px + pad
	chip := func(label string, c [4]float32) {
		w := a.kWidth(0, label) + 26
		a.kRound(cx, y, w, 28, 14, mPanel)
		a.kBorder(cx, y, w, 28, 14, withAlpha(c, .35))
		a.kTextC(0, label, cx, y+(28-a.kFontH(0))/2, w, c)
		cx += w + 8
	}
	chip(gxprog.Group(int(a.state.Details.Money))+" Gold", kGold)
	if a.progress.haveCfg {
		cfg := a.progress.cfg
		chip(fmt.Sprintf("Pass Tier %d / %d", cfg.TierOf(a.progress.snap.XP), cfg.TierCount()), mCyan)
	}
	chip(fmt.Sprintf("%d / %d Achievements", bitsSet(a.progress.snap.Achieved), len(gxprog.Achievements)), kPurple)
	if a.progress.have {
		chip("Server "+time.Unix(a.serverNow()+int64(a.progress.snap.TZ), 0).UTC().Format("15:04"), mSilver)
	}
	y += 28 + 12
	// "Ready now": one pill per waiting reward, each a shortcut to it.
	if m.page == "" {
		if ready := a.gxReadyPills(); len(ready) > 0 {
			rx := px + pad
			for _, r := range ready {
				w := a.kWidth(0, r.label) + 34
				if rx+w > px+pw-pad {
					break
				}
				hot := u.hit(rx, y, w, 30)
				pulse := float32(.5 + .5*math.Sin(a.clock*3+float64(rx)*.01))
				a.kGlow(rx+w/2, y+15, w/2+6, withAlpha(r.c, .05+.07*pulse))
				bg := withAlpha(r.c, .14)
				if hot {
					bg = withAlpha(r.c, .26)
				}
				a.kRound(rx, y, w, 30, 15, bg)
				a.kBorder(rx, y, w, 30, 15, withAlpha(r.c, .6))
				a.kCircle(rx+14, y+15, 4, r.c)
				a.kText(0, r.label, rx+24, y+(30-a.kFontH(0))/2, kText)
				if u.clicked("gxm-ready-"+r.label, rx, y, w, 30) {
					r.act(a)
					a.playUI()
				}
				rx += w + 8
			}
			y += 30 + 10
		}
	}
	y += 10
	a.kRect(px+pad, y, pw-2*pad, 1, mLine)
	y += 14

	// ------------------------------------------------------------ tiles
	footH := 86
	top, bottom := y, sh-footH
	cols := 4
	if pw >= 600 {
		cols = 5
	}
	gap := 10
	tw := (pw - 2*pad - (cols-1)*gap) / cols
	th := tw * 86 / 100
	hoverDesc := ""
	if m.page == "settings" {
		a.drawGXSettings(u, px, pw, top, bottom)
	} else if m.page == "attend" {
		hoverDesc = a.drawGXAttend(u, px, pw, top, bottom)
	} else if f := gxPages[m.page]; f != nil {
		hoverDesc = f(a, u, px, pw, top, bottom)
	} else {
		// Type to search: letters filter the tiles, Enter opens the first.
		for _, r := range in.Chars {
			if r >= ' ' && len(m.search) < 24 {
				m.search += string(r)
			}
		}
		if in.HasKey(platform.KeyBackspace) && m.search != "" {
			rs := []rune(m.search)
			m.search = string(rs[:len(rs)-1])
		}
		sb := 38
		a.kRound(px+pad, top, pw-2*pad, sb, 12, [4]float32{0, 0, 0, .28})
		a.kBorder(px+pad, top, pw-2*pad, sb, 12, mix(mLine, withAlpha(mCyan, .7), float32(min(len(m.search), 1))))
		a.kRingCircle(px+pad+20, top+sb/2-2, 6, withAlpha(mSilver, .8))
		a.kLine(float32(px+pad+24), float32(top+sb/2+2), float32(px+pad+29), float32(top+sb/2+7), 2, withAlpha(mSilver, .8))
		if m.search == "" {
			a.kText(0, "Type to search windows…", px+pad+38, top+(sb-a.kFontH(0))/2, kFaint)
		} else {
			caret := ""
			if int(a.clock*2)%2 == 0 {
				caret = "|"
			}
			a.kText(1, m.search+caret, px+pad+38, top+(sb-a.kFontH(1))/2, kText)
			a.kTextR(0, "Enter opens  •  Backspace clears", px+pw-pad-14, top+(sb-a.kFontH(0))/2, kFaint)
		}
		top += sb + 12
		query := strings.ToLower(m.search)
		// Visible items per section.
		visible := func(sec string) []string {
			var out []string
			for _, id := range m.order[sec] {
				it := items[id]
				if query != "" && !strings.Contains(strings.ToLower(it.label+" "+it.desc), query) {
					continue
				}
				if it.show == nil || it.show(a) {
					out = append(out, id)
				}
			}
			return out
		}
		content := 0
		for _, s := range gxMenuSections {
			ids := visible(s.id)
			if len(ids) == 0 && !(m.dragging && s.id != "admin") {
				continue
			}
			rows := max(1, (len(ids)+cols-1)/cols)
			content += 34 + rows*(th+gap) + 12
		}
		off, end := u.vscroll("gxm", px, top, pw, bottom-top, content)
		var rects []gxTileRect
		type secRect struct {
			id         string
			x, y, w, h int
		}
		var secs []secRect
		sy := top - off
		for _, s := range gxMenuSections {
			ids := visible(s.id)
			if len(ids) == 0 && !(m.dragging && s.id != "admin") {
				continue
			}
			a.kSpaced(0, s.title, px+pad, sy+8, withAlpha(mSilver, .7))
			lw := a.kSpacedWidth(0, s.title)
			a.kRect(px+pad+lw+14, sy+8+a.kFontH(0)/2, pw-2*pad-lw-14, 1, mLine)
			sy += 34
			rows := max(1, (len(ids)+cols-1)/cols)
			secs = append(secs, secRect{s.id, px + pad, sy, pw - 2*pad, rows * (th + gap)})
			for i, id := range ids {
				x := px + pad + (i%cols)*(tw+gap)
				ty := sy + (i/cols)*(th+gap)
				rects = append(rects, gxTileRect{id, s.id, i, x, ty, tw, th})
			}
			sy += rows*(th+gap) + 12
		}

		if query != "" && in.HasKey(platform.KeyEnter) && len(rects) > 0 {
			if it := items[rects[0].id]; it.act != nil {
				m.open = false
				it.act(a)
				a.playUI()
			}
		}
		if query != "" && len(rects) == 0 {
			a.kTextC(1, "No window matches \""+m.search+"\"", px, top+40, pw, kMuted)
		}
		// Pointer: press, drag, drop or click.
		inList := in.MouseY >= top && in.MouseY < bottom
		if in.Pressed && inList {
			for _, r := range rects {
				if u.hit(r.x, r.y, r.w, r.h) {
					m.pressID, m.pressX, m.pressY = r.id, in.MouseX, in.MouseY
				}
			}
		}
		if m.pressID != "" && in.MouseDown && !m.dragging {
			if dx, dy := in.MouseX-m.pressX, in.MouseY-m.pressY; dx*dx+dy*dy > 64 {
				m.dragging = true
			}
		}
		m.dropSection, m.dropAt = "", -1
		if m.dragging {
			for _, s := range secs {
				if in.MouseX >= s.x-gap && in.MouseX < s.x+s.w+gap && in.MouseY >= s.y-34 && in.MouseY < s.y+s.h+gap {
					m.dropSection = s.id
					col := max(0, min(cols-1, (in.MouseX-s.x+gap/2)/(tw+gap)))
					row := max(0, (in.MouseY-s.y)/(th+gap))
					// Past the tile's middle drops after it.
					if (in.MouseX-s.x)%(tw+gap) > tw/2 {
						col++
					}
					m.dropAt = row*cols + col
				}
			}
			if s, ok := gxMenuSectionMeta(m.dropSection); ok && s.id == "admin" {
				m.dropSection = "" // the GM section keeps its own tiles
			}
		}
		if in.Clicked || !in.MouseDown {
			if m.dragging && m.dropSection != "" {
				a.gxMenuMove(m.pressID, m.dropSection, m.dropAt, visible)
			} else if !m.dragging && m.pressID != "" && in.Clicked {
				for _, r := range rects {
					if r.id == m.pressID && u.hit(r.x, r.y, r.w, r.h) {
						if it := items[r.id]; it.act != nil {
							m.open = false
							it.act(a)
							a.playUI()
						}
					}
				}
			}
			if !in.MouseDown {
				m.pressID, m.dragging = "", false
			}
		}

		n := 0
		for _, r := range rects {
			if r.y+r.h < top || r.y > bottom {
				continue
			}
			it := items[r.id]
			hot := !m.dragging && u.hit(r.x, r.y, r.w, r.h) && inList
			if hot {
				hoverDesc = it.label + "  —  " + it.desc
			}
			t := u.hover("gxm-"+r.id, hot)
			alpha := float32(1)
			if m.dragging && m.pressID == r.id {
				alpha = .25
			}
			// Tiles rise in one after another as the menu opens.
			appear := max(0, min(1, m.anim*1.8-float32(n)*.035))
			appear = 1 - (1-appear)*(1-appear)
			n++
			a.gxMenuTile(r.x, r.y-int(t*3)+int((1-appear)*14), r.w, r.h, it, t, alpha*appear)
		}
		// Drop marker.
		if m.dragging && m.dropSection != "" {
			for _, s := range secs {
				if s.id != m.dropSection {
					continue
				}
				at := min(m.dropAt, len(visible(s.id)))
				mx := s.x + (at%cols)*(tw+gap) - gap/2 - 1
				my := s.y + (at/cols)*(th+gap)
				if at%cols == 0 && at > 0 && at == len(visible(s.id)) {
					mx = s.x + cols*(tw+gap) - gap/2 - 1
					my = s.y + (at/cols-1)*(th+gap)
				}
				pulse := float32(.6 + .4*math.Sin(a.clock*8))
				a.kGlow(mx+1, my+th/2, 24, withAlpha(mCyan, .25*pulse))
				a.kRound(mx, my+4, 3, th-8, 1, withAlpha(mCyan, pulse))
			}
		}
		end()
		if m.dragging {
			it := items[m.pressID]
			a.gxMenuTile(in.MouseX-tw/2, in.MouseY-th/2, tw, th, it, 1, 1)
		}
	}

	// ------------------------------------------------------------ footer
	fy := sh - footH
	a.kRect(px, fy, pw, footH, [4]float32{0, 0, 0, .25})
	a.kRect(px+pad, fy, pw-2*pad, 1, mLine)
	settingsPage := m.page == "settings"
	subPage := m.page != ""
	hint, hc := "Drag tiles to arrange your menu", kFaint
	if settingsPage {
		hint = "Changes apply and save at once"
	} else if m.page == "attend" {
		hint = "Missed days never reset your calendar"
	} else if subPage {
		hint = ""
	}
	if hoverDesc != "" {
		hint, hc = hoverDesc, mSilver
	}
	if m.dragging {
		hint, hc = "Drop on a section to move the tile", mCyan
	}
	a.kText(0, a.kFit(0, hint, pw-2*pad-140), px+pad, fy+14, hc)
	reset := "Reset layout"
	if settingsPage {
		reset = "Restore defaults"
	}
	if a.clock < m.resetArm {
		reset = "Click again to confirm"
	}
	rw := a.kWidth(0, reset) + 12
	if subPage && !settingsPage {
		reset, rw = "", 0
	}
	if rw > 0 && u.clicked("gxm-reset", px+pw-pad-rw, fy+10, rw, 22) {
		if a.clock < m.resetArm {
			if settingsPage {
				a.gxRestoreSettings()
			} else {
				m.order = map[string][]string{}
				m.repair()
				m.save()
			}
			m.resetArm = 0
		} else {
			m.resetArm = a.clock + 3
		}
	}
	rc := kMuted
	if u.hit(px+pw-pad-rw, fy+10, rw, 22) {
		rc = kText
	}
	a.kTextR(0, reset, px+pw-pad, fy+14, rc)
	bw := (pw - 2*pad - 2*gap) / 3
	by := fy + 38
	first := struct{ id, label, icon string }{"settings", "Settings", "settings"}
	if subPage {
		first = struct{ id, label, icon string }{"settings", "All Windows", "actions"}
	}
	for i, b := range []struct{ id, label, icon string }{
		first,
		{"charselect", "Character Select", "charselect"},
		{"exit", "Exit Game", "exit"},
	} {
		x := px + pad + i*(bw+gap)
		hot := u.hit(x, by, bw, 38)
		t := u.hover("gxm-f-"+b.id, hot)
		a.kRound(x, by, bw, 38, 10, mix(mPanel, mPanel2, t))
		a.kBorder(x, by, bw, 38, 10, mix(mLine, withAlpha(mCyan, .6), t))
		lw := a.kWidth(1, b.label)
		ix := x + (bw-lw-30)/2
		a.gxIcon(b.icon, ix+10, by+19, 20, mix(mSilver, kText, t))
		a.kText(1, b.label, ix+28, by+(38-a.kFontH(1))/2, mix(mSilver, kText, t))
		if u.clicked("gxm-f-"+b.id, x, by, bw, 38) {
			if b.id == "settings" {
				if subPage {
					m.page = ""
				} else {
					m.page = "settings"
				}
				m.resetArm = 0
				a.playUI()
				continue
			}
			m.open = false
			switch b.id {
			case "charselect":
				a.startRelog(ui.MenuCharacters)
			case "exit":
				a.startRelog(ui.MenuExit)
			}
		}
	}
	if !in.MouseDown {
		m.ui.pressed = ""
	}
}

func gxMenuSectionMeta(id string) (gxMenuSection, bool) {
	for _, s := range gxMenuSections {
		if s.id == id {
			return s, true
		}
	}
	return gxMenuSection{}, false
}

// gxMenuMove puts a tile at a visible position of a section and saves.
func (a *App) gxMenuMove(id, sec string, at int, visible func(string) []string) {
	m := &a.gxMenu
	from, _ := gxMenuSectionOf(m.order, id)
	if from == "" || from == "admin" {
		return
	}
	m.order[from] = slices.DeleteFunc(m.order[from], func(s string) bool { return s == id })
	vis := visible(sec)
	ids := m.order[sec]
	pos := len(ids)
	if at >= 0 && at < len(vis) {
		pos = slices.Index(ids, vis[at])
	}
	pos = max(0, min(pos, len(ids)))
	m.order[sec] = slices.Insert(ids, pos, id)
	m.save()
}

func bitsSet(v uint64) int {
	n := 0
	for ; v != 0; v &= v - 1 {
		n++
	}
	return n
}

// gxMenuTile draws one tile: an icon, its label and an open marker.
func (a *App) gxMenuTile(x, y, w, h int, it gxMenuItem, t float32, alpha float32) {
	on := it.on != nil && it.on(a)
	bg := mix(mPanel, mPanel2, t)
	a.kRound(x, y, w, h, 12, withAlpha(bg, alpha))
	a.kVGrad(x, y, w, h/2, withAlpha(mCyan, (.04+.06*t)*alpha), true)
	border := mix(mLine, withAlpha(mCyan, .7), t)
	if on {
		border = withAlpha(kGold, .8)
	}
	a.kBorder(x, y, w, h, 12, withAlpha(border, alpha))
	if t > .02 {
		a.kGlow(x+w/2, y+h/2-8, w/2, withAlpha(mCyan, .08*t*alpha))
	}
	icon := min(34, h*38/100)
	ic := mix(mSilver, [4]float32{1, 1, 1, 1}, t)
	if on {
		ic = kGold
	}
	a.gxIcon(it.id, x+w/2, y+h*40/100, icon, withAlpha(ic, alpha))
	lc := mix(withAlpha(mSilver, .85), kText, t)
	a.kTextC(0, a.kFit(0, it.label, w-10), x, y+h-a.kFontH(0)-12, w, withAlpha(lc, alpha))
	if it.key != "" {
		kw := a.kWidth(0, it.key) + 10
		a.kRound(x+w-kw-6, y+6, kw, 18, 5, withAlpha([4]float32{0, 0, 0, .35}, alpha))
		a.kTextC(0, it.key, x+w-kw-6, y+6+(18-a.kFontH(0))/2, kw, withAlpha(kFaint, alpha))
	}
	if on {
		a.kCircle(x+10, y+10, 3, withAlpha(kGold, alpha))
	}
	if a.gxTileAlert(it.id) {
		pulse := float32(.6 + .4*math.Sin(a.clock*4))
		a.kGlow(x+w-16, y+h/2-24, 14, withAlpha(kRed, .4*pulse*alpha))
		a.kCircle(x+w-16, y+h/2-24, 6, withAlpha(kRed, alpha))
	}
	// Rewards waiting: the same red count as the dock button.
	if it.id == "pass" {
		if n := a.passClaimable(); n > 0 {
			label := fmt.Sprintf("%d", min(n, 99))
			bw := max(20, a.kWidth(0, label)+12)
			a.kRound(x+w-bw-6, y+h/2-34, bw, 20, 10, withAlpha(kRed, alpha))
			a.kTextC(0, label, x+w-bw-6, y+h/2-34+(20-a.kFontH(0))/2, bw, withAlpha(kText, alpha))
		}
	}
}

// ---------------------------------------------------------------- icons

// kLine draws a line of thickness th between two points.
func (a *App) kLine(x0, y0, x1, y1, th float32, c [4]float32) {
	dx, dy := x1-x0, y1-y0
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l < .5 {
		return
	}
	a.sprites.DrawRotated(a.white, (x0+x1)/2, (y0+y1)/2, l+th*.5, th, float32(math.Atan2(float64(dy), float64(dx))), 0, 0, 1, 1, c)
}

// gxIcon draws a line icon of size s centred at cx, cy.
func (a *App) gxIcon(kind string, cx, cy, s int, c [4]float32) {
	f := float32(s) / 32 // icons are designed on a 32 px grid
	X := func(v float32) float32 { return float32(cx) + v*f }
	Y := func(v float32) float32 { return float32(cy) + v*f }
	th := max(1.6, 2*f)
	L := func(x0, y0, x1, y1 float32) { a.kLine(X(x0), Y(y0), X(x1), Y(y1), th, c) }
	arcAt := func(x, y, r float32, a0, a1 float64, n int) { // degrees, clockwise from +x
		for i := 0; i < n; i++ {
			t0 := (a0 + (a1-a0)*float64(i)/float64(n)) * math.Pi / 180
			t1 := (a0 + (a1-a0)*float64(i+1)/float64(n)) * math.Pi / 180
			L(x+r*float32(math.Cos(t0)), y+r*float32(math.Sin(t0)), x+r*float32(math.Cos(t1)), y+r*float32(math.Sin(t1)))
		}
	}
	box := func(x0, y0, w, h, r float32) {
		r = min(r, w/2, h/2)
		x1, y1 := x0+w, y0+h
		L(x0+r, y0, x1-r, y0)
		L(x0+r, y1, x1-r, y1)
		L(x0, y0+r, x0, y1-r)
		L(x1, y0+r, x1, y1-r)
		if r > .5 {
			arcAt(x1-r, y0+r, r, -90, 0, 4)
			arcAt(x1-r, y1-r, r, 0, 90, 4)
			arcAt(x0+r, y1-r, r, 90, 180, 4)
			arcAt(x0+r, y0+r, r, 180, 270, 4)
		}
	}
	ring := func(x, y, r float32) { arcAt(x, y, r, 0, 360, max(16, int(r*2))) }
	dot := func(x, y, r float32) { a.kCircle(int(X(x)), int(Y(y)), max(1, int(r*f)), c) }
	arc := func(r, a0, a1 float64) { arcAt(0, 0, float32(r), a0, a1, 14) }
	gear := func(r float32) {
		ring(0, 0, r*.55)
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			co, si := float32(math.Cos(an)), float32(math.Sin(an))
			a.kLine(X(co*r*.62), Y(si*r*.62), X(co*r), Y(si*r), th*1.8, c)
		}
		ring(0, 0, r*.8)
	}
	switch kind {
	case "status": // person
		ring(0, -6, 6)
		box(-11, 4, 22, 13, 6)
	case "inventory": // bag
		box(-12, -5, 24, 19, 5)
		box(-6, -12, 12, 9, 4)
		L(-12, 2, 12, 2)
	case "skills": // open book
		box(-13, -10, 13, 20, 2)
		box(0, -10, 13, 20, 2)
		L(-9, -4, -4, -4)
		L(4, -4, 9, -4)
	case "actions": // sparkle
		L(0, -13, 0, 13)
		L(-13, 0, 13, 0)
		L(-7, -7, 7, 7)
		L(-7, 7, 7, -7)
		dot(0, 0, 3)
	case "quests": // scroll with lines
		box(-10, -13, 20, 26, 3)
		L(-5, -6, 5, -6)
		L(-5, 0, 5, 0)
		L(-5, 6, 2, 6)
	case "pass": // crown
		L(-12, 9, 12, 9)
		L(-12, 9, -12, -6)
		L(12, 9, 12, -6)
		L(-12, -6, -5, 2)
		L(-5, 2, 0, -10)
		L(0, -10, 5, 2)
		L(5, 2, 12, -6)
		dot(0, -12, 2)
	case "checkin": // calendar with a check
		box(-12, -9, 24, 21, 3)
		L(-12, -3, 12, -3)
		L(-6, -13, -6, -7)
		L(6, -13, 6, -7)
		L(-5, 4, -1, 8)
		L(-1, 8, 6, 0)
	case "events": // star burst
		ring(0, 0, 6)
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			co, si := float32(math.Cos(an)), float32(math.Sin(an))
			L(co*9, si*9, co*13, si*13)
		}
	case "wheel": // wheel with spokes
		ring(0, 0, 12)
		for i := 0; i < 4; i++ {
			an := float64(i) * math.Pi / 4
			co, si := float32(math.Cos(an)), float32(math.Sin(an))
			L(-co*12, -si*12, co*12, si*12)
		}
		dot(0, 0, 3)
	case "journey": // flag on a path
		L(-9, 13, -9, -12)
		L(-9, -12, 9, -8)
		L(9, -8, -9, -3)
		L(-14, 13, 4, 13)
	case "collections": // grid of gems
		box(-12, -12, 10, 10, 2)
		box(2, -12, 10, 10, 2)
		box(-12, 2, 10, 10, 2)
		box(2, 2, 10, 10, 2)
	case "achievements": // trophy
		box(-8, -12, 16, 14, 6)
		L(0, 2, 0, 8)
		L(-7, 11, 7, 11)
		L(-8, -9, -12, -9)
		L(-12, -9, -11, -3)
		L(8, -9, 12, -9)
		L(12, -9, 11, -3)
	case "bestiary": // claw marks
		L(-10, -10, -4, 12)
		L(-2, -12, 4, 10)
		L(6, -10, 12, 12)
	case "ranks": // podium
		box(-13, 0, 8, 12, 1)
		box(-4, -10, 8, 22, 1)
		box(5, -4, 8, 16, 1)
	case "lapisia": // hammer
		L(-10, 12, 4, -2)
		a.kLine(X(-1), Y(-11), X(11), Y(1), th*3.2, c)
	case "lapis": // gem
		L(-12, -4, 0, 12)
		L(12, -4, 0, 12)
		L(-12, -4, -6, -11)
		L(12, -4, 6, -11)
		L(-6, -11, 6, -11)
		L(-12, -4, 12, -4)
	case "recreation": // circular arrows
		arc(11, -80, 150)
		arc(11, 100, 330)
		L(1.9, -10.8, -2.5, -14.5)
		L(1.9, -10.8, -2.5, -7)
		L(-1.9, 10.8, 2.5, 14.5)
		L(-1.9, 10.8, 2.5, 7)
	case "warehouse": // chest
		box(-13, -8, 26, 20, 3)
		L(-13, -1, 13, -1)
		box(-3, -4, 6, 7, 1)
	case "map": // folded map with pin
		L(-13, -9, -4, -12)
		L(-4, -12, 4, -9)
		L(4, -9, 13, -12)
		L(-13, -9, -13, 10)
		L(13, -12, 13, 7)
		L(-13, 10, -4, 7)
		L(-4, 7, 4, 10)
		L(4, 10, 13, 7)
		L(-4, -12, -4, 7)
		L(4, -9, 4, 10)
	case "guild": // shield
		L(-11, -11, 11, -11)
		L(-11, -11, -11, 2)
		L(11, -11, 11, 2)
		L(-11, 2, 0, 13)
		L(11, 2, 0, 13)
		L(0, -6, 0, 6)
		L(-5, -1, 5, -1)
	case "mall": // shopping bag with diamond
		box(-11, -6, 22, 18, 3)
		L(-5, -6, -5, -10)
		L(5, -6, 5, -10)
		L(-5, -10, 5, -10)
		L(0, -1, 4, 3)
		L(4, 3, 0, 7)
		L(0, 7, -4, 3)
		L(-4, 3, 0, -1)
	case "admin": // terminal
		box(-13, -10, 26, 20, 3)
		L(-8, -4, -3, 0)
		L(-3, 0, -8, 4)
		L(0, 5, 7, 5)
	case "gmevents": // lightning bolt
		L(3, -13, -6, 1)
		L(-6, 1, 2, 1)
		L(2, 1, -3, 13)
		L(-3, 13, 7, -2)
		L(7, -2, -1, -2)
		L(-1, -2, 3, -13)
	case "gmtools": // wrench
		ring(6, -6, 6)
		L(2, -2, -10, 10)
		L(4, 0, -8, 12)
	case "season": // calendar
		box(-12, -9, 24, 21, 3)
		L(-12, -3, 12, -3)
		L(-6, -13, -6, -7)
		L(6, -13, 6, -7)
		dot(-5, 4, 2)
		dot(0, 4, 2)
		dot(5, 4, 2)
	case "settings":
		gear(13)
	case "charselect": // two people
		ring(-5, -5, 5)
		box(-13, 3, 16, 10, 5)
		ring(7, -3, 4)
		L(5, 5, 12, 5)
	case "exit": // power
		arc(11, -60, 240)
		L(0, -13, 0, 0)
	default:
		dot(0, 0, 4)
	}
}

type gxReady struct {
	label string
	c     [4]float32
	act   func(a *App)
}

// gxReadyPills lists what is waiting for the player right now.
func (a *App) gxReadyPills() []gxReady {
	p := &a.progress
	if !p.have || a.state == nil {
		return nil
	}
	s := p.snap
	var out []gxReady
	if !s.AttendToday {
		out = append(out, gxReady{"Daily gift ready", kGold, gxPage("attend")})
	}
	if n := a.passClaimable(); n > 0 {
		out = append(out, gxReady{fmt.Sprintf("%d pass rewards", n), mCyan, func(a *App) {
			a.gxMenu.open = false
			if !a.passWin.open {
				a.togglePass()
			}
		}})
	}
	if !s.SpinToday {
		out = append(out, gxReady{"Free spin", kPurple, gxPage("wheel")})
	}
	if p.haveEv && p.ev.GoldenUntil > p.ev.Now+int64(a.clock-p.evClock) {
		out = append(out, gxReady{"Golden hour live", kGold, gxPage("events")})
	}
	if a.gxTileAlert("journey") {
		out = append(out, gxReady{"Journey step done", kGreen, gxPage("journey")})
	}
	return out
}
