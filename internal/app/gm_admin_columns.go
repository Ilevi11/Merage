package app

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

var adminItemCats = []string{"All", "Weapons", "Armor", "Accessories", "Mounts", "Costumes", "Lapis", "Consumables"}

var adminMobCats = []string{"All", "Normal", "Bosses", "GX Monsters"}

const adminLapisType = 30

func adminItemCat(it *sdata.Item) int {
	switch {
	case it.Type == mountItemType:
		return 4
	case it.Type == adminLapisType:
		return 6
	}
	slots := inventoryEquipSlots(it.Type)
	if len(slots) == 0 {
		return 7
	}
	switch s := slots[0]; {
	case s == 5:
		return 1
	case s <= 4 || s == 6:
		return 2
	case s >= 14:
		return 5
	}
	return 3
}

func adminMobCat(m adminMob) int {
	switch {
	case m.id >= 5047 && m.id <= 5065:
		return 3
	case m.hp >= 1_000_000:
		return 2
	}
	return 1
}

func adminCatColor(cat int) [4]float32 {
	colors := [][4]float32{admText, {1, .55, .45, 1}, {.6, .8, 1, 1}, {.85, .65, 1, 1}, {.6, 1, .7, 1}, {1, .75, .9, 1}, {.5, .95, 1, 1}, {.9, .9, .75, 1}}
	return colors[cat%len(colors)]
}

// ---------------------------------------------------------------- players

func (a *App) adminPlayersColumn(g *adminGUI, x, y, w, h int) {
	p := &a.admin
	segW := (w - 6) / 2
	if g.chip("seg-on", x+w-segW, y, segW, 26, fmt.Sprintf("Online (%d)", len(p.players)), !p.showBans) {
		p.showBans, p.nextPoll = false, 0
	}
	if g.chip("seg-ban", x, y, segW, 26, fmt.Sprintf("Banned (%d)", len(p.bans)), p.showBans) {
		p.showBans, p.nextPoll = true, 0
	}
	y += 32
	h -= 32
	if p.showBans {
		a.adminBansColumn(g, x, y, w, h)
		return
	}
	g.field(&p.playerFilter, x, y, w, 24, "Search players")
	y += 30
	h -= 30
	q := strings.ToLower(strings.TrimSpace(p.playerFilter.text))
	var view []adminPlayer
	sel := -1
	for _, pl := range p.players {
		if q == "" || strings.Contains(strings.ToLower(pl.name), q) {
			if strings.EqualFold(pl.name, p.selName) {
				sel = len(view)
			}
			view = append(view, pl)
		}
	}
	listH := max(adminRowH*4+4, h*28/100)
	clicked, double := g.list("players", x, y, w, listH, len(view), sel, func(i, rx, ry, rw int) {
		pl := view[i]
		c := admText
		if pl.gm {
			c = admGlow
		}
		g.text(pl.name, rx+8, ry+5, c)
		cls := "?"
		if pl.class >= 0 && pl.class < len(adminClassNames) {
			cls = adminClassNames[pl.class]
		}
		g.textR(fmt.Sprintf("Lv %d  %s  M%d", pl.level, cls, pl.mapID), rx+rw-8, ry+5, admDim)
	})
	if clicked >= 0 {
		p.selName = view[clicked].name
		p.itemTarget.text = p.selName
		a.adminCommand("/pinfo %s", p.selName)
		if double {
			a.adminCommand("/amove %s", p.selName)
		}
	}
	y += listH + 10
	h -= listH + 10
	a.adminPlayerCard(g, x, y, w, h)
}

func (a *App) adminPlayerCard(g *adminGUI, x, y, w, h int) {
	p := &a.admin
	bottom := y + h
	name := p.selName
	if name == "" {
		g.center("Select a player — double-click to go to them", x, y+20, w, admDim)
		return
	}
	g.header(name, x, y, w)
	y += 26
	bw := (w - 8) / 3
	col := func(i int) int { return x + w - (i+1)*bw - i*4 }
	if g.button("pl-go", col(0), y, bw, 26, "Go to") {
		a.adminCommand("/amove %s", name)
	}
	if g.button("pl-bring", col(1), y, bw, 26, "Summon") {
		a.adminCommand("/asummon %s", name)
	}
	if g.button("pl-info", col(2), y, bw, 26, "Refresh") {
		a.adminCommand("/pinfo %s", name)
	}
	y += 32
	fw := w - 2*(bw+4)
	g.field(&p.reason, col(0)+bw-fw, y, fw, 24, "Reason")
	if g.button("pl-kick", col(1), y-1, bw, 26, "Kick") {
		a.adminCommand("/kick %s %s", name, p.reason.text)
		p.nextPoll = a.clock + .8
	}
	if g.button("pl-ban", col(2), y-1, bw, 26, "Ban") {
		if r := strings.TrimSpace(p.reason.text); r == "" {
			p.focus = &p.reason
		} else {
			a.adminCommand("/ban %s %s", name, r)
			p.nextPoll = a.clock + .8
		}
	}
	y += 32
	g.field(&p.amount, col(0)+bw-fw, y, fw, 24, "Amount")
	if g.button("pl-money", col(1), y-1, bw, 26, "Set gold") && p.amount.text != "" {
		a.adminCommand("/money %s %d", name, max(0, atoi(p.amount.text)))
		p.nextPoll = a.clock + .6
	}
	if g.button("pl-points", col(2), y-1, bw, 26, "Set points") && p.amount.text != "" {
		a.adminCommand("/points %s %d", name, max(0, atoi(p.amount.text)))
		p.nextPoll = a.clock + .6
	}
	y += 34
	info := p.info
	if !strings.EqualFold(info.name, name) || len(info.vals) < 20 {
		g.center("Loading details...", x, y+6, w, admDim)
		return
	}
	v := info.vals
	cls := "?"
	if v[1] >= 0 && v[1] < len(adminClassNames) {
		cls = adminClassNames[v[1]]
	}
	lines := [][2]string{
		{"Level", fmt.Sprintf("%d %s", v[0], cls)},
		{"Position", fmt.Sprintf("M%d  %d,%d", v[3], v[4], v[5])},
		{"Gold", groupDigits(v[6])},
		{"Points", groupDigits(v[7])},
		{"STR DEX REC", fmt.Sprintf("%d %d %d", v[8], v[9], v[10])},
		{"INT WIS LUC", fmt.Sprintf("%d %d %d", v[11], v[12], v[13])},
		{"HP", fmt.Sprintf("%s/%s", compactNumber(uint32(v[14])), compactNumber(uint32(v[15])))},
		{"Kills / Deaths", fmt.Sprintf("%d / %d", v[18], v[19])},
	}
	half := w / 2
	for i, l := range lines {
		c, r := i%2, i/2
		right := x + w - c*half
		ry := y + r*19
		g.textR(l[0], right-4, ry, admDim)
		g.text(g.fit(l[1], half-a.font.Width(l[0])-14), right-half+4, ry, admText)
	}
	y += 4*19 + 6
	items := info.items
	g.header(fmt.Sprintf("Inventory & equipment (%d)", len(items)), x, y, w)
	y += 24
	if bottom-y < adminRowH+4 {
		return
	}
	g.list("bag", x, y, w, bottom-y, len(items), -1, func(i, rx, ry, rw int) {
		it := items[i]
		where := fmt.Sprintf("Bag %d/%d", it.bag, it.slot)
		if it.bag == 0 {
			where = fmt.Sprintf("Equipped %d", it.slot)
		}
		g.text(where, rx+6, ry+5, admDim)
		label := fmt.Sprintf("%d %d", it.typ, it.id)
		if d := a.itemsItem(uint8(it.typ), uint8(it.id)); d != nil {
			a.drawItemIcon(d, rx+rw-22, ry+2, 20, [4]float32{1, 1, 1, 1})
			label = d.Name
		}
		if it.count > 1 {
			label = fmt.Sprintf("%s  x%d", label, it.count)
		}
		g.textR(g.fit(label, rw-a.font.Width(where)-40), rx+rw-28, ry+5, admText)
	})
}

func (a *App) adminBansColumn(g *adminGUI, x, y, w, h int) {
	p := &a.admin
	clicked, _ := g.list("bans", x, y, w, h-84, len(p.bans), p.banSel, func(i, rx, ry, rw int) {
		b := p.bans[i]
		g.textR(b.name, rx+rw-8, ry+5, admText)
		g.text(g.fit(b.reason, rw/2), rx+6, ry+5, admDim)
	})
	if clicked >= 0 {
		p.banSel = clicked
	}
	y += h - 76
	if p.banSel >= 0 && p.banSel < len(p.bans) {
		b := p.bans[p.banSel]
		g.textR(g.fit("Reason: "+b.reason, w), x+w, y, admText)
		g.textR(g.fit(fmt.Sprintf("By %s  —  %s", b.by, b.at), w), x+w, y+20, admDim)
		if g.button("b-unban", x, y+44, w, 28, "Unban "+b.name) {
			a.adminCommand("/unban %s", b.name)
			p.banSel, p.nextPoll = -1, a.clock+.5
		}
	} else {
		g.center("Select an account to see the reason and unban", x, y+24, w, admDim)
	}
}

// ---------------------------------------------------------------- catalog

func (a *App) adminCatalog() {
	p := &a.admin
	if p.itemsAll == nil {
		a.itemsItem(1, 1) // loads Item.SData
		for _, it := range a.items {
			if it == nil || strings.TrimSpace(it.Name) == "" || strings.HasPrefix(it.Name, "???") {
				continue
			}
			p.itemsAll = append(p.itemsAll, it)
		}
		slices.SortFunc(p.itemsAll, func(x, y *sdata.Item) int {
			return (int(x.Type)*256 + int(x.TypeID)) - (int(y.Type)*256 + int(y.TypeID))
		})
	}
	if p.mobsAll == nil && a.assets != nil {
		n := a.assets.MonsterCount()
		for id := 1; id < n && id <= 65535; id++ {
			d, err := a.assets.MonsterDefinition(uint16(id))
			if err != nil || strings.TrimSpace(d.Name) == "" || strings.HasPrefix(d.Name, "???") {
				continue
			}
			p.mobsAll = append(p.mobsAll, adminMob{uint16(id), d.Name, d.Level, d.HP})
		}
	}
	search := p.itemSearch.text
	cat := p.itemCat
	if p.catalogMobs {
		search, cat = p.mobSearch.text, p.mobCat
	}
	key := fmt.Sprintf("%v|%s|%d|%s|%s", p.catalogMobs, search, cat, p.lvMin.text, p.lvMax.text)
	if key == p.viewKey {
		return
	}
	p.viewKey = key
	q := strings.ToLower(strings.TrimSpace(search))
	fields := strings.Fields(q)
	lo, hi := atoi(p.lvMin.text), atoi(p.lvMax.text)
	if hi == 0 {
		hi = 1 << 30
	}
	if p.catalogMobs {
		p.mobsView = p.mobsView[:0]
		for _, m := range p.mobsAll {
			if (cat == 0 || adminMobCat(m) == cat) && int(m.level) >= lo && int(m.level) <= hi &&
				(q == "" || strings.Contains(strings.ToLower(m.name), q) || q == strconv.Itoa(int(m.id))) {
				p.mobsView = append(p.mobsView, m)
			}
		}
		p.mobSel = -1
		p.resetScroll("catalog")
		return
	}
	p.itemsView = p.itemsView[:0]
	for _, it := range p.itemsAll {
		if cat != 0 && adminItemCat(it) != cat || int(it.MinLevel) < lo || int(it.MinLevel) > hi {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(it.Name), q) ||
			len(fields) == 2 && fields[0] == strconv.Itoa(int(it.Type)) && fields[1] == strconv.Itoa(int(it.TypeID)) ||
			len(fields) == 1 && fields[0] == strconv.Itoa(int(it.Type)*1000+int(it.TypeID)) {
			p.itemsView = append(p.itemsView, it)
		}
	}
	p.itemSel = -1
	p.resetScroll("catalog")
}

func (a *App) adminCatalogColumn(g *adminGUI, x, y, w, h int) {
	p := &a.admin
	bottom := y + h
	segW := min(170, (w-6)/2)
	if g.chip("cat-items", x+w-segW, y, segW, 26, fmt.Sprintf("Items (%d)", len(p.itemsAll)), !p.catalogMobs) {
		p.catalogMobs, p.focus = false, nil
	}
	if g.chip("cat-mobs", x+w-2*segW-6, y, segW, 26, fmt.Sprintf("Monsters (%d)", len(p.mobsAll)), p.catalogMobs) {
		p.catalogMobs, p.focus = true, nil
	}
	a.adminCatalog()
	count := len(p.itemsView)
	if p.catalogMobs {
		count = len(p.mobsView)
	}
	g.text(fmt.Sprintf("%d results", count), x+4, y+6, admDim)
	y += 32

	// search and level range
	search := &p.itemSearch
	hint := "Search by name, or type and id (30 5)"
	if p.catalogMobs {
		search, hint = &p.mobSearch, "Search by name or monster id"
	}
	lvW := 54
	g.textR("Level", x+3*lvW+26, y+5, admDim)
	g.field(&p.lvMin, x, y, lvW, 24, "Min")
	g.field(&p.lvMax, x+lvW+6, y, lvW, 24, "Max")
	sx := x + 3*lvW + 34
	submitted := g.field(search, sx, y, x+w-sx, 24, hint)
	y += 30

	// category chips, wrapped right to left
	cats, cur := adminItemCats, &p.itemCat
	if p.catalogMobs {
		cats, cur = adminMobCats, &p.mobCat
	}
	cx := x + w
	for i, c := range cats {
		cw := a.font.Width(c) + 22
		if cx-cw < x {
			cx = x + w
			y += 30
		}
		cx -= cw
		if g.chip(fmt.Sprintf("chip-%v-%d", p.catalogMobs, i), cx, y, cw, 24, c, *cur == i) {
			*cur = i
		}
		cx -= 5
	}
	y += 32
	listH := bottom - y

	// keyboard: arrows move the selection while the search box is focused
	sel := &p.itemSel
	if p.catalogMobs {
		sel = &p.mobSel
	}
	if p.focus == search && p.fresh {
		for _, k := range g.in.Keys {
			switch k {
			case platform.KeyDown:
				*sel = min(count-1, *sel+1)
				p.scrollTo("catalog", *sel, listH)
			case platform.KeyUp:
				*sel = max(0, *sel-1)
				p.scrollTo("catalog", *sel, listH)
			}
		}
		if submitted && count > 0 && *sel < 0 {
			*sel = 0
		}
	}

	if p.catalogMobs {
		mobs := p.mobsView
		clicked, double := g.list("catalog", x, y, w, listH, len(mobs), p.mobSel, func(i, rx, ry, rw int) {
			m := mobs[i]
			cat := adminMobCat(m)
			c := admText
			if cat == 3 {
				c = admGlow
			} else if cat == 2 {
				c = [4]float32{1, .55, .45, 1}
			}
			g.text(g.fit(m.name, rw-250), rx+8, ry+5, c)
			g.textR("HP "+compactNumber(m.hp), rx+rw-8, ry+5, admDim)
			g.textR(fmt.Sprintf("Lv %d", m.level), rx+rw-90, ry+5, admDim)
			g.textR(strconv.Itoa(int(m.id)), rx+rw-160, ry+5, admDim)
		})
		if clicked >= 0 {
			p.mobSel = clicked
			if double {
				a.adminCommand("/mmake %d %d", mobs[clicked].id, min(100, max(1, atoi(p.mobQty.text))))
			}
		}
		return
	}
	items := p.itemsView
	clicked, double := g.list("catalog", x, y, w, listH, len(items), p.itemSel, func(i, rx, ry, rw int) {
		it := items[i]
		cat := adminItemCat(it)
		a.drawItemIcon(it, rx+4, ry+2, 20, [4]float32{1, 1, 1, 1})
		g.text(g.fit(it.Name, rw-240), rx+30, ry+5, admText)
		g.textR(fmt.Sprintf("%d-%d", it.Type, it.TypeID), rx+rw-8, ry+5, admDim)
		if it.MinLevel > 0 {
			g.textR(fmt.Sprintf("Lv %d", it.MinLevel), rx+rw-70, ry+5, admDim)
		}
		g.textR(adminItemCats[cat], rx+rw-130, ry+5, adminCatColor(cat))
	})
	if clicked >= 0 {
		p.itemSel = clicked
		if double {
			it := items[clicked]
			a.adminCommand("/getitem %d %d %d", it.Type, it.TypeID, max(1, atoi(p.itemQty.text)))
		}
	}
}

// ---------------------------------------------------------------- preview and actions

func (a *App) adminPreviewColumn(g *adminGUI, x, y, w, h, sw, sh int) {
	p := &a.admin
	bottom := y + h
	ph := min(340, max(180, h*46/100))
	a.adminPreviewFrame(g, x, y, w, ph)
	var item *sdata.Item
	var mob *adminMob
	if p.catalogMobs {
		if p.mobSel >= 0 && p.mobSel < len(p.mobsView) {
			mob = &p.mobsView[p.mobSel]
		}
	} else if p.itemSel >= 0 && p.itemSel < len(p.itemsView) {
		item = p.itemsView[p.itemSel]
	}
	switch {
	case item != nil:
		a.adminItemPreview(item, x, y, w, ph, sw, sh)
		g.center(g.fit(item.Name, w-12), x, y+6, w, admText)
		g.center(fmt.Sprintf("Type %d  ID %d  Lv %d  •  %s", item.Type, item.TypeID, item.MinLevel, adminItemCats[adminItemCat(item)]), x, y+ph-22, w, admDim)
	case mob != nil:
		a.adminMobPreview(g, mob, x, y, w, ph, sw, sh)
		g.center(g.fit(mob.name, w-12), x, y+6, w, admText)
		g.center(fmt.Sprintf("ID %d  Lv %d  HP %s", mob.id, mob.level, compactNumber(mob.hp)), x, y+ph-22, w, admDim)
	default:
		msg := "Select an item from the list"
		if p.catalogMobs {
			msg = "Select a monster from the list"
		}
		g.center(msg, x, y+ph/2-14, w, admDim)
		g.center("Double-click any row to spawn it instantly", x, y+ph/2+6, w, [4]float32{admDim[0], admDim[1], admDim[2], .7})
	}
	y += ph + 10

	half := (w - 6) / 2
	if p.catalogMobs {
		g.textR("Count", x+w, y+5, admText)
		g.field(&p.mobQty, x+w-half, y, half-60, 24, "1-100")
		g.field(&p.mobX, x, y, (half-6)/2, 24, "X")
		g.field(&p.mobZ, x+(half-6)/2+6, y, (half-6)/2, 24, "Z")
		y += 30
		bw := (w - 8) / 3
		qty := min(100, max(1, atoi(p.mobQty.text)))
		if g.button("mob-here", x+w-bw, y, bw, 30, "Spawn here") && mob != nil {
			a.adminCommand("/mmake %d %d", mob.id, qty)
		}
		if g.button("mob-at", x+bw+4, y, bw, 30, "At coordinates") && mob != nil && p.mobX.text != "" && p.mobZ.text != "" {
			a.adminCommand("/mmakeat %d %d %s %s", mob.id, qty, p.mobX.text, p.mobZ.text)
		}
		if g.button("mob-pos", x, y, bw, 30, "My position") {
			p.mobX.text, p.mobZ.text = strconv.Itoa(int(a.state.Self.X)), strconv.Itoa(int(a.state.Self.Z))
		}
		y += 38
	} else {
		g.text("Qty", x+w-half+2, y+5, admDim)
		g.field(&p.itemQty, x+w-half+38, y, half-38, 24, "1")
		g.field(&p.itemTarget, x, y, half, 24, "Player name")
		y += 30
		qty := max(1, atoi(p.itemQty.text))
		if g.button("give-me", x+w-half, y, half, 30, "Give to me") && item != nil {
			a.adminCommand("/getitem %d %d %d", item.Type, item.TypeID, qty)
		}
		target := strings.TrimSpace(p.itemTarget.text)
		label := "Send to player"
		if target != "" {
			label = "Send to " + target
		}
		if g.button("give-to", x, y, half, 30, label) && item != nil {
			if target == "" {
				p.focus = &p.itemTarget
			} else {
				a.adminCommand("/give %s %d %d %d", target, item.Type, item.TypeID, qty)
			}
		}
		y += 38
	}

	if bottom-y < 100 {
		return
	}
	g.header(fmt.Sprintf("My character  —  gold %s", groupDigits(int(a.state.Details.Money))), x, y, w)
	y += 26
	row := func(f *adminField, label, id string, run func(int)) {
		g.text(label, x+2, y+5, admDim)
		g.field(f, x+70, y, w-70-92, 24, "New value")
		if g.button(id, x+w-84, y-1, 84, 26, "Set") && f.text != "" {
			run(atoi(f.text))
		}
		y += 30
	}
	row(&p.myMoney, "Gold", "s-money", func(v int) { a.adminCommand("/set money %d", max(0, v)) })
	if bottom-y >= 26 {
		row(&p.myPoints, "Points", "s-points", func(v int) { a.adminCommand("/points %s %d", a.adminSelfName(), max(0, v)) })
	}
	if bottom-y >= 26 {
		row(&p.myLevel, "Level", "s-level", func(v int) { a.adminCommand("/set level %d", max(1, v)) })
	}
}

// adminFooter: broadcast, teleport and the latest results.
func (a *App) adminFooter(g *adminGUI, x, y, W int) {
	p := &a.admin
	ui.GXRect(a.sprites, a.white, x+16, y-3, W-32, 1, admDim)
	right := x + W - 16
	nw := W * 36 / 100
	send := g.field(&p.notice, right-nw, y+2, nw, 26, "Announcement to all players")
	if (g.button("s-notice", right-nw-96, y+2, 90, 26, "Send") || send) && strings.TrimSpace(p.notice.text) != "" {
		a.adminCommand("/notice %s", p.notice.text)
		p.notice.text = ""
	}
	lx := x + 16
	g.field(&p.tpX, lx, y+2, 70, 26, "X")
	g.field(&p.tpZ, lx+76, y+2, 70, 26, "Z")
	g.field(&p.tpMap, lx+152, y+2, 60, 26, "Map")
	if g.button("s-tp", lx+218, y+2, 96, 26, "Teleport") && p.tpX.text != "" && p.tpZ.text != "" {
		if p.tpMap.text != "" {
			a.adminCommand("/tp %s %s %s", p.tpX.text, p.tpZ.text, p.tpMap.text)
		} else {
			a.adminCommand("/tp %s %s", p.tpX.text, p.tpZ.text)
		}
	}
	if g.button("s-cmove", lx+320, y+2, 96, 26, "To map") && p.tpMap.text != "" {
		a.adminCommand("/cmove %s", p.tpMap.text)
	}
	if logs := a.state.AdminLog; len(logs) > 0 {
		a.font.Draw(a.sprites, logs[len(logs)-1], lx, y+38, admText, W-60)
	}
}

// ---------------------------------------------------------------- 3D

func (a *App) adminPreviewFrame(g *adminGUI, x, y, w, h int) {
	sp, solid := a.sprites, a.white
	ui.GXRect(sp, solid, x, y, w, h, [4]float32{.02, .018, .016, .92})
	ui.GXFrame(sp, solid, x, y, w, h, admLine)
	ui.GXFrame(sp, solid, x+2, y+2, w-4, h-4, [4]float32{admDim[0], admDim[1], admDim[2], .5})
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
		size := min(112, ph-80)
		a.drawItemIcon(p.previewIcon, x+(pw-size)/2, y+(ph-size)/2, size, [4]float32{1, 1, 1, 1})
	}
}

func (a *App) adminMobPreview(g *adminGUI, mob *adminMob, x, y, pw, ph, w, h int) {
	p := &a.admin
	key := fmt.Sprintf("m%d", mob.id)
	if p.previewKey != key {
		p.previewKey = key
		p.previewActor, p.previewVehicle, p.previewIcon = nil, nil, nil
		var err error
		if p.previewMob, err = a.buildWorldMonster(mob.id); err != nil {
			log.Printf("GM panel monster preview %d: %v", mob.id, err)
			p.previewMob = nil
		}
	}
	m := p.previewMob
	if m == nil {
		g.center("No model", x, y+ph/2-7, pw, admDim)
		return
	}
	if lo, hi, ok := m.PreviewBounds(); ok {
		a.adminDrawModel(lo, hi, x+4, y+26, pw-8, ph-52, w, h, func(world render.M4, s *render.Scene3D) {
			m.World = world
			m.Update(float32(a.frameDT))
			m.Draw(a.skinner, s)
		})
	}
}

// adminDrawModel frames a bind-pose box and draws a model turned by the panel yaw.
func (a *App) adminDrawModel(lo, hi render.V3, x, y, width, height, w, h int, draw func(render.M4, *render.Scene3D)) {
	if width <= 0 || height <= 0 {
		return
	}
	const fov = 34 * math.Pi / 180
	center := lo.Add(hi).Scale(.5)
	size := hi.Sub(lo)
	tanV := math.Tan(fov / 2)
	tanH := tanV * float64(width) / float64(height)
	length := float64(max(size[0], size[2]))
	distance := float32(math.Max(float64(size[1])/2/tanV, length*.5/tanH)+length/2) * .9
	if !(distance > .01) || math.IsInf(float64(distance), 0) {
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
