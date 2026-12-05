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
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX GM admin panel (F12, GM characters only). Every action is an ordinary
// server GM command, so the server keeps checking the GM right; structured
// answers arrive as "GXA|" GM replies that the chat never shows.

const (
	adminW      = 880
	adminH      = 600
	adminTitleH = 34
	adminTabY   = 42
	adminTabH   = 28
	adminTop    = 80 // content top, relative to the panel
	adminLogH   = 62
	adminRowH   = 22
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

type adminPanel struct {
	open           bool
	x, y           int
	placed         bool
	dragging       bool
	dragDX, dragDY int
	tab            int
	frame          platform.Input
	fresh          bool
	pressed        string
	focus          *adminField

	itemSearch, itemQty, itemTarget adminField
	itemsAll, itemsView             []*sdata.Item
	itemQuery                       string
	itemScroll, itemSel             int

	mobSearch, mobQty, mobX, mobZ adminField
	mobsAll, mobsView             []adminMob
	mobQuery                      string
	mobScroll, mobSel             int

	players                 []adminPlayer
	playerScroll, playerSel int
	reason, amount          adminField
	info                    adminPInfo
	infoScroll              int

	myMoney, myPoints, myLevel, notice, tpX, tpZ, tpMap adminField
	fly                                                 bool

	bans              []adminBan
	banScroll, banSel int

	yaw      float32
	rotating bool
	rotateX  int

	previewKey     string
	previewActor   *scene.Character
	previewAp      scene.Appearance
	previewVehicle *scene.Vehicle
	previewMob     *scene.CreatureActor
	previewIcon    *sdata.Item
}

var adminTabs = []string{"العناصر", "الوحوش", "اللاعبين", "أنا والعالم", "المحظورين"}

var adminClassNames = []string{"محارب", "مدافع", "قاتل", "رامي", "ساحر", "كاهن"}

func newAdminFields(p *adminPanel) {
	p.itemQty = adminField{text: "1", numeric: true, limit: 6}
	p.itemSearch = adminField{limit: 30}
	p.itemTarget = adminField{limit: 20}
	p.mobSearch = adminField{limit: 30}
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
	p.itemSel, p.mobSel, p.playerSel, p.banSel = -1, -1, -1, -1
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

// adminInput runs before chat and the world: F12 toggles the panel, a focused
// text field owns the keyboard and the open panel owns its own pointer.
func (a *App) adminInput(in *platform.Input, w, h int) *platform.Input {
	p := &a.admin
	if a.state == nil || !a.state.Self.IsGM {
		p.open, p.focus, p.fly = false, nil, false
		return in
	}
	if in.HasKey(platform.KeyF12) {
		p.open = !p.open
		p.focus, p.dragging, p.rotating, p.pressed = nil, false, false, ""
		if p.open {
			if p.itemQty.limit == 0 {
				newAdminFields(p)
			}
			a.adminRefreshTab()
		}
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
	if p.focus != nil {
		keep := out
		out = platform.Input{MouseX: in.MouseX, MouseY: in.MouseY, SuppressAutoRun: true}
		if !over {
			out.Pressed, out.Clicked, out.MouseDown = keep.Pressed, keep.Clicked, keep.MouseDown
			out.RightPressed, out.RightDown = keep.RightPressed, keep.RightDown
		}
		return &out
	}
	if over || p.dragging || p.rotating || p.pressed != "" {
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		out.RightPressed, out.RightDown, out.MiddlePressed = false, false, false
		out.Wheel = 0
	}
	return &out
}

func (p *adminPanel) place(w, h int) {
	if !p.placed {
		p.x, p.y, p.placed = (w-adminW)/2, max(10, (h-adminH)/2-20), true
	}
	p.x = max(0, min(p.x, w-adminW))
	p.y = max(0, min(p.y, h-adminH))
}

func (p *adminPanel) contains(x, y int) bool {
	return p.open && x >= p.x && x < p.x+adminW && y >= p.y && y < p.y+adminH
}

func (a *App) adminRefreshTab() {
	switch a.admin.tab {
	case 2:
		a.adminCommand("/players")
	case 4:
		a.adminCommand("/bans")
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
			if p.playerSel >= len(p.players) {
				p.playerSel = -1
			}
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
			p.infoScroll = 0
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

// adminGUI is the per-frame immediate-mode context of the panel.
type adminGUI struct {
	a  *App
	p  *adminPanel
	in *platform.Input
}

func (g *adminGUI) hit(x, y, w, h int) bool {
	in := g.in
	return !g.p.dragging && !g.p.rotating && in.MouseX >= x && in.MouseX < x+w && in.MouseY >= y && in.MouseY < y+h
}

func (g *adminGUI) button(id string, x, y, w, h int, label string) bool {
	hot := g.hit(x, y, w, h)
	if hot && g.in.Pressed {
		g.p.pressed = id
	}
	ui.GXButton(g.a.sprites, g.a.font, g.a.white, x, y, w, h, label, hot, hot && g.p.pressed == id && g.in.MouseDown)
	return hot && g.in.Clicked && g.p.pressed == id
}

func (g *adminGUI) toggle(id string, x, y, w, h int, label string, on bool) bool {
	clicked := g.button(id, x, y, w, h, "")
	sp, solid := g.a.sprites, g.a.white
	box := [4]float32{.08, .07, .06, .95}
	if on {
		box = ui.GXGlow
	}
	ui.GXRect(sp, solid, x+8, y+(h-12)/2, 12, 12, box)
	ui.GXFrame(sp, solid, x+8, y+(h-12)/2, 12, 12, ui.GXLine)
	g.a.font.Draw(sp, label, x+w-10-g.a.font.Width(label), y+(h-14)/2, ui.GXText, 0)
	return clicked
}

func (g *adminGUI) text(s string, x, y int, c [4]float32) {
	g.a.font.Draw(g.a.sprites, s, x, y, c, 0)
}

// textR draws right-aligned text ending at x.
func (g *adminGUI) textR(s string, x, y int, c [4]float32) {
	g.a.font.Draw(g.a.sprites, s, x-g.a.font.Width(s), y, c, 0)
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
	if focused && g.p.fresh {
		for _, r := range in.Chars {
			if f.numeric && !(unicode.IsDigit(r) || r == '-' || r == '.') {
				continue
			}
			if !unicode.IsPrint(r) || len([]rune(f.text)) >= f.limit {
				continue
			}
			f.text += string(r)
		}
		for _, k := range in.Keys {
			switch k {
			case platform.KeyBackspace:
				if r := []rune(f.text); len(r) > 0 {
					f.text = string(r[:len(r)-1])
				}
			case platform.KeyEnter:
				submitted = true
			case platform.KeyPaste:
				if in.ReadClipboard != nil {
					for _, r := range in.ReadClipboard() {
						if len([]rune(f.text)) < f.limit && unicode.IsPrint(r) && (!f.numeric || unicode.IsDigit(r) || r == '-' || r == '.') {
							f.text += string(r)
						}
					}
				}
			}
		}
	}
	ui.GXRect(sp, solid, x, y, w, h, [4]float32{.05, .045, .04, .95})
	border := ui.GXDim
	if focused {
		border = ui.GXGlow
	} else if hot {
		border = ui.GXLine
	}
	ui.GXFrame(sp, solid, x, y, w, h, border)
	ty := y + (h-14)/2
	switch {
	case f.text != "":
		s := f.text
		for g.a.font.Width(s) > w-12 && len([]rune(s)) > 1 {
			s = string([]rune(s)[1:])
		}
		g.text(s, x+6, ty, ui.GXText)
		if focused && int(g.a.clock*2)%2 == 0 {
			ui.GXRect(sp, solid, x+7+g.a.font.Width(s), y+4, 1, h-8, ui.GXGlow)
		}
	case focused:
		if int(g.a.clock*2)%2 == 0 {
			ui.GXRect(sp, solid, x+7, y+4, 1, h-8, ui.GXGlow)
		}
	default:
		g.textR(hint, x+w-6, ty, [4]float32{ui.GXDim[0], ui.GXDim[1], ui.GXDim[2], .9})
	}
	return submitted
}

// labeled draws a caption right of a field.
func (g *adminGUI) labeled(f *adminField, label string, x, y, w, labelW int) bool {
	g.textR(label, x+w, y+5, ui.GXText)
	return g.field(f, x, y, w-labelW, 24, "")
}

// list draws a scrolling list and reports the row clicked.
func (g *adminGUI) list(id string, x, y, w, h, n int, scroll *int, sel int, row func(i, x, y, w int)) int {
	sp, solid := g.a.sprites, g.a.white
	rows := h / adminRowH
	ui.GXRect(sp, solid, x, y, w, h, [4]float32{.03, .028, .025, .85})
	ui.GXFrame(sp, solid, x, y, w, h, ui.GXDim)
	if g.hit(x, y, w, h) && g.p.fresh && g.in.Wheel != 0 {
		*scroll -= int(g.in.Wheel / 40)
	}
	*scroll = max(0, min(*scroll, n-rows))
	clicked := -1
	for r := 0; r < rows; r++ {
		i := *scroll + r
		if i >= n {
			break
		}
		ry := y + r*adminRowH
		hot := g.hit(x+1, ry, w-10, adminRowH)
		switch {
		case i == sel:
			ui.GXRect(sp, solid, x+1, ry, w-10, adminRowH, [4]float32{ui.GXGlow[0], ui.GXGlow[1], ui.GXGlow[2], .28})
		case hot:
			ui.GXRect(sp, solid, x+1, ry, w-10, adminRowH, [4]float32{1, .85, .55, .08})
		case r%2 == 0:
			ui.GXRect(sp, solid, x+1, ry, w-10, adminRowH, [4]float32{1, .85, .55, .025})
		}
		if hot && g.in.Pressed {
			g.p.pressed = id
		}
		if hot && g.in.Clicked && g.p.pressed == id {
			clicked = i
		}
		row(i, x+1, ry, w-10)
	}
	// scroll bar
	if n > rows && rows > 0 {
		bh := max(20, h*rows/n)
		by := y + (h-bh)**scroll/max(1, n-rows)
		ui.GXRect(sp, solid, x+w-7, y+2, 4, h-4, [4]float32{0, 0, 0, .5})
		ui.GXRect(sp, solid, x+w-7, by, 4, bh, ui.GXDim)
	}
	return clicked
}

func (a *App) drawAdminPanel(w, h int) {
	p := &a.admin
	if !p.open || a.state == nil || !a.state.Self.IsGM || a.white == nil || a.font == nil {
		return
	}
	in := p.frame
	if !p.fresh {
		in = platform.Input{MouseX: p.frame.MouseX, MouseY: p.frame.MouseY, MouseDown: p.frame.MouseDown, ReadClipboard: p.frame.ReadClipboard}
	}
	a.adminConsumeReplies()
	p.place(w, h)
	g := &adminGUI{a: a, p: p, in: &in}
	sp, solid := a.sprites, a.white
	x, y := p.x, p.y

	// frame
	ui.GXRect(sp, solid, x+5, y+6, adminW, adminH, ui.GXShadow)
	ui.GXRect(sp, solid, x, y, adminW, adminH, ui.GXGlass)
	ui.GXFrame(sp, solid, x, y, adminW, adminH, ui.GXLine)
	ui.GXFrame(sp, solid, x+3, y+3, adminW-6, adminH-6, [4]float32{ui.GXDim[0], ui.GXDim[1], ui.GXDim[2], .7})
	ui.GXRect(sp, solid, x+4, y+4, adminW-8, adminTitleH-6, ui.GXGlass2)
	ui.GXRect(sp, solid, x+16, y+adminTitleH, adminW-32, 1, ui.GXLine)
	ui.GXRect(sp, solid, x+adminW/2-40, y+adminTitleH-1, 80, 3, ui.GXGlow)
	title := "لوحة الإدارة  GX Admin"
	g.text(title, x+(adminW-a.font.Width(title))/2, y+(adminTitleH-14)/2, ui.GXText)
	g.text(a.adminSelfName(), x+16, y+(adminTitleH-14)/2, ui.GXDim)
	if g.button("close", x+adminW-26, y+8, 18, 18, "x") {
		p.open, p.focus = false, nil
	}
	// drag by the title bar
	if in.Pressed && g.hit(x, y, adminW-40, adminTitleH) {
		p.dragging, p.dragDX, p.dragDY = true, in.MouseX-x, in.MouseY-y
	}
	if p.dragging {
		if in.MouseDown {
			p.x, p.y = in.MouseX-p.dragDX, in.MouseY-p.dragDY
			p.place(w, h)
		} else {
			p.dragging = false
		}
	}

	// tabs, right to left
	tw := (adminW - 32) / len(adminTabs)
	for i, label := range adminTabs {
		tx := x + adminW - 16 - (i+1)*tw
		if i == p.tab {
			ui.GXRect(sp, solid, tx+2, y+adminTabY, tw-4, adminTabH, [4]float32{90. / 255, 64. / 255, 34. / 255, 1})
			ui.GXFrame(sp, solid, tx+2, y+adminTabY, tw-4, adminTabH, ui.GXGlow)
			ui.GXRect(sp, solid, tx+2, y+adminTabY+adminTabH-2, tw-4, 2, ui.GXGlow)
			g.text(label, tx+(tw-a.font.Width(label))/2, y+adminTabY+7, ui.GXText)
		} else if g.button("tab"+strconv.Itoa(i), tx+2, y+adminTabY, tw-4, adminTabH, label) {
			p.tab, p.focus = i, nil
			a.adminRefreshTab()
		}
	}

	top := y + adminTop
	bottom := y + adminH - adminLogH - 6
	switch p.tab {
	case 0:
		a.adminItemsTab(g, x, top, bottom, w, h)
	case 1:
		a.adminMobsTab(g, x, top, bottom, w, h)
	case 2:
		a.adminPlayersTab(g, x, top, bottom)
	case 3:
		a.adminSelfTab(g, x, top)
	case 4:
		a.adminBansTab(g, x, top, bottom)
	}

	// result log
	ly := y + adminH - adminLogH
	ui.GXRect(sp, solid, x+16, ly-4, adminW-32, 1, ui.GXDim)
	logs := a.state.AdminLog
	for i := 0; i < 3 && i < len(logs); i++ {
		line := logs[len(logs)-1-i]
		c := ui.GXText
		if i > 0 {
			c = [4]float32{c[0], c[1], c[2], .55}
		}
		a.font.Draw(sp, line, x+18, ly+2+(2-i)*18, c, adminW-36)
	}

	if !in.MouseDown {
		p.pressed = ""
	}
	p.fresh = false
}

// ---------------------------------------------------------------- items

func (a *App) adminItems() []*sdata.Item {
	p := &a.admin
	if p.itemsAll == nil {
		a.itemsItem(1, 1) // loads Item.SData
		for _, it := range a.items {
			if it != nil && it.Name != "" {
				p.itemsAll = append(p.itemsAll, it)
			}
		}
		slices.SortFunc(p.itemsAll, func(x, y *sdata.Item) int {
			return (int(x.Type)*256 + int(x.TypeID)) - (int(y.Type)*256 + int(y.TypeID))
		})
		p.itemQuery = "\x00"
	}
	if q := strings.ToLower(strings.TrimSpace(p.itemSearch.text)); q != p.itemQuery {
		p.itemQuery, p.itemScroll, p.itemSel = q, 0, -1
		p.itemsView = p.itemsView[:0]
		fields := strings.Fields(q)
		for _, it := range p.itemsAll {
			if q == "" || strings.Contains(strings.ToLower(it.Name), q) ||
				len(fields) == 2 && fields[0] == strconv.Itoa(int(it.Type)) && fields[1] == strconv.Itoa(int(it.TypeID)) ||
				len(fields) == 1 && fields[0] == strconv.Itoa(int(it.Type)*1000+int(it.TypeID)) {
				p.itemsView = append(p.itemsView, it)
			}
		}
	}
	return p.itemsView
}

func (a *App) adminItemsTab(g *adminGUI, x, top, bottom, w, h int) {
	p := &a.admin
	items := a.adminItems()
	listX, listW := x+340, adminW-356
	g.field(&p.itemSearch, listX, top, listW-110, 26, "ابحث بالاسم أو النوع والرقم (مثال: 30 5)")
	g.textR(fmt.Sprintf("%d عنصر", len(items)), listX+listW, top+6, ui.GXDim)
	clicked := g.list("items", listX, top+34, listW, bottom-top-34, len(items), &p.itemScroll, p.itemSel, func(i, rx, ry, rw int) {
		it := items[i]
		a.drawItemIcon(it, rx+rw-22, ry+1, 20, [4]float32{1, 1, 1, 1})
		g.textR(it.Name, rx+rw-28, ry+4, ui.GXText)
		g.text(fmt.Sprintf("%d %d", it.Type, it.TypeID), rx+6, ry+4, ui.GXDim)
		if it.MinLevel > 0 {
			g.text(fmt.Sprintf("Lv %d", it.MinLevel), rx+70, ry+4, ui.GXDim)
		}
	})
	if clicked >= 0 {
		p.itemSel = clicked
	}
	var sel *sdata.Item
	if p.itemSel >= 0 && p.itemSel < len(items) {
		sel = items[p.itemSel]
	}
	// preview
	px, pw, ph := x+16, 312, 300
	a.adminPreviewFrame(g, px, top, pw, ph)
	if sel != nil {
		a.adminItemPreview(sel, px, top, pw, ph, w, h)
		name := sel.Name
		g.text(name, px+(pw-a.font.Width(name))/2, top+6, ui.GXText)
		info := fmt.Sprintf("Type %d  ID %d  Lv %d", sel.Type, sel.TypeID, sel.MinLevel)
		g.text(info, px+(pw-a.font.Width(info))/2, top+ph-22, ui.GXDim)
	} else {
		msg := "اختر عنصراً من القائمة"
		g.text(msg, px+(pw-a.font.Width(msg))/2, top+ph/2-7, ui.GXDim)
	}
	cy := top + ph + 12
	g.labeled(&p.itemQty, "الكمية", px, cy, pw, 80)
	cy += 32
	g.labeled(&p.itemTarget, "اسم اللاعب", px, cy, pw, 90)
	cy += 36
	qty := max(1, atoi(p.itemQty.text))
	if g.button("give-me", px, cy, 150, 30, "إسبون لي") && sel != nil {
		a.adminCommand("/getitem %d %d %d", sel.Type, sel.TypeID, qty)
	}
	if g.button("give-to", px+162, cy, 150, 30, "أرسل للاعب") && sel != nil {
		if t := strings.TrimSpace(p.itemTarget.text); t != "" {
			a.adminCommand("/give %s %d %d %d", t, sel.Type, sel.TypeID, qty)
		} else {
			p.focus = &p.itemTarget
		}
	}
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// adminWearing dresses base in an equipment item; mount is the vehicle
// shape of a mount item, or -1.
func (a *App) adminWearing(base scene.Appearance, it *sdata.Item) (ap scene.Appearance, mount int, ok bool) {
	ap = base
	if it.Type == mountItemType {
		return base, int(it.Range), true
	}
	slots := inventoryEquipSlots(it.Type)
	if len(slots) == 0 {
		return base, -1, false
	}
	model := it.Model
	switch slots[0] {
	case 0:
		ap.Helmet, ap.ShowHelmet = int(model), true
	case 1:
		ap.Upper = model
	case 2:
		ap.Lower = model
	case 3:
		ap.Hand = model
	case 4:
		ap.Foot = model
	case 5:
		ap.WeaponType, ap.WeaponModel, ap.WeaponEnchant = it.Type, model, 0
	case 6:
		ap.ShieldType, ap.ShieldModel, ap.OffhandEnchant = it.Type, model, 0
	case 7:
		ap.CloakType, ap.CloakModel = it.Type, model
	default:
		return base, -1, false
	}
	return ap, -1, true
}

func (a *App) adminPreviewFrame(g *adminGUI, x, y, w, h int) {
	sp, solid := a.sprites, a.white
	ui.GXRect(sp, solid, x, y, w, h, [4]float32{.02, .018, .016, .9})
	ui.GXFrame(sp, solid, x, y, w, h, ui.GXLine)
	ui.GXFrame(sp, solid, x+2, y+2, w-4, h-4, [4]float32{ui.GXDim[0], ui.GXDim[1], ui.GXDim[2], .5})
	p, in := g.p, g.in
	if in.Pressed && g.hit(x, y, w, h) {
		p.rotating, p.rotateX = true, in.MouseX
	}
	if p.rotating {
		if in.MouseDown {
			p.yaw += float32(in.MouseX-p.rotateX) * .012
			p.rotateX = in.MouseX
		} else {
			p.rotating = false
		}
	} else {
		p.yaw += float32(a.frameDT) * .5
	}
	g.text("اسحب للتدوير", x+8, y+h-22, [4]float32{ui.GXDim[0], ui.GXDim[1], ui.GXDim[2], .7})
}

func (a *App) adminItemPreview(it *sdata.Item, x, y, pw, ph, w, h int) {
	p := &a.admin
	slot, ok := a.selfSlot()
	if !ok || a.assets == nil {
		return
	}
	key := fmt.Sprintf("i%d.%d.%d", it.Type, it.TypeID, slot.Race)
	if p.previewKey != key {
		p.previewKey = key
		p.previewActor, p.previewVehicle, p.previewMob, p.previewIcon = nil, nil, nil, nil
		base := a.appearance(&slot)
		ap, mount, equip := a.adminWearing(base, it)
		var err error
		switch {
		case !equip:
			p.previewIcon = it
		case mount >= 0:
			if p.previewVehicle, err = a.buildWorldVehicle(slot.Race, uint8(mount)); err != nil {
				log.Printf("GM panel mount preview: %v", err)
				p.previewIcon = it
			}
		default:
			p.previewAp = ap
			if p.previewActor, err = a.buildWorldCharacter(ap, "000_normal"); err != nil {
				log.Printf("GM panel item preview: %v", err)
				p.previewIcon = it
			}
		}
	}
	switch {
	case p.previewVehicle != nil:
		if lo, hi, ok := p.previewVehicle.PreviewBounds(); ok {
			v := p.previewVehicle
			a.adminDrawModel(lo, hi, x+4, y+26, pw-8, ph-52, w, h, func(world render.M4, s *render.Scene3D) {
				v.World = world
				v.Update(float32(a.frameDT))
				v.Draw(a.skinner, s)
			})
		}
	case p.previewActor != nil:
		a.drawTurnedActor(p.previewActor, p.previewAp, x+4, y+26, pw-8, ph-52, w, h, p.yaw, 1.25)
	case p.previewIcon != nil:
		a.drawItemIcon(p.previewIcon, x+pw/2-48, y+ph/2-48, 96, [4]float32{1, 1, 1, 1})
	}
}

// adminDrawModel frames a bind-pose box and draws a model turned by the panel yaw.
func (a *App) adminDrawModel(lo, hi render.V3, x, y, width, height, w, h int, draw func(render.M4, *render.Scene3D)) {
	const fov = 34 * math.Pi / 180
	center := lo.Add(hi).Scale(.5)
	size := hi.Sub(lo)
	tanV := math.Tan(fov / 2)
	tanH := tanV * float64(width) / float64(height)
	length := float64(max(size[0], size[2]))
	distance := float32(math.Max(float64(size[1])/2/tanV, length*.5/tanH)+length/2) * .9
	if distance <= .01 || math.IsNaN(float64(distance)) {
		return
	}
	a.sprites.Flush()
	s := a.actorPreviewScene()
	s.InViewport(x, y, width, height, h, func() {
		s.SetCameraView(render.V3{0, center[1], distance}, render.V3{0, center[1], 0}, render.V3{0, 1, 0})
		s.Proj = render.PerspectiveFovLH(fov, float32(width)/float32(height), .01, distance*4+100)
		s.FogStart, s.FogEnd = 100000, 200000
		s.LightDir = render.V3{-1, -1, -1}
		s.CharacterAmbient = 1
		s.Begin()
		yaw := float32(-35*math.Pi/180) + a.admin.yaw
		facing := render.V3{float32(math.Sin(float64(yaw))), 0, -float32(math.Cos(float64(yaw)))}
		world := render.Basis(render.V3{}, facing, render.V3{0, 1, 0})
		world[12] = -center[0]*world[0] - center[2]*world[8]
		world[14] = -center[0]*world[2] - center[2]*world[10]
		draw(world, &s)
		s.End()
	})
	a.sprites.Begin(w, h)
}

// ---------------------------------------------------------------- monsters

func (a *App) adminMobs() []adminMob {
	p := &a.admin
	if p.mobsAll == nil && a.assets != nil {
		n := a.assets.MonsterCount()
		for id := 1; id < n && id <= 65535; id++ {
			d, err := a.assets.MonsterDefinition(uint16(id))
			if err != nil || strings.TrimSpace(d.Name) == "" {
				continue
			}
			p.mobsAll = append(p.mobsAll, adminMob{uint16(id), d.Name, d.Level, d.HP})
		}
		p.mobQuery = "\x00"
	}
	if q := strings.ToLower(strings.TrimSpace(p.mobSearch.text)); q != p.mobQuery {
		p.mobQuery, p.mobScroll, p.mobSel = q, 0, -1
		p.mobsView = p.mobsView[:0]
		for _, m := range p.mobsAll {
			if q == "" || strings.Contains(strings.ToLower(m.name), q) || q == strconv.Itoa(int(m.id)) {
				p.mobsView = append(p.mobsView, m)
			}
		}
	}
	return p.mobsView
}

func (a *App) adminMobsTab(g *adminGUI, x, top, bottom, w, h int) {
	p := &a.admin
	mobs := a.adminMobs()
	listX, listW := x+340, adminW-356
	g.field(&p.mobSearch, listX, top, listW-110, 26, "ابحث بالاسم أو الرقم")
	g.textR(fmt.Sprintf("%d وحش", len(mobs)), listX+listW, top+6, ui.GXDim)
	clicked := g.list("mobs", listX, top+34, listW, bottom-top-34, len(mobs), &p.mobScroll, p.mobSel, func(i, rx, ry, rw int) {
		m := mobs[i]
		c := ui.GXText
		if m.id >= 5047 && m.id <= 5065 {
			c = ui.GXGlow // the GX custom Claudian monsters
		}
		g.textR(m.name, rx+rw-6, ry+4, c)
		g.text(strconv.Itoa(int(m.id)), rx+6, ry+4, ui.GXDim)
		g.text(fmt.Sprintf("Lv %d", m.level), rx+56, ry+4, ui.GXDim)
		g.text(fmt.Sprintf("HP %s", compactNumber(m.hp)), rx+116, ry+4, ui.GXDim)
	})
	if clicked >= 0 {
		p.mobSel = clicked
	}
	var sel *adminMob
	if p.mobSel >= 0 && p.mobSel < len(mobs) {
		sel = &mobs[p.mobSel]
	}
	px, pw, ph := x+16, 312, 300
	a.adminPreviewFrame(g, px, top, pw, ph)
	if sel != nil {
		key := fmt.Sprintf("m%d", sel.id)
		if p.previewKey != key {
			p.previewKey = key
			p.previewActor, p.previewVehicle, p.previewIcon = nil, nil, nil
			var err error
			if p.previewMob, err = a.buildWorldMonster(sel.id); err != nil {
				log.Printf("GM panel monster preview %d: %v", sel.id, err)
				p.previewMob = nil
			}
		}
		if m := p.previewMob; m != nil {
			if lo, hi, ok := m.PreviewBounds(); ok {
				a.adminDrawModel(lo, hi, px+4, top+26, pw-8, ph-52, w, h, func(world render.M4, s *render.Scene3D) {
					m.World = world
					m.Update(float32(a.frameDT))
					m.Draw(a.skinner, s)
				})
			}
		} else {
			msg := "لا يوجد مجسم"
			g.text(msg, px+(pw-a.font.Width(msg))/2, top+ph/2-7, ui.GXDim)
		}
		g.text(sel.name, px+(pw-a.font.Width(sel.name))/2, top+6, ui.GXText)
		info := fmt.Sprintf("ID %d  Lv %d  HP %s", sel.id, sel.level, compactNumber(sel.hp))
		g.text(info, px+(pw-a.font.Width(info))/2, top+ph-22, ui.GXDim)
	} else {
		msg := "اختر وحشاً من القائمة"
		g.text(msg, px+(pw-a.font.Width(msg))/2, top+ph/2-7, ui.GXDim)
	}
	cy := top + ph + 12
	g.labeled(&p.mobQty, "العدد (1-100)", px, cy, pw, 110)
	cy += 32
	g.textR("الإحداثيات X / Z", px+pw, cy+5, ui.GXText)
	g.field(&p.mobX, px, cy, 80, 24, "X")
	g.field(&p.mobZ, px+88, cy, 80, 24, "Z")
	cy += 34
	qty := min(100, max(1, atoi(p.mobQty.text)))
	if g.button("mob-here", px, cy, 100, 30, "عندي") && sel != nil {
		a.adminCommand("/mmake %d %d", sel.id, qty)
	}
	if g.button("mob-at", px+106, cy, 100, 30, "في الإحداثيات") && sel != nil {
		if p.mobX.text != "" && p.mobZ.text != "" {
			a.adminCommand("/mmakeat %d %d %s %s", sel.id, qty, p.mobX.text, p.mobZ.text)
		}
	}
	if g.button("mob-pos", px+212, cy, 100, 30, "موقعي") {
		p.mobX.text = strconv.Itoa(int(a.state.Self.X))
		p.mobZ.text = strconv.Itoa(int(a.state.Self.Z))
	}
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

// ---------------------------------------------------------------- players

func (a *App) adminPlayersTab(g *adminGUI, x, top, bottom int) {
	p := &a.admin
	listW := 380
	listX := x + adminW - 16 - listW
	g.textR(fmt.Sprintf("اللاعبين المتصلين: %d", len(p.players)), listX+listW, top+6, ui.GXText)
	if g.button("pl-refresh", listX, top, 110, 26, "تحديث") {
		a.adminCommand("/players")
	}
	clicked := g.list("players", listX, top+34, listW, bottom-top-34, len(p.players), &p.playerScroll, p.playerSel, func(i, rx, ry, rw int) {
		pl := p.players[i]
		c := ui.GXText
		if pl.gm {
			c = ui.GXGlow
		}
		g.textR(pl.name, rx+rw-6, ry+4, c)
		cls := "?"
		if pl.class >= 0 && pl.class < len(adminClassNames) {
			cls = adminClassNames[pl.class]
		}
		g.text(fmt.Sprintf("Lv %d", pl.level), rx+6, ry+4, ui.GXDim)
		g.text(cls, rx+62, ry+4, ui.GXDim)
		g.text(fmt.Sprintf("M%d", pl.mapID), rx+120, ry+4, ui.GXDim)
	})
	if clicked >= 0 {
		p.playerSel = clicked
		a.adminCommand("/pinfo %s", p.players[clicked].name)
	}
	name := ""
	if p.playerSel >= 0 && p.playerSel < len(p.players) {
		name = p.players[p.playerSel].name
	}
	lx, lw := x+16, adminW-32-listW-16
	cy := top
	head := "اختر لاعباً"
	if name != "" {
		head = name
	}
	g.textR(head, lx+lw, cy+6, ui.GXGlow)
	cy += 30
	bw := (lw - 12) / 4
	act := func(i int, id, label string) bool {
		return g.button(id, lx+lw-(i+1)*bw-i*4, cy, bw, 28, label) && name != ""
	}
	if act(0, "pl-info", "تحديث المعلومات") {
		a.adminCommand("/pinfo %s", name)
	}
	if act(1, "pl-go", "اذهب إليه") {
		a.adminCommand("/amove %s", name)
	}
	if act(2, "pl-bring", "استدعاء عندي") {
		a.adminCommand("/asummon %s", name)
	}
	if act(3, "pl-send", "أرسل له عنصر") {
		p.itemTarget.text, p.tab = name, 0
	}
	cy += 36
	g.textR("السبب", lx+lw, cy+5, ui.GXText)
	g.field(&p.reason, lx+170, cy, lw-230, 24, "سبب الطرد أو الحظر")
	if g.button("pl-kick", lx, cy-1, 80, 26, "طرد") && name != "" {
		a.adminCommand("/kick %s %s", name, p.reason.text)
	}
	if g.button("pl-ban", lx+86, cy-1, 80, 26, "حظر") && name != "" {
		reason := strings.TrimSpace(p.reason.text)
		if reason == "" {
			p.focus = &p.reason
		} else {
			a.adminCommand("/ban %s %s", name, reason)
		}
	}
	cy += 32
	g.textR("المبلغ", lx+lw, cy+5, ui.GXText)
	g.field(&p.amount, lx+250, cy, lw-310, 24, "0")
	if g.button("pl-money", lx, cy-1, 120, 26, "تعديل الفلوس") && name != "" && p.amount.text != "" {
		a.adminCommand("/money %s %d", name, max(0, atoi(p.amount.text)))
	}
	if g.button("pl-points", lx+126, cy-1, 120, 26, "تعديل النقاط") && name != "" && p.amount.text != "" {
		a.adminCommand("/points %s %d", name, max(0, atoi(p.amount.text)))
	}
	cy += 36
	ui.GXRect(a.sprites, a.white, lx, cy-4, lw, 1, ui.GXDim)
	info := p.info
	if name == "" || !strings.EqualFold(info.name, name) || len(info.vals) < 20 {
		if name != "" {
			g.textR("...جاري جلب المعلومات", lx+lw, cy+6, ui.GXDim)
		}
		return
	}
	v := info.vals
	cls := "?"
	if v[1] >= 0 && v[1] < len(adminClassNames) {
		cls = adminClassNames[v[1]]
	}
	lines := [][2]string{
		{"المستوى / المهنة", fmt.Sprintf("%d  %s", v[0], cls)},
		{"الخريطة / الموقع", fmt.Sprintf("%d   X %d  Z %d", v[3], v[4], v[5])},
		{"الفلوس", groupDigits(v[6])},
		{"المجوهرات المدفوعة (النقاط)", groupDigits(v[7])},
		{"STR DEX REC", fmt.Sprintf("%d  %d  %d", v[8], v[9], v[10])},
		{"INT WIS LUC", fmt.Sprintf("%d  %d  %d", v[11], v[12], v[13])},
		{"HP / MP / SP", fmt.Sprintf("%d/%d  %d  %d", v[14], v[15], v[16], v[17])},
		{"القتلات / الموتات", fmt.Sprintf("%d / %d", v[18], v[19])},
	}
	half := lw / 2
	for i, l := range lines {
		col, row := i%2, i/2
		cx := lx + lw - col*half
		ry := cy + row*20
		g.textR(l[0], cx-4, ry, ui.GXDim)
		g.text(l[1], cx-half+6, ry, ui.GXText)
	}
	cy += 4*20 + 8
	g.textR(fmt.Sprintf("الشنطة والمعدات (%d)", len(info.items)), lx+lw, cy, ui.GXText)
	cy += 20
	items := info.items
	g.list("pinfo", lx, cy, lw, bottom-cy, len(items), &p.infoScroll, -1, func(i, rx, ry, rw int) {
		it := items[i]
		where := fmt.Sprintf("حقيبة %d", it.bag)
		if it.bag == 0 {
			where = "مُجهّز"
		}
		g.text(fmt.Sprintf("%s / %d", where, it.slot), rx+6, ry+4, ui.GXDim)
		d := a.itemsItem(uint8(it.typ), uint8(it.id))
		name := fmt.Sprintf("%d %d", it.typ, it.id)
		if d != nil {
			a.drawItemIcon(d, rx+rw-22, ry+1, 20, [4]float32{1, 1, 1, 1})
			name = d.Name
		}
		if it.count > 1 {
			name = fmt.Sprintf("%s  x%d", name, it.count)
		}
		g.textR(name, rx+rw-28, ry+4, ui.GXText)
	})
}

func groupDigits(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---------------------------------------------------------------- self/world

func (a *App) adminSelfTab(g *adminGUI, x, top int) {
	p := &a.admin
	st := a.state
	colW := (adminW - 48) / 2
	rx := x + adminW - 16 - colW // right column
	lx := x + 16                 // left column
	section := func(cx, cy int, title string) {
		g.textR(title, cx+colW, cy, ui.GXGlow)
		ui.GXRect(a.sprites, a.white, cx, cy+18, colW, 1, ui.GXDim)
	}

	// right column: modes
	cy := top
	section(rx, cy, "أوضاع الأدمن")
	cy += 28
	if g.toggle("t-turbo", rx, cy, colW, 28, "سرعة عالية (Turbo)", st.GMTurbo) {
		a.adminCommand("/turbo")
	}
	cy += 34
	if g.toggle("t-fly", rx, cy, colW, 28, "طيران  (Space صعود / Ctrl نزول)", p.fly) {
		p.fly = !p.fly
		if p.fly && !st.GMTurbo {
			a.adminCommand("/turbo") // the server allows free height only in turbo
		}
	}
	cy += 34
	if g.toggle("t-hide", rx, cy, colW, 28, "إخفاء الشخصية", st.GMConcealed) {
		a.adminCommand("/char %s", onOff(!st.GMConcealed))
	}
	cy += 34
	if g.toggle("t-immune", rx, cy, colW, 28, "حصانة من الهجوم", st.GMImmune) {
		a.adminCommand("/attack %s", onOff(!st.GMImmune))
	}
	cy += 40
	bw := (colW - 8) / 3
	if g.button("s-cure", rx+colW-bw, cy, bw, 28, "علاج كامل") {
		a.adminCommand("/cure")
	}
	if g.button("s-bless", rx+colW-2*bw-4, cy, bw, 28, "مباركة") {
		a.adminCommand("/bless")
	}
	if g.button("s-pos", rx, cy, bw, 28, "موقعي") {
		a.adminCommand("/tp %d %d", int(st.Self.X), int(st.Self.Z))
	}
	cy += 44
	section(rx, cy, "إعلان لكل اللاعبين")
	cy += 28
	sendNotice := g.field(&p.notice, rx, cy, colW, 26, "اكتب الرسالة الجماعية")
	cy += 32
	if (g.button("s-notice", rx, cy, colW, 28, "إرسال الإعلان") || sendNotice) && strings.TrimSpace(p.notice.text) != "" {
		a.adminCommand("/notice %s", p.notice.text)
		p.notice.text = ""
	}

	// left column: values and travel
	cy = top
	section(lx, cy, "فلوسي ونقاطي ومستواي")
	cy += 28
	row := func(f *adminField, label, id, btn string) bool {
		g.textR(label, lx+colW, cy+5, ui.GXText)
		g.field(f, lx+110, cy, colW-220, 24, "")
		clicked := g.button(id, lx, cy-1, 104, 26, btn) && f.text != ""
		cy += 32
		return clicked
	}
	g.text(fmt.Sprintf("الحالي: %s", groupDigits(int(st.Details.Money))), lx, cy-24+28, ui.GXDim)
	cy += 18
	if row(&p.myMoney, "الفلوس", "s-money", "تعيين") {
		a.adminCommand("/set money %d", max(0, atoi(p.myMoney.text)))
	}
	if row(&p.myPoints, "النقاط", "s-points", "تعيين") {
		a.adminCommand("/points %s %d", a.adminSelfName(), max(0, atoi(p.myPoints.text)))
	}
	if row(&p.myLevel, "المستوى", "s-level", "تعيين") {
		a.adminCommand("/set level %d", max(1, atoi(p.myLevel.text)))
	}
	cy += 12
	section(lx, cy, "الانتقال")
	cy += 28
	g.textR("X / Z / الخريطة", lx+colW, cy+5, ui.GXText)
	g.field(&p.tpX, lx, cy, 90, 24, "X")
	g.field(&p.tpZ, lx+96, cy, 90, 24, "Z")
	g.field(&p.tpMap, lx+192, cy, 70, 24, "Map")
	cy += 34
	if g.button("s-tp", lx, cy, 150, 28, "انتقل للإحداثيات") && p.tpX.text != "" && p.tpZ.text != "" {
		if p.tpMap.text != "" {
			a.adminCommand("/tp %s %s %s", p.tpX.text, p.tpZ.text, p.tpMap.text)
		} else {
			a.adminCommand("/tp %s %s", p.tpX.text, p.tpZ.text)
		}
	}
	if g.button("s-cmove", lx+156, cy, 150, 28, "انتقل للخريطة") && p.tpMap.text != "" {
		a.adminCommand("/cmove %s", p.tpMap.text)
	}
	cy += 36
	g.text(fmt.Sprintf("موقعي الآن: خريطة %d   X %d  Z %d", a.adminMapID(), int(st.Self.X), int(st.Self.Z)), lx, cy, ui.GXDim)
	cy += 30
	section(lx, cy, "الطقس")
	cy += 28
	ww := (colW - 8) / 3
	if g.button("w-clear", lx+colW-ww, cy, ww, 28, "صافي") {
		a.adminCommand("/weather clear")
	}
	if g.button("w-rain", lx+colW-2*ww-4, cy, ww, 28, "مطر") {
		a.adminCommand("/weather rain")
	}
	if g.button("w-snow", lx, cy, ww, 28, "ثلج") {
		a.adminCommand("/weather snow")
	}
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

// ---------------------------------------------------------------- bans

func (a *App) adminBansTab(g *adminGUI, x, top, bottom int) {
	p := &a.admin
	lx, lw := x+16, adminW-32
	g.textR(fmt.Sprintf("الحسابات المحظورة: %d", len(p.bans)), lx+lw, top+6, ui.GXText)
	if g.button("b-refresh", lx, top, 110, 26, "تحديث") {
		a.adminCommand("/bans")
	}
	sel := ""
	if p.banSel >= 0 && p.banSel < len(p.bans) {
		sel = p.bans[p.banSel].name
	}
	if g.button("b-unban", lx+116, top, 150, 26, "فك الحظر") && sel != "" {
		a.adminCommand("/unban %s", sel)
		a.adminCommand("/bans")
	}
	clicked := g.list("bans", lx, top+34, lw, bottom-top-34, len(p.bans), &p.banScroll, p.banSel, func(i, rx, ry, rw int) {
		b := p.bans[i]
		g.textR(b.name, rx+rw-6, ry+4, ui.GXText)
		g.textR(b.reason, rx+rw-190, ry+4, ui.GXDim)
		g.text(b.at, rx+6, ry+4, ui.GXDim)
		g.text(b.by, rx+180, ry+4, ui.GXDim)
	})
	if clicked >= 0 {
		p.banSel = clicked
	}
}

func (a *App) adminSelfName() string {
	if slot, ok := a.selfSlot(); ok {
		return slot.Name
	}
	return ""
}
