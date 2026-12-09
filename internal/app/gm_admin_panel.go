package app

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX GM admin dashboard (F12, GM characters only): one movable, resizable
// window with players on one side, the item/monster catalog in the centre and
// the 3D preview with its actions on the other side. Every action is an
// ordinary server GM command, so the server keeps checking the GM right;
// structured answers arrive as "GXA|" GM replies that the chat never shows.

const (
	adminTitleH  = 34
	adminBarH    = 34 // quick toggles under the title
	adminFootH   = 74 // broadcast, teleport and the result line
	adminRowH    = 24
	adminGap     = 12
	adminMinW    = 980
	adminMinH    = 600
	adminGripSz  = 16
	adminPollSec = 4
)

type adminField struct {
	text    string
	numeric bool
	limit   int
}

type adminPlayer struct {
	name                               string
	level, class, mapID, x, z, faction int
	gm                                 bool
}

type adminBan struct{ name, reason, by, at string }

type adminBagItem struct{ bag, slot, typ, id, count, quality int }

type adminPInfo struct {
	name  string
	vals  []int
	items []adminBagItem
}

type adminMob struct {
	id    uint16
	name  string
	level uint16
	hp    uint32
}

// adminScroll eases a list towards its wheel target.
type adminScroll struct {
	target, pos float32
	dragging    bool
}

type adminPanel struct {
	open                  bool
	anim                  float32
	x, y, w, h            int
	placed                bool
	dragging, resizing    bool
	dragDX, dragDY        int
	frame                 platform.Input
	fresh                 bool
	section               int    // 0 dashboard, 1 season editor, 2 events, 3 world tools
	toolArm               string // a destructive tool waiting for its second click
	events                string // last "/gxevent" status JSON
	eventsAt, eventsAsked float64
	season                adminSeasonUI
	pressed               string
	focus                 *adminField
	lastClickList         string
	lastClickRow          int
	lastClickAt           float64
	nextPoll              float64
	showBans              bool
	catalogMobs           bool
	selName               string
	itemCat, mobCat       int
	itemSel, mobSel       int
	banSel                int

	playerFilter, itemSearch, mobSearch, lvMin, lvMax adminField
	itemQty, itemTarget, mobQty, mobX, mobZ           adminField
	reason, amount, myMoney, myPoints, myLevel        adminField
	notice, tpX, tpZ, tpMap                           adminField
	fly                                               bool

	itemsAll, itemsView []*sdata.Item
	mobsAll, mobsView   []adminMob
	viewKey             string

	players []adminPlayer
	bans    []adminBan
	info    adminPInfo
	scrolls map[string]*adminScroll

	yaw            float32
	rotating       bool
	rotateX        int
	previewKey     string
	previewActor   *scene.Character
	previewAp      scene.Appearance
	previewVehicle *scene.Vehicle
	previewMob     *scene.CreatureActor
	previewIcon    *sdata.Item
}

// Admin console theme: black, like a standalone control app, with a gold accent.
var (
	admGlass   = [4]float32{.024, .025, .03, .985}
	admGlass2  = [4]float32{.055, .057, .066, 1}
	admLine    = [4]float32{.17, .18, .21, 1}
	admDim     = [4]float32{.52, .54, .60, 1}
	admGlow    = [4]float32{1, .74, .28, 1}
	admText    = [4]float32{.93, .93, .95, 1}
	admBtn     = [4]float32{.085, .088, .1, 1}
	admBtnHot  = [4]float32{.13, .135, .155, 1}
	admBtnDown = [4]float32{.06, .062, .07, 1}
)

var adminClassNames = []string{"Fighter", "Defender", "Ranger", "Archer", "Mage", "Priest"}

func (p *adminPanel) init() {
	p.w, p.h = 1440, 840
	p.itemQty = adminField{text: "1", numeric: true, limit: 6}
	p.itemSearch = adminField{limit: 30}
	p.mobSearch = adminField{limit: 30}
	p.playerFilter = adminField{limit: 20}
	p.lvMin = adminField{numeric: true, limit: 3}
	p.lvMax = adminField{numeric: true, limit: 3}
	p.itemTarget = adminField{limit: 20}
	p.mobQty = adminField{text: "1", numeric: true, limit: 3}
	p.mobX = adminField{numeric: true, limit: 8}
	p.mobZ = adminField{numeric: true, limit: 8}
	p.reason = adminField{limit: 60}
	p.amount = adminField{numeric: true, limit: 10}
	p.myMoney = adminField{numeric: true, limit: 10}
	p.myPoints = adminField{numeric: true, limit: 10}
	p.myLevel = adminField{numeric: true, limit: 3}
	p.notice = adminField{limit: 100}
	p.tpX = adminField{numeric: true, limit: 8}
	p.tpZ = adminField{numeric: true, limit: 8}
	p.tpMap = adminField{numeric: true, limit: 5}
	p.itemSel, p.mobSel, p.banSel = -1, -1, -1
	p.scrolls = map[string]*adminScroll{}
}

// adminFlying reports the GM fly mode: no gravity, Space rises, Ctrl sinks.
func (a *App) adminFlying() bool {
	return a.admin.fly && a.state != nil && a.state.Self.IsGM && a.state.GMTurbo && !a.state.Self.Dead
}

// adminCommand sends one GM command line through the normal chat path.
func (a *App) adminCommand(format string, args ...any) {
	if a.world == nil {
		return
	}
	text := strings.TrimSpace(fmt.Sprintf(format, args...))
	if p := proto.ChatPacket(proto.ChannelNormal, false, text); p != nil {
		if err := a.world.Send(p); err != nil {
			log.Printf("GM panel: %v", err)
		}
	}
}

// setAdminOpen shows or hides the dashboard (F12, or the GX menu).
func (a *App) setAdminOpen(open bool) {
	p := &a.admin
	if a.state == nil || !a.state.Self.IsGM {
		return
	}
	p.open = open
	p.focus, p.dragging, p.resizing, p.rotating, p.pressed = nil, false, false, false, ""
	if p.open {
		if p.scrolls == nil {
			p.init()
			if a.gameMenu != nil {
				if s := a.gameMenu.Settings; s.AdminW > 0 && s.AdminH > 0 {
					p.x, p.y, p.w, p.h, p.placed = s.AdminX, s.AdminY, s.AdminW, s.AdminH, true
				}
			}
		}
		p.anim, p.nextPoll = 0, 0
	}
}

// adminInput runs before chat and the world: F12 toggles the dashboard, a
// focused text field owns the keyboard and the window owns its own pointer.
func (a *App) adminInput(in *platform.Input, w, h int) *platform.Input {
	p := &a.admin
	if a.state == nil || !a.state.Self.IsGM {
		p.open, p.focus, p.fly = false, nil, false
		return in
	}
	if in.HasKey(platform.KeyF12) {
		a.setAdminOpen(!p.open)
	}
	if !p.open {
		return in
	}
	p.frame, p.fresh = *in, true
	p.place(w, h)
	out := *in
	if in.HasKey(platform.KeyEscape) {
		if p.focus != nil {
			p.focus = nil
		} else {
			p.open = false
		}
		out.Keys = slices.DeleteFunc(slices.Clone(in.Keys), func(k platform.Key) bool { return k == platform.KeyEscape })
		p.frame.Keys = nil
	}
	over := p.contains(in.MouseX, in.MouseY)
	busy := p.dragging || p.resizing || p.rotating || p.pressed != "" || p.anyScrollDrag()
	if p.focus != nil {
		keep := out
		out = platform.Input{MouseX: in.MouseX, MouseY: in.MouseY, SuppressAutoRun: true}
		if !over && !busy {
			out.Pressed, out.Clicked, out.MouseDown = keep.Pressed, keep.Clicked, keep.MouseDown
			out.RightPressed, out.RightDown = keep.RightPressed, keep.RightDown
		}
		return &out
	}
	if over || busy {
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		out.RightPressed, out.RightDown, out.MiddlePressed = false, false, false
		out.Wheel = 0
	}
	return &out
}

func (p *adminPanel) anyScrollDrag() bool {
	for _, s := range p.scrolls {
		if s.dragging {
			return true
		}
	}
	return false
}

func (p *adminPanel) place(w, h int) {
	p.w = max(min(p.w, w-8), min(adminMinW, w-8))
	p.h = max(min(p.h, h-8), min(adminMinH, h-8))
	if !p.placed {
		p.x, p.y, p.placed = (w-p.w)/2, max(4, (h-p.h)/2), true
	}
	p.x = max(0, min(p.x, w-p.w))
	p.y = max(0, min(p.y, h-p.h))
}

func (p *adminPanel) contains(x, y int) bool {
	return p.open && x >= p.x && x < p.x+p.w && y >= p.y && y < p.y+p.h
}

// adminPoll keeps the player list and the selected player live.
func (a *App) adminPoll() {
	p := &a.admin
	if a.clock < p.nextPoll {
		return
	}
	p.nextPoll = a.clock + adminPollSec
	a.adminCommand("/players")
	if p.showBans {
		a.adminCommand("/bans")
	} else if p.selName != "" {
		a.adminCommand("/pinfo %s", p.selName)
	}
}

// adminConsumeReplies parses the structured answers of /players, /pinfo and /bans.
func (a *App) adminConsumeReplies() {
	p := &a.admin
	for _, msg := range a.state.AdminReplies {
		parts := strings.SplitN(msg, "|", 4)
		if len(parts) < 3 {
			continue
		}
		switch parts[1] {
		case "players":
			p.players = p.players[:0]
			for _, rec := range strings.Split(parts[2], ";") {
				f := strings.Split(rec, "~")
				if len(f) < 8 {
					continue
				}
				n := atoiAll(f[1:])
				p.players = append(p.players, adminPlayer{name: f[0], level: n[0], class: n[1], mapID: n[2], x: n[3], z: n[4], faction: n[5], gm: n[6] == 1})
			}
			slices.SortFunc(p.players, func(x, y adminPlayer) int { return strings.Compare(strings.ToLower(x.name), strings.ToLower(y.name)) })
		case "pinfo":
			f := strings.Split(parts[2], "~")
			if len(f) < 2 {
				continue
			}
			p.info = adminPInfo{name: f[0], vals: atoiAll(f[1:])}
			if len(parts) > 3 {
				for _, rec := range strings.Split(parts[3], ";") {
					v := atoiAll(strings.Split(rec, "."))
					if len(v) == 6 {
						p.info.items = append(p.info.items, adminBagItem{v[0], v[1], v[2], v[3], v[4], v[5]})
					}
				}
			}
			slices.SortFunc(p.info.items, func(x, y adminBagItem) int { return (x.bag*256 + x.slot) - (y.bag*256 + y.slot) })
		case "bans":
			p.bans = p.bans[:0]
			for _, rec := range strings.Split(parts[2], ";") {
				f := strings.Split(rec, "~")
				if len(f) == 4 {
					p.bans = append(p.bans, adminBan{f[0], f[1], f[2], f[3]})
				}
			}
			if p.banSel >= len(p.bans) {
				p.banSel = -1
			}
		}
	}
	a.state.AdminReplies = nil
}

func atoiAll(s []string) []int {
	out := make([]int, len(s))
	for i, v := range s {
		out[i], _ = strconv.Atoi(strings.TrimSpace(v))
	}
	return out
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// ---------------------------------------------------------------- widgets

type adminGUI struct {
	a  *App
	p  *adminPanel
	in *platform.Input
}

func (g *adminGUI) free() bool {
	p := g.p
	return !p.dragging && !p.resizing && !p.rotating && !p.anyScrollDrag()
}

func (g *adminGUI) hit(x, y, w, h int) bool {
	in := g.in
	return g.free() && in.MouseX >= x && in.MouseX < x+w && in.MouseY >= y && in.MouseY < y+h
}

func (g *adminGUI) fit(s string, w int) string {
	for g.a.font.Width(s) > w && len([]rune(s)) > 2 {
		s = string([]rune(s)[:len([]rune(s))-1])
	}
	return s
}

func (g *adminGUI) button(id string, x, y, w, h int, label string) bool {
	hot := g.hit(x, y, w, h)
	if hot && g.in.Pressed {
		g.p.pressed = id
	}
	a := g.a
	down := hot && g.p.pressed == id && g.in.MouseDown
	bg := admBtn
	switch {
	case down:
		bg = admBtnDown
	case hot:
		bg = admBtnHot
	}
	r := min(6, h/2)
	a.kRound(x, y, w, h, r, bg)
	border := admLine
	if hot {
		border = withAlpha(admGlow, .7)
	}
	a.kBorder(x, y, w, h, r, border)
	g.center(g.fit(label, w-8), x, y+(h-14)/2, w, admText)
	return hot && g.in.Clicked && g.p.pressed == id
}

// chip is a selectable pill; on marks the active one.
func (g *adminGUI) chip(id string, x, y, w, h int, label string, on bool) bool {
	if !on {
		return g.button(id, x, y, w, h, label)
	}
	a := g.a
	r := min(6, h/2)
	a.kRound(x, y, w, h, r, withAlpha(admGlow, .16))
	a.kBorder(x, y, w, h, r, admGlow)
	g.center(g.fit(label, w-8), x, y+(h-14)/2, w, admGlow)
	return false
}

func (g *adminGUI) toggle(id string, x, y, w, h int, label string, on bool) bool {
	clicked := g.button(id, x, y, w, h, "")
	sp, solid := g.a.sprites, g.a.white
	box := [4]float32{.08, .07, .06, .95}
	if on {
		box = admGlow
	}
	ui.GXRect(sp, solid, x+7, y+(h-10)/2, 10, 10, box)
	ui.GXFrame(sp, solid, x+7, y+(h-10)/2, 10, 10, admLine)
	g.textR(label, x+w-8, y+(h-14)/2, admText)
	return clicked
}

func (g *adminGUI) text(s string, x, y int, c [4]float32) {
	g.a.font.Draw(g.a.sprites, s, x, y, c, 0)
}

// textR draws right-aligned text ending at x.
func (g *adminGUI) textR(s string, x, y int, c [4]float32) {
	g.a.font.Draw(g.a.sprites, s, x-g.a.font.Width(s), y, c, 0)
}

func (g *adminGUI) center(s string, x, y, w int, c [4]float32) {
	g.a.font.Draw(g.a.sprites, s, x+(w-g.a.font.Width(s))/2, y, c, 0)
}

// field is a one-line text box; it reports Enter while focused.
func (g *adminGUI) field(f *adminField, x, y, w, h int, hint string) bool {
	p, in := g.p, g.in
	sp, solid := g.a.sprites, g.a.white
	hot := g.hit(x, y, w, h)
	if in.Pressed {
		if hot {
			p.focus = f
		} else if p.focus == f {
			p.focus = nil
		}
	}
	focused := p.focus == f
	submitted := false
	accept := func(r rune) bool {
		return unicode.IsPrint(r) && len([]rune(f.text)) < f.limit && (!f.numeric || unicode.IsDigit(r) || r == '-' || r == '.')
	}
	if focused && p.fresh {
		for _, r := range in.Chars {
			if accept(r) {
				f.text += string(r)
			}
		}
		for _, k := range in.Keys {
			switch k {
			case platform.KeyBackspace:
				if r := []rune(f.text); len(r) > 0 {
					f.text = string(r[:len(r)-1])
				}
			case platform.KeyDelete:
				f.text = ""
			case platform.KeyEnter:
				submitted = true
			case platform.KeyPaste:
				if in.ReadClipboard != nil {
					for _, r := range in.ReadClipboard() {
						if accept(r) {
							f.text += string(r)
						}
					}
				}
			}
		}
	}
	ui.GXRect(sp, solid, x, y, w, h, [4]float32{.012, .013, .016, 1})
	border := admDim
	if focused {
		border = admGlow
	} else if hot {
		border = admLine
	}
	ui.GXFrame(sp, solid, x, y, w, h, border)
	ty := y + (h-14)/2
	blink := int(g.a.clock*2.2)%2 == 0
	switch {
	case f.text != "":
		s := f.text
		if focused {
			// Typing: keep the caret end visible.
			for g.a.font.Width(s) > w-12 && len([]rune(s)) > 1 {
				s = string([]rune(s)[1:])
			}
		} else {
			s = g.fit(s, w-12)
		}
		g.text(s, x+6, ty, admText)
		if focused && blink {
			ui.GXRect(sp, solid, x+7+g.a.font.Width(s), y+4, 1, h-8, admGlow)
		}
	case focused:
		if blink {
			ui.GXRect(sp, solid, x+7, y+4, 1, h-8, admGlow)
		}
	default:
		g.text(g.fit(hint, w-12), x+7, ty, [4]float32{admDim[0], admDim[1], admDim[2], .9})
	}
	return submitted
}

// header draws a right-aligned section caption over a gold rule.
func (g *adminGUI) header(title string, x, y, w int) {
	g.text(title, x, y, admGlow)
	ui.GXRect(g.a.sprites, g.a.white, x, y+18, w, 1, [4]float32{admDim[0], admDim[1], admDim[2], .7})
}

// list draws a smoothly scrolling list; it reports the row clicked and
// whether that click was a double click.
func (g *adminGUI) list(id string, x, y, w, h, n, sel int, row func(i, x, y, w int)) (int, bool) {
	a, p := g.a, g.p
	sp, solid := a.sprites, a.white
	sc := p.scrolls[id]
	if sc == nil {
		sc = &adminScroll{}
		p.scrolls[id] = sc
	}
	ui.GXRect(sp, solid, x, y, w, h, [4]float32{.034, .035, .041, 1})
	ui.GXFrame(sp, solid, x, y, w, h, admLine)
	content := float32(n * adminRowH)
	view := float32(h - 4)
	maxScroll := max(0, content-view)
	if g.hit(x, y, w, h) && p.fresh && g.in.Wheel != 0 {
		sc.target -= float32(g.in.Wheel) / 120 * adminRowH * 3
	}
	const barW = 8
	thumbH := 0
	if maxScroll > 0 {
		thumbH = max(24, int(view*view/content))
		if g.in.Pressed && g.free() && g.in.MouseX >= x+w-barW-3 && g.in.MouseX < x+w && g.in.MouseY >= y && g.in.MouseY < y+h {
			sc.dragging = true
		}
		if sc.dragging {
			if g.in.MouseDown {
				t := (float32(g.in.MouseY-y-2) - float32(thumbH)/2) / max(1, view-float32(thumbH))
				sc.target = t * maxScroll
				sc.pos = max(0, min(sc.target, maxScroll))
			} else {
				sc.dragging = false
			}
		}
	}
	sc.target = max(0, min(sc.target, maxScroll))
	sc.pos += (sc.target - sc.pos) * min(1, float32(a.frameDT)*16)
	if math.Abs(float64(sc.target-sc.pos)) < .5 {
		sc.pos = sc.target
	}
	sc.pos = max(0, min(sc.pos, maxScroll))
	clicked, double := -1, false
	restore := sp.ClipRect(float32(x+1), float32(y+1), float32(w-2), float32(h-2))
	rw := w - barW - 8
	for i := int(sc.pos) / adminRowH; i < n; i++ {
		ry := y + 2 + i*adminRowH - int(sc.pos)
		if ry > y+h {
			break
		}
		top, bottom := max(ry, y), min(ry+adminRowH, y+h)
		hot := bottom > top && g.hit(x+2, top, rw, bottom-top)
		switch {
		case i == sel:
			ui.GXRect(sp, solid, x+2, ry, rw, adminRowH, [4]float32{admGlow[0], admGlow[1], admGlow[2], .30})
			ui.GXRect(sp, solid, x+2+rw-3, ry, 3, adminRowH, admGlow)
		case hot:
			ui.GXRect(sp, solid, x+2, ry, rw, adminRowH, [4]float32{1, .85, .55, .10})
		case i%2 == 0:
			ui.GXRect(sp, solid, x+2, ry, rw, adminRowH, [4]float32{1, .85, .55, .025})
		}
		if hot && g.in.Pressed {
			p.pressed = id
		}
		if hot && g.in.Clicked && p.pressed == id {
			clicked = i
			double = p.lastClickList == id && p.lastClickRow == i && a.clock-p.lastClickAt < .35
			p.lastClickList, p.lastClickRow, p.lastClickAt = id, i, a.clock
		}
		row(i, x+2, ry, rw)
	}
	restore()
	if maxScroll > 0 {
		thumbY := y + 2 + int(sc.pos/maxScroll*(view-float32(thumbH)))
		ui.GXRect(sp, solid, x+w-barW-3, y+2, barW, h-4, [4]float32{0, 0, 0, .45})
		c := admDim
		if sc.dragging {
			c = admGlow
		}
		ui.GXRect(sp, solid, x+w-barW-2, thumbY, barW-2, thumbH, c)
	}
	if n == 0 {
		g.center("Nothing here", x, y+h/2-7, w, admDim)
	}
	return clicked, double
}

// scrollTo keeps row i inside a list's view.
func (p *adminPanel) scrollTo(id string, i, h int) {
	sc := p.scrolls[id]
	if sc == nil || i < 0 {
		return
	}
	top, bottom := float32(i*adminRowH), float32((i+1)*adminRowH)
	if top < sc.target {
		sc.target = top
	} else if bottom > sc.target+float32(h-4) {
		sc.target = bottom - float32(h-4)
	}
}

func (p *adminPanel) resetScroll(id string) {
	if sc := p.scrolls[id]; sc != nil {
		sc.target, sc.pos = 0, 0
	}
}

// ---------------------------------------------------------------- window

func (a *App) drawAdminPanel(w, h int) {
	p := &a.admin
	if !p.open || a.state == nil || !a.state.Self.IsGM || a.white == nil || a.font == nil || p.scrolls == nil {
		return
	}
	in := p.frame
	if !p.fresh {
		in = platform.Input{MouseX: p.frame.MouseX, MouseY: p.frame.MouseY, MouseDown: p.frame.MouseDown}
	}
	a.adminPoll()
	a.adminConsumeReplies()
	p.place(w, h)
	p.anim = min(1, p.anim+float32(a.frameDT)*7)
	ease := 1 - (1-p.anim)*(1-p.anim)
	g := &adminGUI{a: a, p: p, in: &in}
	sp, solid := a.sprites, a.white
	x, y := p.x, p.y+int((1-ease)*18)
	W, H := p.w, p.h

	_ = sp
	_ = solid
	a.kShadowBox(x, y, W, H, ease)
	a.kRound(x, y, W, H, 12, withAlpha(admGlass, ease))
	a.kBorder(x, y, W, H, 12, admLine)
	a.kRoundTop(x+1, y+1, W-2, adminTitleH-1, 11, admGlass2)
	a.kRect(x+1, y+adminTitleH, W-2, 1, admLine)
	// Window dots and title, like a desktop app.
	for i, c := range [][4]float32{{1, .37, .34, 1}, {1, .74, .2, 1}, {.2, .8, .3, 1}} {
		a.kCircle(x+20+i*18, y+adminTitleH/2, 5, c)
	}
	a.kSpaced(0, "GX ADMIN CONSOLE", x+82, y+(adminTitleH-a.kFontH(0))/2, admGlow)
	if W > 1300 {
		g.textR("F12  •  drag the title to move", x+W-44, y+(adminTitleH-14)/2, admDim)
	}
	if g.button("close", x+W-32, y+6, 24, 22, "x") {
		p.open, p.focus = false, nil
	}
	// Sections: tabs sized to the window so every one stays reachable.
	tabs := []string{"Dashboard", "Season & Battle Pass", "Events", "World Tools"}
	tabX := x + 250
	tabW := min(180, max(90, (W-250-60)/len(tabs)-8))
	for i, label := range tabs {
		if g.chip(fmt.Sprintf("sec%d", i), tabX+i*(tabW+8), y+5, tabW, 24, label, p.section == i) {
			p.section, p.toolArm = i, ""
		}
	}
	overTabs := g.hit(tabX, y, len(tabs)*(tabW+8), adminTitleH)
	if in.Pressed && !overTabs && g.hit(x, y, W-40, adminTitleH) {
		p.dragging, p.dragDX, p.dragDY = true, in.MouseX-p.x, in.MouseY-p.y
	}
	if p.dragging {
		if in.MouseDown {
			p.x, p.y = in.MouseX-p.dragDX, in.MouseY-p.dragDY
			p.place(w, h)
		} else {
			p.dragging = false
			a.adminSaveLayout()
		}
	}
	gx, gy := x+W-adminGripSz-3, y+H-adminGripSz-3
	if in.Pressed && g.hit(gx, gy, adminGripSz+3, adminGripSz+3) {
		p.resizing, p.dragDX, p.dragDY = true, in.MouseX-W, in.MouseY-H
	}
	if p.resizing {
		if in.MouseDown {
			p.w, p.h = max(adminMinW, in.MouseX-p.dragDX), max(adminMinH, in.MouseY-p.dragDY)
			p.place(w, h)
		} else {
			p.resizing = false
			a.adminSaveLayout()
		}
	}

	if p.section >= 1 {
		if p.section == 3 {
			a.adminTools(g, x+adminGap, y+adminTitleH+12, W-2*adminGap, H-adminTitleH-24)
		} else if p.section == 2 {
			a.adminEvents(g, x+adminGap, y+adminTitleH+12, W-2*adminGap, H-adminTitleH-24)
		} else {
			a.adminSeasonEditor(g, x+adminGap, y+adminTitleH+12, W-2*adminGap, H-adminTitleH-24, w, h)
		}
		for i := 0; i < 3; i++ {
			a.kRect(gx+adminGripSz-4-i*5, gy+adminGripSz-1, 3, 2, admLine)
			a.kRect(gx+adminGripSz-1, gy+adminGripSz-4-i*5, 2, 3, admLine)
		}
		if !in.MouseDown {
			p.pressed = ""
		}
		p.fresh = false
		return
	}
	a.adminQuickBar(g, x, y+adminTitleH+6, W)

	top := y + adminTitleH + adminBarH + 14
	bottom := y + H - adminFootH
	sideW := max(280, W*26/100)
	previewW := max(290, W*27/100)
	centerW := W - sideW - previewW - 4*adminGap
	// Players on the left, the catalog in the centre and the preview on the right.
	a.adminPlayersColumn(g, x+adminGap, top, sideW, bottom-top)
	a.adminCatalogColumn(g, x+adminGap+sideW+adminGap, top, centerW, bottom-top)
	a.adminPreviewColumn(g, x+W-adminGap-previewW, top, previewW, bottom-top, w, h)
	a.adminFooter(g, x, bottom+6, W)

	for i := 0; i < 3; i++ {
		ui.GXRect(sp, solid, gx+adminGripSz-4-i*5, gy+adminGripSz-1, 3, 2, admLine)
		ui.GXRect(sp, solid, gx+adminGripSz-1, gy+adminGripSz-4-i*5, 2, 3, admLine)
	}

	if !in.MouseDown {
		p.pressed = ""
	}
	p.fresh = false
}

// adminQuickBar holds the GM modes and instant actions, one click away.
func (a *App) adminQuickBar(g *adminGUI, x, y, W int) {
	p, st := &a.admin, a.state
	type quick struct {
		id, label  string
		on, toggle bool
		run        func()
	}
	items := []quick{
		{"q-turbo", "Turbo", st.GMTurbo, true, func() { a.adminCommand("/turbo") }},
		{"q-fly", "Fly", p.fly, true, func() {
			p.fly = !p.fly
			if p.fly && !st.GMTurbo {
				a.adminCommand("/turbo") // the server allows free height only in turbo
			}
		}},
		{"q-hide", "Hidden", st.GMConcealed, true, func() { a.adminCommand("/char %s", onOff(!st.GMConcealed)) }},
		{"q-immune", "Immune", st.GMImmune, true, func() { a.adminCommand("/attack %s", onOff(!st.GMImmune)) }},
		{"q-cure", "Full Heal", false, false, func() { a.adminCommand("/cure") }},
		{"q-bless", "Bless", false, false, func() { a.adminCommand("/bless") }},
		{"q-clear", "Clear", false, false, func() { a.adminCommand("/weather clear") }},
		{"q-rain", "Rain", false, false, func() { a.adminCommand("/weather rain") }},
		{"q-snow", "Snow", false, false, func() { a.adminCommand("/weather snow") }},
	}
	bx := x + W - 16
	for _, q := range items {
		bw := a.font.Width(q.label) + 24
		if q.toggle {
			bw += 16
		}
		bx -= bw
		var clicked bool
		if q.toggle {
			clicked = g.toggle(q.id, bx, y, bw, 26, q.label, q.on)
		} else {
			clicked = g.button(q.id, bx, y, bw, 26, q.label)
		}
		if clicked {
			q.run()
		}
		bx -= 6
	}
	pos := fmt.Sprintf("Map %d   X %d   Z %d", a.adminMapID(), int(st.Self.X), int(st.Self.Z))
	if p.fly {
		pos += "   (Space up / Ctrl down)"
	}
	g.text(g.fit(pos, bx-x-24), x+16, y+6, admDim)
}

func (a *App) adminMapID() int {
	if a.wv != nil {
		return int(a.wv.mapID)
	}
	return 0
}

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func compactNumber(v uint32) string {
	switch {
	case v >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(v)/1e6)
	case v >= 10_000:
		return fmt.Sprintf("%dK", v/1000)
	}
	return strconv.Itoa(int(v))
}

func groupDigits(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && r != '-' && s[i-1] != '-' && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (a *App) adminSelfName() string {
	if slot, ok := a.selfSlot(); ok {
		return slot.Name
	}
	return ""
}

// adminSaveLayout keeps the dashboard's place and size in CONFIG.INI.
func (a *App) adminSaveLayout() {
	if a.gameMenu == nil {
		return
	}
	p := &a.admin
	s := &a.gameMenu.Settings
	if s.AdminX == p.x && s.AdminY == p.y && s.AdminW == p.w && s.AdminH == p.h {
		return
	}
	s.AdminX, s.AdminY, s.AdminW, s.AdminH = p.x, p.y, p.w, p.h
	a.saveClientSettings()
}
