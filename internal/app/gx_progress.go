package app

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX progress window (J): the season battle pass, daily missions,
// achievements with their titles and the monster log (mastery of 50, 100,
// 200 ... kills of each monster). The server owns every rule and reward; it
// answers "/gxp" with "GXP|" GM replies that never reach the chat. Rewards
// and big moments show as toasts at the top of the screen, and a kill streak
// shows its counter under them.

const (
	progressTitleH = 34
	progressHeadH  = 78
	progressTabsH  = 34
	progressMinW   = 660
	progressMinH   = 560
	progressPoll   = 3
)

var progressTabs = []string{"الباتل باس", "المهام اليومية", "الإنجازات والألقاب", "سجل الوحوش", "لوحة الصدارة"}

var progressRankTabs = []string{"خبرة الموسم", "قتل الوحوش", "قتل اللاعبين", "أطول سلسلة"}

type progressRank struct {
	name               string
	level, job, family int
	value              int
}

type progressMob struct {
	id    uint16
	kills uint32
	name  string
	level int
}

type progressToast struct {
	text string
	news bool
	at   float64
}

type progressWindow struct {
	ui       adminPanel // widget state shared with the GM dashboard widgets
	open     bool
	anim     float32
	tab      int
	snap     gxprog.Snapshot
	have     bool
	mobs     []progressMob
	nextPoll float64
	nextMobs float64
	achSel   int
	titles   map[uint32]int // other players' titles on this map
	rankCat  int
	ranks    []progressRank
	ranksCat int
	nextTop  float64
	toasts   []progressToast
	streak   float32 // shown streak HUD alpha
}

func (a *App) progressCommand(text string) { a.adminCommand("%s", text) }

func (a *App) toggleProgress() {
	p := &a.progress
	p.open = !p.open
	if p.open {
		p.anim, p.nextPoll, p.nextMobs = 0, 0, 0
		if p.ui.scrolls == nil {
			p.ui.scrolls = map[string]*adminScroll{}
			p.ui.w, p.ui.h = 800, 640
			p.achSel = -1
		}
	}
	p.ui.dragging, p.ui.resizing, p.ui.pressed = false, false, ""
}

func (p *progressWindow) place(w, h int) {
	u := &p.ui
	u.w = max(min(u.w, w-8), min(progressMinW, w-8))
	u.h = max(min(u.h, h-8), min(progressMinH, h-8))
	if !u.placed {
		u.x, u.y, u.placed = (w-u.w)/2, max(4, (h-u.h)/2), true
	}
	u.x = max(0, min(u.x, w-u.w))
	u.y = max(0, min(u.y, h-u.h))
}

func (p *progressWindow) contains(x, y int) bool {
	u := &p.ui
	return p.open && x >= u.x && x < u.x+u.w && y >= u.y && y < u.y+u.h
}

// progressInput gives the window its own pointer and Escape.
func (a *App) progressInput(in *platform.Input, w, h int) *platform.Input {
	p := &a.progress
	if a.state == nil {
		p.open = false
		return in
	}
	if !p.open {
		return in
	}
	p.ui.frame, p.ui.fresh = *in, true
	p.place(w, h)
	out := *in
	if in.HasKey(platform.KeyEscape) && a.admin.focus == nil && !a.chatOpen {
		p.open = false
		out.Keys = slices.DeleteFunc(slices.Clone(in.Keys), func(k platform.Key) bool { return k == platform.KeyEscape })
		return &out
	}
	busy := p.ui.dragging || p.ui.resizing || p.ui.pressed != "" || p.ui.anyScrollDrag()
	if p.contains(in.MouseX, in.MouseY) || busy {
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		out.RightPressed, out.RightDown, out.MiddlePressed = false, false, false
		out.Wheel = 0
	}
	return &out
}

// progressConsume reads the "GXP|" records the server sent.
func (a *App) progressConsume() {
	p := &a.progress
	if a.state == nil || len(a.state.ProgressReplies) == 0 {
		return
	}
	for _, msg := range a.state.ProgressReplies {
		parts := strings.SplitN(msg, "|", 3)
		if len(parts) < 3 {
			continue
		}
		switch parts[1] {
		case "s":
			if s, ok := gxprog.DecodeSnapshot(parts[2]); ok {
				p.snap, p.have = s, true
			}
		case "m":
			p.mobs = p.mobs[:0]
			for _, rec := range strings.Split(parts[2], ";") {
				f := strings.Split(rec, "~")
				if len(f) != 2 {
					continue
				}
				id, _ := strconv.Atoi(f[0])
				n, _ := strconv.Atoi(f[1])
				m := progressMob{id: uint16(id), kills: uint32(n), name: "#" + f[0]}
				if a.assets != nil {
					if d, err := a.assets.MonsterDefinition(uint16(id)); err == nil && strings.TrimSpace(d.Name) != "" {
						m.name, m.level = d.Name, int(d.Level)
					}
				}
				p.mobs = append(p.mobs, m)
			}
			slices.SortFunc(p.mobs, func(x, y progressMob) int { return int(y.kills) - int(x.kills) })
		case "top":
			cat, rows, ok := strings.Cut(parts[2], "|")
			if !ok {
				continue
			}
			p.ranksCat, _ = strconv.Atoi(cat)
			p.ranks = p.ranks[:0]
			for _, rec := range strings.Split(rows, ";") {
				f := strings.Split(rec, "~")
				if len(f) != 5 {
					continue
				}
				n := atoiAll(f[1:])
				p.ranks = append(p.ranks, progressRank{f[0], n[0], n[1], n[2], n[3]})
			}
		case "toast", "news":
			p.toasts = append(p.toasts, progressToast{text: parts[2], news: parts[1] == "news", at: a.clock})
			if len(p.toasts) > 6 {
				p.toasts = p.toasts[len(p.toasts)-6:]
			}
		case "tl":
			p.titles = map[uint32]int{}
			for _, rec := range strings.Split(parts[2], ";") {
				if f := strings.Split(rec, "~"); len(f) == 2 {
					id, _ := strconv.Atoi(f[0])
					t, _ := strconv.Atoi(f[1])
					p.titles[uint32(id)] = t
				}
			}
		case "t":
			if f := strings.Split(parts[2], "~"); len(f) == 2 {
				id, _ := strconv.Atoi(f[0])
				t, _ := strconv.Atoi(f[1])
				if p.titles == nil {
					p.titles = map[uint32]int{}
				}
				if t == 0 {
					delete(p.titles, uint32(id))
				} else {
					p.titles[uint32(id)] = t
				}
			}
		}
	}
	a.state.ProgressReplies = a.state.ProgressReplies[:0]
}

// playerTitle returns the progression title shown over a player's name.
func (a *App) playerTitle(id uint32) string {
	if a.state != nil && id == a.state.SelfID {
		return gxprog.TitleName(a.progress.snap.Title)
	}
	return gxprog.TitleName(a.progress.titles[id])
}

var progressTitleColor = [4]float32{1, .78, .36, 1}

// ---------------------------------------------------------------- HUD

// drawProgressHUD draws the toasts and the kill streak counter, and the
// window when it is open.
func (a *App) drawProgressHUD(w, h int) {
	if a.state == nil || a.white == nil || a.font == nil {
		return
	}
	a.progressConsume()
	p := &a.progress
	sp, solid := a.sprites, a.white
	const life = 5.0
	y := 86
	shown := 0
	for i := len(p.toasts) - 1; i >= 0 && shown < 3; i-- {
		t := p.toasts[i]
		age := a.clock - t.at
		if age > life {
			continue
		}
		alpha := float32(1)
		if age < .25 {
			alpha = float32(age / .25)
		} else if age > life-.8 {
			alpha = float32((life - age) / .8)
		}
		text := t.text
		for a.font.Width(text) > w-120 && len([]rune(text)) > 4 {
			text = string([]rune(text)[:len([]rune(text))-1])
		}
		tw := a.font.Width(text) + 44
		x := (w - tw) / 2
		bg := ui.GXGlass
		bg[3] *= alpha
		ui.GXRect(sp, solid, x+3, y+4, tw, 30, [4]float32{0, 0, 0, .35 * alpha})
		ui.GXRect(sp, solid, x, y, tw, 30, bg)
		line := ui.GXGlow
		if t.news {
			line = [4]float32{.55, .8, 1, 1}
		}
		line[3] *= alpha
		ui.GXFrame(sp, solid, x, y, tw, 30, line)
		ui.GXRect(sp, solid, x+tw/2-30, y+29, 60, 2, line)
		c := ui.GXText
		c[3] *= alpha
		a.font.Draw(sp, text, x+22, y+8, c, 0)
		y += 36
		shown++
	}
	// Kill streak counter.
	want := float32(0)
	if p.have && p.snap.Streak >= 5 {
		want = 1
	}
	p.streak += (want - p.streak) * min(1, float32(a.frameDT)*6)
	if p.streak > .02 && p.snap.Streak > 0 {
		text := fmt.Sprintf("سلسلة قتل ×%d", p.snap.Streak)
		if b := gxprog.StreakBonus(p.snap.Streak); b > 0 {
			text += fmt.Sprintf("   +%d%% خبرة باس", b)
		}
		tw := a.font.Width(text) + 30
		x := (w - tw) / 2
		bg := [4]float32{.25, .08, .04, .78 * p.streak}
		ui.GXRect(sp, solid, x, y+2, tw, 24, bg)
		fr := ui.GXGlow
		fr[3] *= p.streak
		ui.GXFrame(sp, solid, x, y+2, tw, 24, fr)
		c := [4]float32{1, .86, .5, p.streak}
		a.font.Draw(sp, text, x+15, y+7, c, 0)
	}
	a.drawProgressWindow(w, h)
}

// ---------------------------------------------------------------- window

func (a *App) drawProgressWindow(w, h int) {
	p := &a.progress
	if !p.open || p.ui.scrolls == nil {
		return
	}
	u := &p.ui
	in := u.frame
	if !u.fresh {
		in = platform.Input{MouseX: u.frame.MouseX, MouseY: u.frame.MouseY, MouseDown: u.frame.MouseDown}
	}
	if a.clock >= p.nextPoll {
		p.nextPoll = a.clock + progressPoll
		a.progressCommand("/gxp sync")
	}
	if p.tab == 3 && a.clock >= p.nextMobs {
		p.nextMobs = a.clock + 6
		a.progressCommand("/gxp mobs")
	}
	if p.tab == 4 && a.clock >= p.nextTop {
		p.nextTop = a.clock + 10
		a.progressCommand(fmt.Sprintf("/gxp top %d", p.rankCat))
	}
	p.place(w, h)
	p.anim = min(1, p.anim+float32(a.frameDT)*7)
	ease := 1 - (1-p.anim)*(1-p.anim)
	g := &adminGUI{a: a, p: u, in: &in}
	sp, solid := a.sprites, a.white
	x, y := u.x, u.y+int((1-ease)*18)
	W, H := u.w, u.h

	ui.GXRect(sp, solid, x+6, y+7, W, H, [4]float32{0, 0, 0, .45 * ease})
	ui.GXRect(sp, solid, x, y, W, H, ui.GXGlass)
	ui.GXFrame(sp, solid, x, y, W, H, ui.GXLine)
	ui.GXFrame(sp, solid, x+3, y+3, W-6, H-6, [4]float32{ui.GXDim[0], ui.GXDim[1], ui.GXDim[2], .7})
	ui.GXRect(sp, solid, x+4, y+4, W-8, progressTitleH-6, ui.GXGlass2)
	ui.GXRect(sp, solid, x+16, y+progressTitleH, W-32, 1, ui.GXLine)
	ui.GXRect(sp, solid, x+W/2-50, y+progressTitleH-1, 100, 3, ui.GXGlow)
	g.center("التقدم والموسم", x, y+(progressTitleH-14)/2, W, ui.GXText)
	g.text("J", x+16, y+(progressTitleH-14)/2, ui.GXDim)
	if g.button("p-close", x+W-30, y+7, 22, 22, "x") {
		p.open = false
	}
	if in.Pressed && g.hit(x, y, W-40, progressTitleH) {
		u.dragging, u.dragDX, u.dragDY = true, in.MouseX-u.x, in.MouseY-u.y
	}
	if u.dragging {
		if in.MouseDown {
			u.x, u.y = in.MouseX-u.dragDX, in.MouseY-u.dragDY
			p.place(w, h)
		} else {
			u.dragging = false
		}
	}
	gx, gy := x+W-adminGripSz-3, y+H-adminGripSz-3
	if in.Pressed && g.hit(gx, gy, adminGripSz+3, adminGripSz+3) {
		u.resizing, u.dragDX, u.dragDY = true, in.MouseX-W, in.MouseY-H
	}
	if u.resizing {
		if in.MouseDown {
			u.w, u.h = max(progressMinW, in.MouseX-u.dragDX), max(progressMinH, in.MouseY-u.dragDY)
			p.place(w, h)
		} else {
			u.resizing = false
		}
	}

	if !p.have {
		g.center("جاري التحميل...", x, y+H/2, W, ui.GXDim)
	} else {
		a.progressHeader(g, x+14, y+progressTitleH+8, W-28)
		ty := y + progressTitleH + progressHeadH + 10
		tx := x + W - 14
		for i, t := range progressTabs {
			bw := a.font.Width(t) + 30
			tx -= bw
			if g.chip(fmt.Sprintf("p-tab%d", i), tx, ty, bw, 26, t, p.tab == i) {
				p.tab = i
				p.nextMobs, p.nextTop = 0, 0
			}
			tx -= 6
		}
		top := ty + progressTabsH
		cx, cw, ch := x+14, W-28, y+H-14-top
		switch p.tab {
		case 0:
			a.progressPassTab(g, cx, top, cw, ch)
		case 1:
			a.progressDailyTab(g, cx, top, cw, ch)
		case 2:
			a.progressAchievementsTab(g, cx, top, cw, ch)
		case 3:
			a.progressMobsTab(g, cx, top, cw, ch)
		case 4:
			a.progressRanksTab(g, cx, top, cw, ch)
		}
	}
	for i := 0; i < 3; i++ {
		ui.GXRect(sp, solid, gx+adminGripSz-4-i*5, gy+adminGripSz-1, 3, 2, ui.GXLine)
		ui.GXRect(sp, solid, gx+adminGripSz-1, gy+adminGripSz-4-i*5, 2, 3, ui.GXLine)
	}
	if !in.MouseDown {
		u.pressed = ""
	}
	u.fresh = false
}

// bar draws a progress bar filled to frac.
func (g *adminGUI) bar(x, y, w, h int, frac float32, c [4]float32) {
	sp, solid := g.a.sprites, g.a.white
	ui.GXRect(sp, solid, x, y, w, h, [4]float32{.04, .035, .03, .95})
	frac = max(0, min(1, frac))
	if fw := int(float32(w-2) * frac); fw > 0 {
		// Filled from the right, the Arabic reading direction.
		ui.GXRect(sp, solid, x+w-1-fw, y+1, fw, h-2, c)
		ui.GXRect(sp, solid, x+w-1-fw, y+1, fw, 1, [4]float32{1, .95, .8, .35})
	}
	ui.GXFrame(sp, solid, x, y, w, h, ui.GXDim)
}

func (a *App) progressHeader(g *adminGUI, x, y, W int) {
	s := a.progress.snap
	tier := gxprog.TierOf(s.XP)
	g.textR(gxprog.SeasonName, x+W, y, ui.GXGlow)
	tierText := fmt.Sprintf("المستوى %d / %d", tier, gxprog.Tiers)
	g.text(tierText, x, y, ui.GXText)
	frac := float32(1)
	xpText := "وصلت لآخر مستوى بالموسم!"
	if tier < gxprog.Tiers {
		into := s.XP - uint32(tier*gxprog.TierXP)
		frac = float32(into) / gxprog.TierXP
		xpText = fmt.Sprintf("%s / %s خبرة للمستوى %d", gxprog.Group(int(into)), gxprog.Group(gxprog.TierXP), tier+1)
	}
	g.bar(x, y+22, W, 16, frac, [4]float32{.86, .62, .25, 1})
	g.center(xpText, x, y+23, W, ui.GXText)
	ly := y + 46
	if s.Premium {
		g.text("الباتل باس المميز مفعّل", x, ly+5, [4]float32{1, .82, .4, 1})
	} else if g.button("p-premium", x, ly, 230, 26, fmt.Sprintf("فعّل الباتل باس المميز (%s نقطة)", gxprog.Group(gxprog.PremiumCost))) {
		a.progressCommand("/gxp premium")
	}
	info := fmt.Sprintf("أفضل سلسلة: %d", s.BestStreak)
	if s.Streak > 0 {
		info = fmt.Sprintf("سلسلة القتل الحالية: %d (+%d%%)   •   ", s.Streak, gxprog.StreakBonus(s.Streak)) + info
	}
	if s.Peak {
		info = "ساعة الذروة الحين: خبرة الباس ×2   •   " + info
	} else {
		info = fmt.Sprintf("ساعة الذروة %d:00 - %d:00 (×2)   •   ", gxprog.PeakHour, gxprog.PeakHour+1) + info
	}
	g.textR(g.fit(info, W-250), x+W, ly+5, ui.GXDim)
}

func (a *App) progressPassTab(g *adminGUI, x, y, W, H int) {
	s := a.progress.snap
	tier := gxprog.TierOf(s.XP)
	colW := (W - 110) / 2
	g.textR("المستوى", x+W-8, y, ui.GXDim)
	g.textR("المسار المجاني", x+W-110, y, ui.GXDim)
	g.textR("المسار المميز", x+W-110-colW, y, [4]float32{1, .82, .4, 1})
	sel := tier // highlight the next tier to reach
	if sel >= gxprog.Tiers {
		sel = -1
	}
	g.list("p-pass", x, y+22, W, H-22, gxprog.Tiers, sel, func(i, rx, ry, rw int) {
		t := i + 1
		reached := t <= tier
		c := ui.GXText
		if !reached {
			c = [4]float32{ui.GXText[0], ui.GXText[1], ui.GXText[2], .62}
		}
		label := fmt.Sprintf("%d", t)
		if reached {
			label = "تم  " + label
		}
		g.textR(label, rx+rw-8, ry+5, c)
		g.textR(g.fit(gxprog.FreeReward(t).Text(), colW-12), rx+rw-102, ry+5, c)
		pc := [4]float32{1, .82, .4, c[3]}
		if !s.Premium {
			pc = [4]float32{.6, .55, .45, .6}
		}
		g.textR(g.fit(gxprog.PremiumReward(t).Text(), colW-12), rx+rw-102-colW, ry+5, pc)
	})
}

func (a *App) progressDailyTab(g *adminGUI, x, y, W, H int) {
	s := a.progress.snap
	level := uint16(0)
	if slot, ok := a.selfSlot(); ok {
		level = slot.Level
	}
	row := func(cy int, name string, have, target uint32, done bool, reward string, reroll int) {
		sp, solid := a.sprites, a.white
		ui.GXRect(sp, solid, x, cy, W, 44, [4]float32{.03, .028, .025, .85})
		frame := ui.GXDim
		if done {
			frame = ui.GXGlow
		}
		ui.GXFrame(sp, solid, x, cy, W, 44, frame)
		g.textR(name, x+W-12, cy+6, ui.GXText)
		state := fmt.Sprintf("%s / %s", gxprog.Group(int(have)), gxprog.Group(int(target)))
		if done {
			state = "تمت  " + state
		}
		g.text(state, x+12, cy+6, ui.GXGlow)
		g.bar(x+W/2, cy+28, W/2-12, 8, float32(have)/float32(max(target, 1)), [4]float32{.4, .75, .35, 1})
		g.text(g.fit("الجائزة: "+reward, W/2-30), x+12, cy+25, ui.GXDim)
		if reroll >= 0 && !done && !s.Rerolled {
			label := "غيّر المهمة (" + gxprog.Group(int(gxprog.RerollCost(level))) + " ذهب)"
			bw := a.font.Width(label) + 20
			if g.button(fmt.Sprintf("p-reroll%d", reroll), x+W/2-bw-8, cy+4, bw, 18, label) {
				a.progressCommand(fmt.Sprintf("/gxp reroll %d", reroll))
			}
		}
	}
	g.textR("المهام اليومية  (تتجدد كل يوم 12 بالليل)", x+W, y, ui.GXGlow)
	cy := y + 22
	for i := 0; i < 3; i++ {
		def, ok := gxprog.DailyDefOf(s.Daily[i])
		if !ok {
			continue
		}
		row(cy, def.Name, s.DailyHave[i], def.Target, s.DailyDone[i], gxprog.DailyReward(level).Text(), i)
		cy += 48
	}
	bonus := "مكافأة إنهاء الثلاث: " + gxprog.DailyAllReward.Text()
	c := ui.GXDim
	if s.DailyBonus {
		bonus, c = "أخذت مكافأة اليوم الكاملة. ترجع لك مهام جديدة بكرة!", ui.GXGlow
	}
	g.textR(bonus, x+W, cy, c)
	cy += 28
	g.textR("المهام الأسبوعية  (تتجدد كل يوم اثنين)", x+W, cy, ui.GXGlow)
	cy += 22
	for i, def := range gxprog.Weeklies {
		row(cy, def.Name, s.WeeklyHave[i], def.Target, s.WeeklyDone[i], gxprog.WeeklyReward.Text(), -1)
		cy += 48
	}
	g.textR("مكافأة إنهاء الأسبوع: "+gxprog.WeeklyAllReward.Text(), x+W, cy, ui.GXDim)
}

func (a *App) progressAchievementsTab(g *adminGUI, x, y, W, H int) {
	p := &a.progress
	s := p.snap
	g.textR(fmt.Sprintf("لقبك الحالي: %s", orDash(gxprog.TitleName(s.Title))), x+W, y, ui.GXGlow)
	listH := H - 64
	n := len(gxprog.Achievements)
	clicked, _ := g.list("p-ach", x, y+24, W, listH, n, p.achSel, func(i, rx, ry, rw int) {
		ach := gxprog.Achievements[i]
		done := s.Achieved&(uint64(1)<<uint(i)) != 0
		have := min(s.StatValue(ach.Stat), ach.Target)
		c := ui.GXText
		mark := fmt.Sprintf("%s / %s", gxprog.Group(int(have)), gxprog.Group(int(ach.Target)))
		if done {
			mark = "تم"
			c = [4]float32{1, .84, .45, 1}
		}
		g.textR(g.fit(ach.Name, rw/2), rx+rw-8, ry+5, c)
		g.text(mark, rx+8, ry+5, c)
		g.text(g.fit(gxprog.AchievementReward(i).Text(), rw/2-120), rx+90, ry+5, ui.GXDim)
	})
	if clicked >= 0 {
		p.achSel = clicked
	}
	by := y + 24 + listH + 10
	if p.achSel >= 0 && p.achSel < n {
		ach := gxprog.Achievements[p.achSel]
		done := s.Achieved&(uint64(1)<<uint(p.achSel)) != 0
		switch {
		case !done:
			g.textR("اللقب «"+ach.Title+"» ينفتح لما تكمل هالإنجاز", x+W, by+6, ui.GXDim)
		case s.Title == p.achSel+1:
			g.textR("هذا لقبك الحالي", x+W, by+6, ui.GXGlow)
		default:
			if g.button("p-title", x+W-200, by, 200, 28, "اختر لقب «"+ach.Title+"»") {
				a.progressCommand(fmt.Sprintf("/gxp title %d", p.achSel+1))
			}
		}
	} else {
		g.textR("اختر إنجاز من القائمة عشان تختار لقبه", x+W, by+6, ui.GXDim)
	}
	if s.Title > 0 && g.button("p-notitle", x, by, 130, 28, "شيل اللقب") {
		a.progressCommand("/gxp title 0")
	}
}

func (a *App) progressMobsTab(g *adminGUI, x, y, W, H int) {
	p := &a.progress
	ms := make([]string, len(gxprog.Milestones))
	for i, m := range gxprog.Milestones {
		ms[i] = gxprog.Group(int(m))
	}
	g.textR("كل وحش له عداد: جوائز عند "+strings.Join(ms, " / ")+" قتلة، وكل مرحلة تزيد ضررك عليه 2%.", x+W, y, ui.GXDim)
	g.textR(fmt.Sprintf("وحوش وصلت أول مرحلة: %d   •   وحوش أتقنتها (1,000+): %d", p.snap.Bestiary, p.snap.Mastered), x+W, y+20, ui.GXGlow)
	g.list("p-mobs", x, y+44, W, H-44, len(p.mobs), -1, func(i, rx, ry, rw int) {
		m := p.mobs[i]
		name := m.name
		if m.level > 0 {
			name = fmt.Sprintf("%s (Lv %d)", m.name, m.level)
		}
		g.textR(g.fit(name, rw/2-20), rx+rw-8, ry+5, ui.GXText)
		next := gxprog.NextMilestone(m.kills)
		status := "أتقنت كل المراحل"
		frac := float32(1)
		if next > 0 {
			prev := uint32(0)
			if k := gxprog.MilestoneIndex(m.kills); k > 0 {
				prev = gxprog.Milestones[k-1]
			}
			frac = float32(m.kills-prev) / float32(next-prev)
			status = fmt.Sprintf("المرحلة الجاية %s (باقي %s)", gxprog.Group(int(next)), gxprog.Group(int(next-m.kills)))
		}
		g.text(gxprog.Group(int(m.kills)), rx+8, ry+5, ui.GXGlow)
		g.bar(rx+70, ry+8, 90, 8, frac, [4]float32{.86, .62, .25, 1})
		if b := gxprog.MasteryDamage(m.kills); b > 0 {
			status = fmt.Sprintf("+%d%% ضرر  •  ", b) + status
		}
		g.text(g.fit(status, rw/2-190), rx+172, ry+5, ui.GXDim)
	})
}

func orDash(s string) string {
	if s == "" {
		return "بدون"
	}
	return s
}

func (a *App) progressRanksTab(g *adminGUI, x, y, W, H int) {
	p := &a.progress
	bx := x + W
	for i, t := range progressRankTabs {
		bw := a.font.Width(t) + 26
		bx -= bw
		if g.chip(fmt.Sprintf("p-rank%d", i), bx, y, bw, 24, t, p.rankCat == i) {
			p.rankCat, p.nextTop = i, 0
		}
		bx -= 6
	}
	g.text("تتحدث كل 10 ثواني", x, y+5, ui.GXDim)
	rows := p.ranks
	if p.ranksCat != p.rankCat {
		rows = nil
	}
	self := a.adminSelfName()
	sel := -1
	for i, r := range rows {
		if r.name == self {
			sel = i
		}
	}
	g.list("p-ranks", x, y+34, W, H-34, len(rows), sel, func(i, rx, ry, rw int) {
		r := rows[i]
		c := ui.GXText
		switch i {
		case 0:
			c = [4]float32{1, .84, .3, 1}
		case 1:
			c = [4]float32{.85, .88, .95, 1}
		case 2:
			c = [4]float32{.9, .6, .35, 1}
		}
		g.textR(fmt.Sprintf("%d", i+1), rx+rw-8, ry+5, c)
		faction := [4]float32{.55, .8, 1, 1}
		if r.family >= 2 {
			faction = [4]float32{1, .45, .4, 1}
		}
		g.textR(g.fit(r.name, rw/3), rx+rw-44, ry+5, faction)
		class := ""
		if r.job >= 0 && r.job < len(adminClassNames) {
			class = adminClassNames[r.job]
		}
		g.textR(fmt.Sprintf("Lv %d  %s", r.level, class), rx+rw-44-rw/3-10, ry+5, ui.GXDim)
		value := gxprog.Group(r.value)
		if p.rankCat == 0 {
			value = fmt.Sprintf("المستوى %d  (%s)", gxprog.TierOf(uint32(r.value)), gxprog.Group(r.value))
		}
		g.text(value, rx+8, ry+5, c)
	})
}
