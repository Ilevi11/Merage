package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
)

// Admin console: the season and battle pass editor. Every change is a
// "/gxseason ..." GM command; the server saves it and sends the new season
// to every player, this console included.

type adminRewardDraft struct {
	gold, points adminField
	items        []gxprog.Item
	dirty        bool
}

type adminSeasonUI struct {
	sel, loaded                 int
	free, prem                  adminRewardDraft
	name, sub, tiers, xp, price adminField
	days, qty                   adminField
	confirmNew, confirmReset    float64
	status                      string
	statusAt                    float64
	seasonSeen                  int
	inited                      bool
}

func (st *adminSeasonUI) init() {
	if st.inited {
		return
	}
	st.inited, st.loaded = true, -1
	st.free.gold, st.free.points = adminField{numeric: true, limit: 10}, adminField{numeric: true, limit: 7}
	st.prem.gold, st.prem.points = adminField{numeric: true, limit: 10}, adminField{numeric: true, limit: 7}
	st.name, st.sub = adminField{limit: 48}, adminField{limit: 90}
	st.tiers, st.xp, st.price = adminField{numeric: true, limit: 3}, adminField{numeric: true, limit: 7}, adminField{numeric: true, limit: 7}
	st.days, st.qty = adminField{numeric: true, limit: 4}, adminField{numeric: true, limit: 3, text: "1"}
}

func (d *adminRewardDraft) load(r gxprog.Reward) {
	d.gold.text, d.points.text = strconv.Itoa(int(r.Money)), strconv.Itoa(int(r.Points))
	d.items = append([]gxprog.Item(nil), r.Items...)
	d.dirty = false
}

func (d *adminRewardDraft) reward() gxprog.Reward {
	g, _ := strconv.Atoi(strings.TrimSpace(d.gold.text))
	p, _ := strconv.Atoi(strings.TrimSpace(d.points.text))
	return gxprog.Reward{Money: uint32(max(g, 0)), Points: uint32(max(p, 0)), Items: d.items}
}

func (a *App) adminSeasonStatus(s string) {
	st := &a.admin.season
	st.status, st.statusAt = s, a.clock
}

func (a *App) adminSeasonEditor(g *adminGUI, x, y, W, H, sw, sh int) {
	p := &a.admin
	st := &p.season
	st.init()
	cfg := a.progress.cfg
	if !a.progress.haveCfg {
		g.center("Loading the season from the server...", x, y+H/2, W, admDim)
		if a.clock-a.progress.cfgAsked > 3 {
			a.progress.cfgAsked = a.clock
			a.progressCommand("/gxseason get")
		}
		return
	}
	if st.seasonSeen == 0 {
		st.seasonSeen = cfg.Season
		st.name.text, st.sub.text = cfg.Name, cfg.Subtitle
		st.tiers.text, st.xp.text, st.price.text = strconv.Itoa(cfg.TierCount()), strconv.Itoa(int(cfg.TierXP)), strconv.Itoa(int(cfg.PremiumCost))
	}
	gap := 14
	setW := 320
	listW := 250
	catW := max(380, W*28/100)
	edW := W - setW - listW - catW - 3*gap

	// ---------------------------------------------------------------- settings
	a.adminCard(x, y, setW, H)
	cx, cy, cw := x+14, y+12, setW-28
	a.kSpaced(0, fmt.Sprintf("SEASON %d", cfg.Season), cx, cy, admGlow)
	now := time.Now().Unix()
	end := "No end date"
	if cfg.EndsAt > 0 {
		end = "Ends " + time.Unix(cfg.EndsAt, 0).Format("2 Jan 2006 15:04")
		if cfg.Ended(now) {
			end = "Ended " + time.Unix(cfg.EndsAt, 0).Format("2 Jan 2006")
		} else {
			end += "  (" + fmtCountdown(cfg.EndsAt-now) + ")"
		}
	}
	g.textR(end, cx+cw, cy, admDim)
	cy += 26
	// Banner preview.
	bh := 130
	a.kRound(cx, cy, cw, bh, 8, admGlass2)
	if t := a.seasonBanner(cfg); t != nil {
		a.kImageCover(t, cx, cy, cw, bh, [4]float32{1, 1, 1, 1})
		a.kMaskCorners(cx, cy, cw, bh, 8, admGlass2, true, true)
	}
	a.kVGrad(cx, cy+bh/2, cw, bh/2, [4]float32{0, 0, 0, .8}, false)
	g.text(g.fit(cfg.Name, cw-16), cx+10, cy+bh-22, admText)
	cy += bh + 8
	half := (cw - 8) / 2
	if g.button("se-banner", cx, cy, half, 28, "Choose picture from PC...") {
		if path, ok := pickImageFile("Choose the season banner"); ok {
			if name, err := a.importBanner(path); err != nil {
				a.adminSeasonStatus("Banner: " + err.Error())
			} else {
				a.progressCommand("/gxseason banner " + name)
				a.adminSeasonStatus("Banner saved as " + name)
			}
		} else {
			a.adminSeasonStatus("No picture chosen. You can also copy PNG files to data/interface/gx/season.")
		}
	}
	if g.button("se-banner-def", cx+half+8, cy, half, 28, "Default picture") {
		a.progressCommand("/gxseason banner")
	}
	cy += 36
	// Existing banners.
	if files := a.bannerFiles(); len(files) > 1 {
		g.text("Saved pictures:", cx, cy+4, admDim)
		bx := cx + 110
		for i, f := range files {
			if i >= 4 || bx+48 > cx+cw {
				break
			}
			if t := a.bannerTexture(f); t != nil {
				a.kImageCover(t, bx, cy, 44, 24, [4]float32{1, 1, 1, 1})
				if f == cfg.Banner {
					a.kBorder(bx-1, cy-1, 46, 26, 3, admGlow)
				}
				if g.hit(bx, cy, 44, 24) && g.in.Clicked {
					a.progressCommand("/gxseason banner " + f)
				}
			}
			bx += 50
		}
		cy += 32
	}
	row := func(label string, f *adminField, id, cmd string) {
		g.text(label, cx, cy+5, admDim)
		fw := cw - 120 - 74
		g.field(f, cx+120, cy, fw, 26, "")
		if g.button(id, cx+cw-70, cy, 70, 26, "Apply") && strings.TrimSpace(f.text) != "" {
			a.progressCommand(fmt.Sprintf("/gxseason %s %s", cmd, strings.TrimSpace(f.text)))
		}
		cy += 34
	}
	row("Name", &st.name, "se-name", "name")
	row("Subtitle", &st.sub, "se-sub", "sub")
	row("Tiers (1-100)", &st.tiers, "se-tiers", "tiers")
	row("XP per tier", &st.xp, "se-xp", "xp")
	row("Premium price", &st.price, "se-price", "price")
	row("Ends in days", &st.days, "se-days", "days")
	g.text("Days 0 = the season never ends.", cx, cy, [4]float32{admDim[0], admDim[1], admDim[2], .7})
	cy += 26
	// Dangerous actions with confirmation.
	label := fmt.Sprintf("Start Season %d", cfg.Season+1)
	if a.clock-st.confirmNew < 4 {
		label = "Click again to confirm"
	}
	if g.button("se-new", cx, cy, half, 30, label) {
		if a.clock-st.confirmNew < 4 {
			a.progressCommand("/gxseason new")
			st.confirmNew = 0
			st.seasonSeen = 0
		} else {
			st.confirmNew = a.clock
		}
	}
	label = "Reset tiers to default"
	if a.clock-st.confirmReset < 4 {
		label = "Click again to confirm"
	}
	if g.button("se-reset", cx+half+8, cy, half, 30, label) {
		if a.clock-st.confirmReset < 4 {
			a.progressCommand("/gxseason default")
			st.confirmReset, st.loaded = 0, -1
		} else {
			st.confirmReset = a.clock
		}
	}
	cy += 40
	if st.status != "" && a.clock-st.statusAt < 8 {
		a.kWrapAdm(st.status, cx, cy, cw)
	}

	// ---------------------------------------------------------------- tiers
	lx := x + setW + gap
	a.adminCard(lx, y, listW, H)
	g.text(fmt.Sprintf("Tiers (%d)", cfg.TierCount()), lx+14, y+12, admText)
	st.sel = max(0, min(st.sel, cfg.TierCount()-1))
	clicked, _ := g.list("se-tiers", lx+8, y+38, listW-16, H-46, cfg.TierCount(), st.sel, func(i, rx, ry, rw int) {
		t := cfg.Tiers[i]
		g.text(fmt.Sprintf("Tier %d", i+1), rx+8, ry+5, admText)
		summary := tierSummary(t.Free) + "  |  " + tierSummary(t.Premium)
		g.textR(g.fit(summary, rw-80), rx+rw-8, ry+5, admDim)
	})
	if clicked >= 0 {
		st.sel = clicked
	}
	if st.loaded != st.sel || (!st.free.dirty && !st.prem.dirty) {
		if st.sel < cfg.TierCount() {
			st.free.load(cfg.Tiers[st.sel].Free)
			st.prem.load(cfg.Tiers[st.sel].Premium)
		}
		st.loaded = st.sel
	}

	// ---------------------------------------------------------------- tier editor
	ex := lx + listW + gap
	a.adminCard(ex, y, edW, H)
	t := st.sel + 1
	a.kText(2, fmt.Sprintf("Tier %d", t), ex+16, y+12, admText)
	if g.button("se-prev", ex+edW-150, y+12, 64, 26, "< Prev") && st.sel > 0 {
		st.sel--
	}
	if g.button("se-next", ex+edW-80, y+12, 64, 26, "Next >") && st.sel < cfg.TierCount()-1 {
		st.sel++
	}
	panelH := (H - 70 - gap) / 2
	item := a.adminSelectedItem()
	for k, d := range []*adminRewardDraft{&st.free, &st.prem} {
		premium := k == 1
		py := y + 56 + k*(panelH+gap)
		px, pw := ex+12, edW-24
		bg := [4]float32{.04, .045, .06, 1}
		accent := [4]float32{.45, .66, 1, 1}
		title := "FREE REWARD"
		if premium {
			bg, accent, title = [4]float32{.07, .055, .025, 1}, admGlow, "PREMIUM REWARD"
		}
		a.kRound(px, py, pw, panelH, 8, bg)
		a.kBorder(px, py, pw, panelH, 8, withAlpha(accent, .45))
		a.kSpaced(0, title, px+14, py+12, accent)
		tag := "track"
		if premium {
			tag = "p"
		} else {
			tag = "f"
		}
		// Gold and points.
		fy := py + 36
		g.text("Gold", px+14, fy+5, admDim)
		if g.field(&d.gold, px+64, fy, 130, 26, "0") {
			d.dirty = true
		}
		g.text("Points", px+210, fy+5, admDim)
		if g.field(&d.points, px+266, fy, 100, 26, "0") {
			d.dirty = true
		}
		if p.focus == &d.gold || p.focus == &d.points {
			d.dirty = true
		}
		// Items.
		iy := fy + 38
		for i := 0; i < len(d.items); i++ {
			it := d.items[i]
			rx := px + 14
			a.kRound(rx, iy, pw-28, 34, 6, admGlass2)
			a.drawChatItem(it.Type, it.ID, rx+4, iy+3, 28, 1)
			g.text(g.fit(fmt.Sprintf("%s  x%d   (%d-%d)", a.rewardItemName(it), it.Count, it.Type, it.ID), pw-140), rx+40, iy+10, admText)
			if g.button(fmt.Sprintf("se-rm%s%d", tag, i), rx+pw-28-70, iy+5, 64, 24, "Remove") {
				d.items = append(d.items[:i], d.items[i+1:]...)
				d.dirty = true
				i--
			}
			iy += 38
		}
		if len(d.items) == 0 {
			g.text("No items. Select an item in the catalog and add it here.", px+14, iy+4, admDim)
			iy += 26
		}
		// Actions.
		ay := py + panelH - 40
		addLabel := "Add selected item"
		if item != nil {
			addLabel = "Add " + g.fit(item.Name, 160)
		}
		addW := (pw - 28) * 45 / 100
		if g.button("se-add"+tag, px+14, ay, addW, 28, addLabel) && item != nil && len(d.items) < 4 {
			n, _ := strconv.Atoi(st.qty.text)
			d.items = append(d.items, gxprog.Item{Type: item.Type, ID: item.TypeID, Count: min(max(n, 1), 255)})
			d.dirty = true
		}
		g.text("Qty", px+24+addW, ay+6, admDim)
		g.field(&st.qty, px+54+addW, ay+1, 46, 26, "1")
		saveW := pw - 28 - addW - 100
		saveLabel := "Save"
		if d.dirty {
			saveLabel = "Save changes"
		}
		if g.button("se-save"+tag, px+pw-14-saveW, ay, saveW, 28, saveLabel) {
			r := d.reward()
			cmd := fmt.Sprintf("/gxseason tier %d %s %d %d %s", t, tag, r.Money, r.Points, gxprog.FormatItems(r.Items))
			if len(cmd) > 120 {
				a.adminSeasonStatus("Too many items for one tier; remove one.")
			} else {
				a.progressCommand(cmd)
				d.dirty = false
				a.adminSeasonStatus(fmt.Sprintf("Tier %d %s reward saved.", t, map[bool]string{false: "free", true: "premium"}[premium]))
			}
		}
		g.textR(g.fit("Preview: "+d.reward().Text(a.rewardItemName), pw-28), px+pw-14, py+12, admDim)
	}

	// ---------------------------------------------------------------- catalog
	kx := ex + edW + gap
	p.catalogMobs = false
	a.adminCatalogColumn(g, kx, y, catW, H)
}

func tierSummary(r gxprog.Reward) string {
	switch {
	case len(r.Items) > 0:
		return fmt.Sprintf("%d item", len(r.Items))
	case r.Points > 0:
		return fmt.Sprintf("%d pts", r.Points)
	case r.Money > 0:
		return compactGold(r.Money)
	}
	return "-"
}

// adminSelectedItem returns the item selected in the catalog.
func (a *App) adminSelectedItem() *sdata.Item {
	p := &a.admin
	if p.catalogMobs || p.itemSel < 0 || p.itemSel >= len(p.itemsView) {
		return nil
	}
	return p.itemsView[p.itemSel]
}

// adminCard draws a console panel.
func (a *App) adminCard(x, y, w, h int) {
	a.kRound(x, y, w, h, 10, [4]float32{.034, .035, .042, 1})
	a.kBorder(x, y, w, h, 10, admLine)
}

func (a *App) kWrapAdm(text string, x, y, w int) {
	a.kWrap(0, text, x, y, w, 3, admGlow)
}
