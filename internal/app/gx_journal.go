package app

import (
	"fmt"
	"math"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
)

// GX Journal window (J): achievements and titles, the bestiary (monster
// mastery) and the leaderboards.

const (
	journalMinW = 860
	journalMinH = 580
)

type journalUI struct {
	tab                 int
	poll, mobsAt, topAt float64
	filter              int // achievement category (0: all)
	rankCat             int
	mobSort             int
}

var journalTabs = []string{"Achievements", "Bestiary", "Leaderboards"}

var achFilters = []struct {
	label string
	stats []gxprog.Stat
}{
	{"All", nil},
	{"Hunting", []gxprog.Stat{gxprog.StatKills}},
	{"Bosses", []gxprog.Stat{gxprog.StatBosses}},
	{"PvP", []gxprog.Stat{gxprog.StatPvP}},
	{"Streaks", []gxprog.Stat{gxprog.StatBestStreak}},
	{"Missions", []gxprog.Stat{gxprog.StatDailies}},
	{"Quests", []gxprog.Stat{gxprog.StatQuests}},
	{"Bestiary", []gxprog.Stat{gxprog.StatBestiary, gxprog.StatMastered}},
	{"Season", []gxprog.Stat{gxprog.StatTier}},
}

func achGlyph(st gxprog.Stat) (string, [4]float32) {
	switch st {
	case gxprog.StatKills:
		return "M", kRed
	case gxprog.StatBosses:
		return "B", kPurple
	case gxprog.StatPvP:
		return "V", [4]float32{1, .5, .3, 1}
	case gxprog.StatBestStreak:
		return "S", [4]float32{1, .6, .2, 1}
	case gxprog.StatDailies:
		return "D", kGreen
	case gxprog.StatTier:
		return "P", kGold
	case gxprog.StatQuests:
		return "Q", kBlue
	}
	return "*", [4]float32{1, .86, .4, 1}
}

// achGrade ranks an achievement like a trophy: the first goal of each kind
// is bronze, then silver, gold and platinum.
func achGrade(i int) ([4]float32, string) {
	rank := 0
	for j := 0; j < i; j++ {
		if gxprog.Achievements[j].Stat == gxprog.Achievements[i].Stat {
			rank++
		}
	}
	switch min(rank, 3) {
	case 0:
		return [4]float32{.80, .52, .32, 1}, "BRONZE"
	case 1:
		return [4]float32{.78, .80, .85, 1}, "SILVER"
	case 2:
		return kGold, "GOLD"
	}
	return [4]float32{.55, .86, .98, 1}, "PLATINUM"
}

var rankTabs = []string{"Season XP", "Monster Kills", "Player Kills", "Best Streak", "Guilds"}

func (a *App) drawJournalWindow(sw, sh int) {
	wd := &a.journal
	if !wd.open {
		return
	}
	js, p := &a.journalState, &a.progress
	if a.clock >= js.poll {
		js.poll = a.clock + 4
		a.progressCommand("/gxp sync")
	}
	if js.tab == 1 && a.clock >= js.mobsAt {
		js.mobsAt = a.clock + 6
		a.progressCommand("/gxp mobs")
	}
	if js.tab == 2 && a.clock >= js.topAt {
		js.topAt = a.clock + 10
		a.progressCommand(fmt.Sprintf("/gxp top %d", js.rankCat))
	}
	u := a.kBegin(wd, sw, sh, journalMinW, journalMinH, 64)
	x, y, W, H := wd.x, wd.y, wd.w, wd.h

	// Header.
	a.kVGrad(x+1, y+1, W-2, 90, withAlpha(kGold, .06), true)
	a.kSpaced(0, "GX JOURNAL", x+28, y+22, kGold)
	a.kText(2, "Your legend", x+28, y+40, kText)
	if u.close("journal-close", x+W-48, y+18) {
		wd.open = false
	}
	tabx := x + W - 60
	for i := len(journalTabs) - 1; i >= 0; i-- {
		w := a.kWidth(1, journalTabs[i]) + 28
		tabx -= w
		if c, _ := u.tab(fmt.Sprintf("j-tab%d", i), tabx, y+28, 42, journalTabs[i], js.tab == i); c {
			js.tab = i
			js.mobsAt, js.topAt = 0, 0
		}
		tabx -= 4
	}
	a.kRect(x+20, y+72, W-40, 1, kLine)
	if !p.have {
		a.kTextC(2, "Loading...", x, y+H/2, W, kMuted)
		a.kEnd(wd, u)
		return
	}
	area := [4]int{x + 20, y + 88, W - 40, H - 88 - 22}
	switch js.tab {
	case 0:
		a.journalAchievements(u, area)
	case 1:
		a.journalBestiary(u, area)
	case 2:
		a.journalRanks(u, area)
	}
	a.kEnd(wd, u)
}

// ---------------------------------------------------------------- achievements

func (a *App) journalAchievements(u *kUI, area [4]int) {
	js, s := &a.journalState, a.progress.snap
	x, y, W, H := area[0], area[1], area[2], area[3]
	tier := 0
	if a.progress.haveCfg {
		tier = a.progress.cfg.TierOf(s.XP)
	}
	// Profile column.
	pw := 280
	a.kRound(x, y, pw, H, 14, kPanel)
	a.kVGrad(x, y, pw, 140, withAlpha(kGold, .10), true)
	a.kMaskCorners(x, y, pw, H, 14, kBg, true, false)
	name := a.adminSelfName()
	a.kCircle(x+pw/2, y+52, 34, withAlpha(kGold, .18))
	a.kRingCircle(x+pw/2, y+52, 34, kGold)
	if name != "" {
		a.kTextC(3, string([]rune(name)[:1]), x+pw/2-34, y+52-a.kFontH(3)/2, 68, kGold)
	}
	a.kTextC(2, a.kFit(2, name, pw-30), x, y+96, pw, kText)
	title := gxprog.TitleName(s.Title)
	if title == "" {
		a.kTextC(0, "No title equipped", x, y+100+a.kFontH(2), pw, kFaint)
	} else {
		a.kTextC(1, "« "+title+" »", x, y+100+a.kFontH(2), pw, kGold)
		if u.button("j-untitle", x+(pw-140)/2, y+126+a.kFontH(2), 140, 28, "Remove title", kGhost) {
			a.progressCommand("/gxp title 0")
		}
	}
	done := 0
	for i := range gxprog.Achievements {
		if s.Achieved&(1<<uint(i)) != 0 {
			done++
		}
	}
	sy := y + 196
	a.kRect(x+20, sy-12, pw-40, 1, kLine)
	stats := []struct {
		label string
		v     uint32
	}{
		{"Achievements", uint32(done)},
		{"Monsters slain", s.Kills},
		{"Bosses defeated", s.Bosses},
		{"Players defeated", s.PvP},
		{"Best kill streak", s.BestStreak},
		{"Quests completed", s.Quests},
		{"Missions completed", s.Dailies},
		{"Battle pass tier", uint32(tier)},
	}
	for i, st := range stats {
		ly := sy + i*30
		if ly+24 > y+H {
			break
		}
		a.kText(0, st.label, x+22, ly+4, kMuted)
		v := gxprog.Group(int(st.v))
		if i == 0 {
			v = fmt.Sprintf("%d / %d", done, len(gxprog.Achievements))
		}
		a.kTextR(1, v, x+pw-22, ly+2, kText)
	}
	a.journalNextUp(s, tier, x+14, sy+len(stats)*30+10, pw-28, y+H-14)

	// Filters.
	gx := x + pw + 20
	gw := W - pw - 20
	fx := gx
	for i, f := range achFilters {
		c, w := u.pill(fmt.Sprintf("j-f%d", i), fx, y, 28, f.label, js.filter == i)
		if c {
			js.filter = i
		}
		fx += w + 8
	}
	var list []int
	for i, ach := range gxprog.Achievements {
		if js.filter == 0 || slices.Contains(achFilters[js.filter].stats, ach.Stat) {
			list = append(list, i)
		}
	}
	// Unlocked first, then by progress.
	slices.SortStableFunc(list, func(i, j int) int {
		di, dj := s.Achieved&(1<<uint(i)) != 0, s.Achieved&(1<<uint(j)) != 0
		if di != dj {
			if di {
				return -1
			}
			return 1
		}
		return 0
	})
	cols := 2
	gap := 14
	cw := (gw - gap) / cols
	ch := 112
	top := y + 44
	off, end := u.vscroll("j-ach", gx, top, gw, y+H-top, ((len(list)+cols-1)/cols)*(ch+gap))
	for n, i := range list {
		ach := gxprog.Achievements[i]
		cx := gx + (n%cols)*(cw+gap)
		cy := top + (n/cols)*(ch+gap) - off
		if cy > y+H || cy+ch < top {
			continue
		}
		unlocked := s.Achieved&(1<<uint(i)) != 0
		have := min(s.StatValue(ach.Stat, tier), ach.Target)
		equipped := s.Title == i+1
		bg := kPanel
		if unlocked {
			bg = [4]float32{.11, .09, .045, 1}
		}
		a.kRound(cx, cy, cw, ch, 12, bg)
		border := kLine
		if equipped {
			border = kGold
		} else if unlocked {
			border = withAlpha(kGold, .35)
		}
		a.kBorder(cx, cy, cw, ch, 12, border)
		g, gc := achGlyph(ach.Stat)
		if !unlocked {
			gc = withAlpha(gc, .55)
		}
		if unlocked {
			a.kGlow(cx+38, cy+40, 40, withAlpha(gc, .22))
		}
		grade, gradeName := achGrade(i)
		if unlocked {
			a.kCircle(cx+38, cy+40, 24, grade)
			a.kCircle(cx+38, cy+34, 15, [4]float32{1, 1, 1, .16}) // shine
			gc = [4]float32{.08, .06, .04, 1}
		} else {
			a.kCircle(cx+38, cy+40, 24, withAlpha(grade, .12))
		}
		a.kRingCircle(cx+38, cy+40, 24, withAlpha(grade, .75))
		// Dotted progress ring: one lit bead per 1/24 of the target.
		frac := float64(1)
		if !unlocked && ach.Target > 0 {
			frac = float64(have) / float64(ach.Target)
		}
		for k := 0; k < 24; k++ {
			ang := float64(k)/24*2*math.Pi - math.Pi/2
			bx := cx + 38 + int(math.Round(30*math.Cos(ang)))
			by := cy + 40 + int(math.Round(30*math.Sin(ang)))
			c := withAlpha(kText, .08)
			if float64(k) < frac*24 {
				c = kGold
			}
			a.kCircle(bx, by, 2, c)
		}
		a.kTextC(2, g, cx+14, cy+40-a.kFontH(2)/2, 48, gc)
		tx := cx + 78
		tc := kText
		if !unlocked {
			tc = withAlpha(kText, .7)
		}
		a.kText(1, a.kFit(1, ach.Name, cw-200), tx, cy+14, tc)
		a.kText(0, a.kFit(0, ach.Desc, cw-200), tx, cy+18+a.kFontH(1), kMuted)
		a.kText(0, a.kFit(0, "Title: "+ach.Title, cw-100), tx, cy+ch-26, withAlpha(kGold, .8))
		// Right side.
		reward := fmt.Sprintf("+%d Points", ach.Points)
		a.kTextR(0, reward, cx+cw-16, cy+16, kPurple)
		gradeW := a.kSpacedWidth(0, gradeName)
		a.kSpaced(0, gradeName, cx+cw-16-a.kWidth(0, reward)-14-gradeW, cy+16, withAlpha(grade, .9))
		if unlocked {
			if equipped {
				a.kChip(cx+cw-16-a.kWidth(0, "EQUIPPED")-20, cy+ch-36, 24, "EQUIPPED", [4]float32{.1, .07, .02, 1}, kGold)
			} else if u.button(fmt.Sprintf("j-eq%d", i), cx+cw-16-110, cy+ch-40, 110, 30, "Equip title", kSecondary) {
				a.progressCommand(fmt.Sprintf("/gxp title %d", i+1))
			}
			a.kCircle(cx+cw-28, cy+46, 10, kGold)
			a.kCheck(cx+cw-28, cy+46, 13, [4]float32{.1, .07, .02, 1})
		} else {
			bw := cw - 78 - 120
			a.kBar(tx, cy+56, bw, 8, float32(have)/float32(max(ach.Target, 1)), kGold)
			a.kText(0, fmt.Sprintf("%s / %s", gxprog.Group(int(have)), gxprog.Group(int(ach.Target))), tx+bw+10, cy+51, kMuted)
		}
	}
	end()
}

// ---------------------------------------------------------------- bestiary

func (a *App) journalBestiary(u *kUI, area [4]int) {
	js, p := &a.journalState, &a.progress
	x, y, W, H := area[0], area[1], area[2], area[3]
	s := p.snap
	cx := x
	cx += a.kChip(cx, y, 30, fmt.Sprintf("Discovered  %d", len(p.mobs)), kText, kPanel2) + 8
	cx += a.kChip(cx, y, 30, fmt.Sprintf("First milestone  %d", s.Bestiary), kGold, [4]float32{.12, .09, .035, 1}) + 8
	a.kChip(cx, y, 30, fmt.Sprintf("Mastered (1,000+)  %d", s.Mastered), [4]float32{1, .86, .4, 1}, [4]float32{.16, .11, .03, 1})
	sorts := []string{"Most kills", "Level", "Closest milestone"}
	sx := x + W
	for i := len(sorts) - 1; i >= 0; i-- {
		w := a.kWidth(0, sorts[i]) + 24
		sx -= w
		if c, _ := u.pill(fmt.Sprintf("j-sort%d", i), sx, y+1, 28, sorts[i], js.mobSort == i); c {
			js.mobSort = i
		}
		sx -= 8
	}
	mobs := slices.Clone(p.mobs)
	switch js.mobSort {
	case 1:
		slices.SortStableFunc(mobs, func(a, b progressMob) int { return b.level - a.level })
	case 2:
		left := func(m progressMob) int {
			if n := gxprog.NextMilestone(m.kills); n > 0 {
				return int(n - m.kills)
			}
			return 1 << 30
		}
		slices.SortStableFunc(mobs, func(a, b progressMob) int { return left(a) - left(b) })
	}
	top := y + 46
	if len(mobs) == 0 {
		a.kTextC(1, "Slay monsters to fill your bestiary. Every monster has its own milestones.", x, top+80, W, kMuted)
		return
	}
	cols := max(2, W/300)
	gap := 14
	cw := (W - gap*(cols-1)) / cols
	ch := 140
	off, end := u.vscroll("j-mobs", x, top, W, y+H-top, ((len(mobs)+cols-1)/cols)*(ch+gap))
	for n, m := range mobs {
		cx := x + (n%cols)*(cw+gap)
		cy := top + (n/cols)*(ch+gap) - off
		if cy > y+H || cy+ch < top {
			continue
		}
		stage := gxprog.MilestoneIndex(m.kills)
		mastered := stage == len(gxprog.Milestones)
		a.kRound(cx, cy, cw, ch, 12, kPanel)
		border := kLine
		if stage >= 5 {
			border = withAlpha(kGold, .6)
		}
		a.kBorder(cx, cy, cw, ch, 12, border)
		a.kText(1, a.kFit(1, m.name, cw-110), cx+16, cy+14, kText)
		if m.level > 0 {
			a.kText(0, fmt.Sprintf("Level %d", m.level), cx+16, cy+18+a.kFontH(1), kMuted)
		}
		a.kTextR(3, gxprog.Group(int(m.kills)), cx+cw-16, cy+10, kGold)
		a.kTextR(0, "KILLS", cx+cw-16, cy+12+a.kFontH(3), kFaint)
		// Milestone dots.
		dy := cy + 74
		for i := range gxprog.Milestones {
			dx := cx + 22 + i*22
			if i < stage {
				a.kCircle(dx, dy, 7, kGold)
			} else {
				a.kRingCircle(dx, dy, 7, withAlpha(kGold, .45))
			}
		}
		if b := gxprog.MasteryDamage(m.kills); b > 0 {
			a.kChip(cx+cw-16-a.kWidth(0, fmt.Sprintf("+%d%% DAMAGE", b))-20, dy-12, 24, fmt.Sprintf("+%d%% DAMAGE", b), [4]float32{1, .7, .45, 1}, [4]float32{.25, .08, .03, 1})
		}
		next := gxprog.NextMilestone(m.kills)
		label := "All milestones mastered"
		frac := float32(1)
		if !mastered {
			prev := uint32(0)
			if stage > 0 {
				prev = gxprog.Milestones[stage-1]
			}
			frac = float32(m.kills-prev) / float32(max(next-prev, 1))
			label = fmt.Sprintf("%s to go  •  next: %s", gxprog.Group(int(next-m.kills)), gxprog.MasteryReward(stage, uint16(max(0, m.level)), false).Text(a.rewardItemName))
		}
		a.kBar(cx+16, cy+ch-20, cw-32, 8, frac, kGold)
		textW := cw - 32
		if !mastered {
			if r := gxprog.MasteryReward(stage, uint16(max(0, m.level)), false); len(r.Items) > 0 {
				it := r.Items[0]
				a.drawChatItem(it.Type, it.ID, cx+cw-16-24, cy+ch-26-24-2, 24, 1)
				textW -= 30
			}
		}
		a.kText(0, a.kFit(0, label, textW), cx+16, cy+ch-22-a.kFontH(0)-6, kMuted)
	}
	end()
}

// ---------------------------------------------------------------- leaderboards

func (a *App) journalRanks(u *kUI, area [4]int) {
	js, p := &a.journalState, &a.progress
	x, y, W, H := area[0], area[1], area[2], area[3]
	px := x
	for i, t := range rankTabs {
		c, w := u.pill(fmt.Sprintf("j-rank%d", i), px, y, 30, t, js.rankCat == i)
		if c {
			js.rankCat, js.topAt = i, 0
		}
		px += w + 8
	}
	a.kTextR(0, "Click a player to see their card", x+W, y+8, kFaint)
	rows := p.ranks
	if p.ranksCat != js.rankCat {
		rows = nil
	}
	self := a.adminSelfName()
	value := func(r progressRank) string {
		if js.rankCat == 0 && a.progress.haveCfg {
			return fmt.Sprintf("Tier %d", a.progress.cfg.TierOf(uint32(r.value)))
		}
		return gxprog.Group(r.value)
	}
	if len(rows) == 0 {
		a.kTextC(1, "No entries yet. Be the first!", x, y+120, W, kMuted)
		return
	}
	medal := [][4]float32{{1, .78, .3, 1}, {.82, .86, .95, 1}, {.86, .55, .32, 1}}
	// Podium: second, first, third.
	top := y + 48
	podW := min(260, (W-40)/3)
	order := []int{1, 0, 2}
	for slot, i := range order {
		if i >= len(rows) {
			continue
		}
		r := rows[i]
		ph := 150 - i*16
		if i == 0 {
			ph = 176
		}
		cx := x + (W-3*podW-40)/2 + slot*(podW+20)
		cy := top + 176 - ph
		c := medal[i]
		a.kGlow(cx+podW/2, cy+40, podW/2, withAlpha(c, .10))
		a.kRound(cx, cy, podW, ph, 14, kPanel)
		a.kVGrad(cx, cy, podW, ph/2, withAlpha(c, .14), true)
		a.kBorder(cx, cy, podW, ph, 14, withAlpha(c, .6))
		a.kCircle(cx+podW/2, cy+32, 20, c)
		a.kTextC(2, fmt.Sprintf("%d", i+1), cx+podW/2-20, cy+32-a.kFontH(2)/2, 40, [4]float32{.1, .08, .04, 1})
		nc := kText
		if r.family >= 2 {
			nc = [4]float32{1, .55, .5, 1}
		} else {
			nc = [4]float32{.6, .8, 1, 1}
		}
		a.kTextC(2, a.kFit(2, r.name, podW-20), cx, cy+60, podW, nc)
		class := ""
		if r.job >= 0 && r.job < len(adminClassNames) {
			class = adminClassNames[r.job]
		}
		sub := fmt.Sprintf("Lv %d  %s", r.level, class)
		if js.rankCat == 4 {
			sub = fmt.Sprintf("%d members", r.level)
		}
		a.kTextC(0, sub, cx, cy+66+a.kFontH(2), podW, kMuted)
		if js.rankCat != 4 && u.clicked(fmt.Sprintf("j-pod%d", i), cx, cy, podW, ph) {
			a.progressCommand("/gxp card " + r.name)
		}
		a.kTextC(2, value(r), cx, cy+ph-a.kFontH(2)-14, podW, c)
	}
	// The rest.
	ly := top + 196
	rowH := 40
	rest := rows[min(3, len(rows)):]
	off, end := u.vscroll("j-ranks", x, ly, W, y+H-ly, len(rest)*(rowH+6))
	for i, r := range rest {
		ry := ly + i*(rowH+6) - off
		bg := kPanel
		if r.name == self {
			bg = [4]float32{.12, .09, .035, 1}
		}
		a.kRound(x, ry, W, rowH, 10, bg)
		if r.name == self {
			a.kBorder(x, ry, W, rowH, 10, withAlpha(kGold, .6))
		}
		a.kText(1, fmt.Sprintf("%d", i+4), x+20, ry+(rowH-a.kFontH(1))/2, kMuted)
		nc := [4]float32{.6, .8, 1, 1}
		if r.family >= 2 {
			nc = [4]float32{1, .55, .5, 1}
		}
		a.kText(1, a.kFit(1, r.name, W/3), x+70, ry+(rowH-a.kFontH(1))/2, nc)
		class := ""
		if r.job >= 0 && r.job < len(adminClassNames) {
			class = adminClassNames[r.job]
		}
		sub := fmt.Sprintf("Lv %d  %s", r.level, class)
		if js.rankCat == 4 {
			sub = fmt.Sprintf("%d members", r.level)
		}
		a.kText(0, sub, x+70+W/3+20, ry+(rowH-a.kFontH(0))/2, kMuted)
		if js.rankCat != 4 && ry+rowH > ly && u.clicked(fmt.Sprintf("j-row%d", i), x, ry, W, rowH) {
			a.progressCommand("/gxp card " + r.name)
		}
		a.kTextR(1, value(r), x+W-20, ry+(rowH-a.kFontH(1))/2, kGold)
	}
	end()
}

// journalNextUp highlights the unfinished achievement closest to completion,
// the "next up" tracker of console achievement lists.
func (a *App) journalNextUp(s gxprog.Snapshot, tier, x, y, w, bottom int) {
	h := 96
	if bottom-y < h {
		return
	}
	best, bestF := -1, float32(-1)
	for i, ach := range gxprog.Achievements {
		if s.Achieved&(1<<uint(i)) != 0 || ach.Target == 0 {
			continue
		}
		f := min(1, float32(s.StatValue(ach.Stat, tier))/float32(ach.Target))
		if f > bestF {
			best, bestF = i, f
		}
	}
	y = bottom - h
	a.kRound(x, y, w, h, 12, kPanel2)
	a.kBorder(x, y, w, h, 12, withAlpha(kGold, .35))
	a.kSpaced(0, "NEXT UP", x+14, y+12, kGold)
	if best < 0 {
		a.kText(1, "Every achievement unlocked", x+14, y+36, kText)
		return
	}
	ach := gxprog.Achievements[best]
	a.kTextR(0, fmt.Sprintf("+%d Points", ach.Points), x+w-14, y+12, kPurple)
	a.kText(1, a.kFit(1, ach.Name, w-28), x+14, y+32, kText)
	have := min(s.StatValue(ach.Stat, tier), ach.Target)
	a.kText(0, a.kFit(0, ach.Desc, w-110), x+14, y+36+a.kFontH(1), kMuted)
	a.kTextR(0, fmt.Sprintf("%s / %s", gxprog.Group(int(have)), gxprog.Group(int(ach.Target))), x+w-14, y+36+a.kFontH(1), kText)
	a.kBar(x+14, y+h-18, w-28, 6, bestF, kGold)
}
