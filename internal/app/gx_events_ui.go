package app

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
)

// GX menu pages of the engagement systems: events (golden hour, wanted
// monster, weekly challenge, bosses), the lucky wheel, the journey, the
// collections and a player card.

func gxPage(name string) func(a *App) {
	return func(a *App) { a.gxMenu.open, a.gxMenu.page = true, name }
}

func gxOnPage(name string) func(a *App) bool {
	return func(a *App) bool { return a.gxMenu.open && a.gxMenu.page == name }
}

var gxPages = map[string]func(a *App, u *kUI, px, pw, top, bottom int) string{
	"events":      (*App).drawGXEvents,
	"wheel":       (*App).drawGXWheel,
	"journey":     (*App).drawGXJourney,
	"collections": (*App).drawGXCollections,
	"card":        (*App).drawGXCard,
}

// gxTileAlert marks menu tiles that have something waiting.
func (a *App) gxTileAlert(id string) bool {
	p := &a.progress
	if !p.have {
		return false
	}
	s := p.snap
	switch id {
	case "checkin":
		return !s.AttendToday
	case "wheel":
		return !s.SpinToday
	case "journey":
		if s.Journey >= len(gxprog.Journey) {
			return false
		}
		st := gxprog.Journey[s.Journey]
		return s.StatValue(st.Stat, a.progressTier()) >= st.Target
	case "events":
		e := p.ev
		return p.haveEv && (e.GoldenUntil > 0 || e.WeekKills >= e.Goal && e.MyWeekKills >= gxprog.ChallengeMin && !e.ChallengeGot)
	case "collections":
		for ci, c := range gxprog.Collections {
			for ii, it := range c.Items {
				if !gxCollected(s.Collected, ci, ii) && a.carries(it) {
					return true
				}
			}
		}
	}
	return false
}

func (a *App) progressTier() int {
	if !a.progress.haveCfg {
		return 0
	}
	return a.progress.cfg.TierOf(a.progress.snap.XP)
}

func gxCollected(bits []uint16, ci, ii int) bool { return ci < len(bits) && bits[ci]&(1<<ii) != 0 }

// carries reports whether the bags hold the item.
func (a *App) carries(it gxprog.Item) bool {
	for key, v := range a.state.Inventory {
		if key[0] >= 1 && key[0] <= 5 && v.Type == it.Type && v.TypeID == it.ID {
			return true
		}
	}
	return false
}

func (a *App) gxPageTitle(px, y int, title, sub string) int {
	pad := 28
	a.kSpaced(0, title, px+pad, y+4, withAlpha(mSilver, .7))
	if sub != "" {
		a.kText(0, sub, px+pad, y+22, kFaint)
		return y + 46
	}
	return y + 28
}

func (a *App) gxCard(x, y, w, h int, accent [4]float32) {
	a.kRound(x, y, w, h, 12, mPanel)
	a.kBorder(x, y, w, h, 12, withAlpha(accent, .35))
}

// ---------------------------------------------------------------- events

func (a *App) drawGXEvents(u *kUI, px, pw, top, bottom int) string {
	p := &a.progress
	if a.clock-p.evAsked > 5 {
		p.evAsked = a.clock
		a.progressCommand("/gxp events")
	}
	pad := 28
	x, w := px+pad, pw-2*pad
	y := a.gxPageTitle(px, top, "WORLD EVENTS", "")
	if !p.haveEv {
		a.kTextC(1, "Loading…", px, y+60, pw, kMuted)
		return ""
	}
	e := p.ev
	now := e.Now + int64(a.clock-p.evClock)
	tz := int64(p.snap.TZ)
	clock := func(t int64) string { return time.Unix(t+tz, 0).UTC().Format("15:04") }

	// Golden hour.
	golden := e.GoldenUntil > now
	gc := kGold
	if golden {
		pulse := float32(.5 + .5*math.Sin(a.clock*3))
		a.kGlow(x+w/2, y+40, w/2, withAlpha(kGold, .10+.10*pulse))
	}
	a.gxCard(x, y, w, 80, gc)
	a.kText(2, "Golden Hour", x+18, y+12, kGold)
	status := ""
	switch {
	case golden:
		status = "ACTIVE  •  Double Battle Pass XP  •  " + fmtCountdown(e.GoldenUntil-now) + " left"
	case e.GoldenAt > now:
		status = "Today at " + clock(e.GoldenAt) + " (server time)  •  starts in " + fmtCountdown(e.GoldenAt-now)
	default:
		status = "Today's golden hour has ended  •  a new one is drawn tomorrow"
	}
	a.kText(0, a.kFit(0, status, w-36), x+18, y+20+a.kFontH(2), withAlpha(kText, .85))
	y += 92

	// Wanted monster.
	a.gxCard(x, y, w, 80, kRed)
	a.kText(2, "WANTED", x+18, y+12, kRed)
	a.kText(1, a.kFit(1, fmt.Sprintf("%s  •  Lv %d", e.WantedName, e.WantedLevel), w-150), x+120, y+14, kText)
	line := "Open  •  the first hunter today wins a bounty (gold, 50 points, Lucky Bag)"
	if e.WantedBy != "" {
		line = "Hunted today by " + e.WantedBy + "  •  a new target tomorrow"
	}
	a.kText(0, a.kFit(0, line, w-36), x+18, y+20+a.kFontH(2), withAlpha(kText, .85))
	y += 92

	// Weekly challenge.
	a.gxCard(x, y, w, 112, mCyan)
	a.kText(2, "Weekly Challenge", x+18, y+12, mCyan)
	a.kTextR(1, fmt.Sprintf("%s / %s", gxprog.Group(int(e.WeekKills)), gxprog.Group(int(e.Goal))), x+w-18, y+14, kText)
	a.kText(0, "Every monster slain on the server counts", x+18, y+18+a.kFontH(2), kFaint)
	a.kBar(x+18, y+52, w-36, 8, float32(e.WeekKills)/float32(max(e.Goal, 1)), mCyan)
	mine := fmt.Sprintf("Your kills this week: %d  (%d needed)", e.MyWeekKills, gxprog.ChallengeMin)
	a.kText(0, mine, x+18, y+72, kMuted)
	switch {
	case e.ChallengeGot:
		a.kTextR(0, "Reward collected", x+w-18, y+72, kGreen)
	case e.WeekKills >= e.Goal && e.MyWeekKills >= gxprog.ChallengeMin:
		if u.button("ev-claim", x+w-160, y+64, 142, 32, "Collect reward", kPrimary) {
			a.progressCommand("/gxp challenge")
		}
	}
	y += 124

	// Boss timetable.
	a.kSpaced(0, "BOSS TIMETABLE", x, y+6, withAlpha(mSilver, .7))
	y += 28
	rowH := 38
	off, end := u.vscroll("ev-boss", px, y, pw, bottom-y, len(e.Bosses)*(rowH+6))
	for i, b := range e.Bosses {
		ry := y + i*(rowH+6) - off
		if ry+rowH < y || ry > bottom {
			continue
		}
		a.kRound(x, ry, w, rowH, 10, withAlpha(mPanel, .85))
		a.kText(1, a.kFit(1, b.Name, w/2), x+16, ry+(rowH-a.kFontH(1))/2, kText)
		a.kText(0, fmt.Sprintf("Lv %d", b.Level), x+16+w/2, ry+(rowH-a.kFontH(0))/2, kMuted)
		st, c := "Alive", kGreen
		switch {
		case b.Left < 0:
			st, c = "Slain by "+b.Killer, kFaint
		case b.Left > 0:
			left := b.Left - int64(a.clock-p.evClock)
			st, c = "Respawns in "+fmtCountdown(max(0, left)), kGold
		case b.Killer != "":
			st = "Alive  •  last slain by " + b.Killer
		}
		a.kTextR(0, a.kFit(0, st, w/3), x+w-16, ry+(rowH-a.kFontH(0))/2, c)
	}
	end()
	return ""
}

// ---------------------------------------------------------------- wheel

func (a *App) drawGXWheel(u *kUI, px, pw, top, bottom int) string {
	p := &a.progress
	pad := 28
	y := a.gxPageTitle(px, top, "LUCKY WHEEL", "One free spin every day")
	n := len(gxprog.Wheel)
	cx := px + pw/2
	r := min(pw/2-pad-56, (bottom-y-140)/2-40)
	cy := y + r + 50
	// Where the light is: idle on the last result, or running a spin.
	lit, landed := p.snap.SpinLast, p.snap.SpinToday
	const dur = 3.6
	if p.spinAt > 0 {
		t := (a.clock - p.spinAt) / dur
		if t < 1 {
			ease := 1 - math.Pow(1-t, 3)
			steps := 3*n + p.spinTo
			lit = int(ease*float64(steps)) % n
			landed = false
		} else {
			lit, landed = p.spinTo, true
		}
	} else if p.spinWait {
		lit = int(a.clock*12) % n
		landed = false
	}
	a.kGlow(cx, cy, r+60, withAlpha(mCyan, .06))
	a.kRingCircle(cx, cy, r+34, withAlpha(mCyan, .25))
	a.kCircle(cx, cy, 54, mPanel2)
	a.kRingCircle(cx, cy, 54, withAlpha(kGold, .7))
	a.kTextC(1, "GX", cx-54, cy-a.kFontH(1)/2, 108, kGold)
	hover := ""
	for i, s := range gxprog.Wheel {
		ang := float64(i)/float64(n)*2*math.Pi - math.Pi/2
		sx := cx + int(float64(r)*math.Cos(ang))
		sy := cy + int(float64(r)*math.Sin(ang))
		size := 86
		bx, by := sx-size/2, sy-size/2
		on := i == lit
		bg, border := mPanel, mLine
		if on {
			bg, border = withAlpha(mCyan, .3), withAlpha(mCyan, .95)
			if landed {
				pulse := float32(.5 + .5*math.Sin(a.clock*4))
				a.kGlow(sx, sy, size, withAlpha(kGold, .2+.2*pulse))
				border = kGold
			}
		}
		a.kRound(bx, by, size, size, 14, bg)
		a.kBorder(bx, by, size, size, 14, border)
		rw := s.Reward
		if len(rw.Items) > 0 {
			a.drawChatItem(rw.Items[0].Type, rw.Items[0].ID, sx-18, by+8, 36, 1)
		} else if rw.Points > 0 {
			a.kCircle(sx, by+26, 16, kPurple)
			a.kTextC(1, "P", sx-16, by+26-a.kFontH(1)/2, 32, [4]float32{.1, .05, .2, 1})
		} else {
			a.kCircle(sx, by+26, 16, kGold)
			a.kTextC(1, "G", sx-16, by+26-a.kFontH(1)/2, 32, [4]float32{.25, .15, .02, 1})
		}
		a.kTextC(0, a.kFit(0, s.Label, size-6), bx, by+size-a.kFontH(0)-6, size, kText)
		if u.hit(bx, by, size, size) {
			hover = fmt.Sprintf("%s  •  chance %d%%", s.Label, s.Weight*100/gxprog.WheelTotal())
		}
	}
	by := cy + r + 60
	bw := pw - 2*pad
	switch {
	case p.spinWait || p.spinAt > 0 && a.clock-p.spinAt < dur:
		u.button("wh-busy", px+pad, by, bw, 48, "Spinning…", kDisabled)
	case p.snap.SpinToday:
		u.button("wh-done", px+pad, by, bw, 48, "You won "+gxprog.Wheel[p.snap.SpinLast].Label+"  •  spin again tomorrow", kDisabled)
	default:
		if u.button("wh-spin", px+pad, by, bw, 48, "Spin the wheel", kPrimary) && p.have {
			p.spinWait, p.spinAt = true, 0
			a.progressCommand("/gxp spin")
		}
	}
	return hover
}

// ---------------------------------------------------------------- journey

func (a *App) drawGXJourney(u *kUI, px, pw, top, bottom int) string {
	s := a.progress.snap
	pad := 28
	y := a.gxPageTitle(px, top, "GX JOURNEY", fmt.Sprintf("%d of %d steps complete", min(s.Journey, len(gxprog.Journey)), len(gxprog.Journey)))
	x, w := px+pad, pw-2*pad
	rowH := 76
	hover := ""
	off, end := u.vscroll("journey", px, y, pw, bottom-y, len(gxprog.Journey)*(rowH+8))
	for i, st := range gxprog.Journey {
		ry := y + i*(rowH+8) - off
		if ry+rowH < y || ry > bottom {
			continue
		}
		done, current := i < s.Journey, i == s.Journey
		have := min(s.StatValue(st.Stat, a.progressTier()), st.Target)
		accent := mLine
		if current {
			accent = withAlpha(mCyan, .8)
		}
		a.kRound(x, ry, w, rowH, 12, mPanel)
		a.kBorder(x, ry, w, rowH, 12, accent)
		nc := mPanel2
		if done {
			nc = withAlpha(kGreen, .85)
		} else if current {
			nc = withAlpha(mCyan, .85)
		}
		a.kCircle(x+34, ry+rowH/2, 20, nc)
		if done {
			a.kCheck(x+34, ry+rowH/2, 20, [4]float32{.02, .1, .05, 1})
		} else {
			a.kTextC(1, strconv.Itoa(i+1), x+14, ry+rowH/2-a.kFontH(1)/2, 40, kText)
		}
		tc := kText
		if !done && !current {
			tc = kFaint
		}
		a.kText(1, st.Name, x+68, ry+12, tc)
		a.kText(0, st.Desc, x+68, ry+16+a.kFontH(1), kMuted)
		reward := st.Reward.Text(a.rewardItemName)
		a.kText(0, a.kFit(0, reward, w-260), x+68, ry+rowH-a.kFontH(0)-10, withAlpha(kGold, .85))
		if u.hit(x, ry, w, rowH) && u.in.MouseY >= y {
			hover = st.Name + "  —  " + reward
		}
		switch {
		case done:
			a.kTextR(0, "Completed", x+w-18, ry+rowH/2-a.kFontH(0)/2, kGreen)
		case current && have >= st.Target:
			if u.in.MouseY >= y && u.button(fmt.Sprintf("jr-%d", i), x+w-138, ry+(rowH-34)/2, 120, 34, "Claim", kPrimary) {
				a.progressCommand("/gxp journey")
			}
		case current:
			a.kBar(x+w-170, ry+rowH/2+6, 150, 6, float32(have)/float32(max(st.Target, 1)), mCyan)
			a.kTextR(0, fmt.Sprintf("%s / %s", gxprog.Group(int(have)), gxprog.Group(int(st.Target))), x+w-20, ry+rowH/2-14, kMuted)
		default:
			a.kLock(x+w-30, ry+rowH/2, 16, kFaint)
		}
	}
	end()
	return hover
}

// ---------------------------------------------------------------- collections

func (a *App) drawGXCollections(u *kUI, px, pw, top, bottom int) string {
	s := a.progress.snap
	pad := 28
	y := a.gxPageTitle(px, top, "COLLECTIONS", fmt.Sprintf("Completed bonus: +%d%% damage against monsters", gxprog.CollectionBonus(s.Collected)))
	x, w := px+pad, pw-2*pad
	cardH := 138
	hover := ""
	off, end := u.vscroll("collections", px, y, pw, bottom-y, len(gxprog.Collections)*(cardH+10))
	for ci, c := range gxprog.Collections {
		cy := y + ci*(cardH+10) - off
		if cy+cardH < y || cy > bottom {
			continue
		}
		done := 0
		for ii := range c.Items {
			if gxCollected(s.Collected, ci, ii) {
				done++
			}
		}
		full := done == len(c.Items)
		accent := mLine
		if full {
			accent = withAlpha(kGold, .7)
		}
		a.kRound(x, cy, w, cardH, 12, mPanel)
		a.kBorder(x, cy, w, cardH, 12, accent)
		a.kText(1, c.Name, x+16, cy+12, kText)
		bonus := fmt.Sprintf("+%d%% damage", c.Bonus)
		bc := kMuted
		if full {
			bc = kGold
			bonus = "ACTIVE  " + bonus
		}
		a.kTextR(0, bonus, x+w-16, cy+14, bc)
		a.kBar(x+16, cy+20+a.kFontH(1), w-32, 4, float32(done)/float32(len(c.Items)), kGold)
		for ii, it := range c.Items {
			ix := x + 16 + ii*120
			iy := cy + 44
			got := gxCollected(s.Collected, ci, ii)
			alpha := float32(.35)
			if got {
				alpha = 1
			}
			a.kRound(ix, iy, 48, 48, 10, [4]float32{.015, .022, .04, .9})
			a.drawChatItem(it.Type, it.ID, ix+6, iy+6, 36, alpha)
			if got {
				a.kCircle(ix+44, iy+4, 9, kGreen)
				a.kCheck(ix+44, iy+4, 12, [4]float32{.02, .1, .05, 1})
			}
			if u.hit(ix, iy, 48, 48) && u.in.MouseY >= y {
				hover = a.rewardItemName(it)
			}
			if !got && a.carries(it) && u.in.MouseY >= y {
				if u.button(fmt.Sprintf("col-%d-%d", ci, ii), ix-6, iy+54, 60, 26, "Add", kSecondary) {
					a.progressCommand(fmt.Sprintf("/gxp collect %d %d", ci, ii))
				}
			} else if !got {
				a.kTextC(0, "missing", ix-6, iy+60, 60, kFaint)
			}
		}
	}
	end()
	if hover == "" {
		hover = "Registering an item uses it up"
	}
	return hover
}

// ---------------------------------------------------------------- card

func (a *App) drawGXCard(u *kUI, px, pw, top, bottom int) string {
	c := a.progress.card
	pad := 28
	y := a.gxPageTitle(px, top, "PLAYER CARD", "")
	if len(c) < 11 {
		a.kTextC(1, "Click a player in the leaderboards to see their card.", px, y+60, pw, kMuted)
		return ""
	}
	n := atoiAll(c[1:])
	x, w := px+pad, pw-2*pad
	a.gxCard(x, y, w, 150, mCyan)
	a.kCircle(x+70, y+75, 46, mPanel2)
	a.kRingCircle(x+70, y+75, 46, withAlpha(mCyan, .8))
	if c[0] != "" {
		a.kTextC(3, string([]rune(c[0])[:1]), x+24, y+75-a.kFontH(3)/2, 92, mSilver)
	}
	a.kText(3, a.kFit(3, c[0], w-160), x+136, y+28, kText)
	cls := ""
	if n[1] >= 0 && n[1] < len(adminClassNames) {
		cls = adminClassNames[n[1]]
	}
	a.kText(1, fmt.Sprintf("Lv %d  •  %s", n[0], cls), x+136, y+36+a.kFontH(3), mSilver)
	if c[3] != "" {
		a.kText(0, "« "+c[3]+" »", x+136, y+44+a.kFontH(3)+a.kFontH(1), kGold)
	}
	y += 166
	stats := []struct {
		label string
		v     int
	}{{"Battle pass tier", n[3]}, {"Monsters slain", n[4]}, {"Bosses defeated", n[5]}, {"Players defeated", n[6]},
		{"Achievements", n[7]}, {"Best kill streak", n[8]}, {"Collection bonus %", n[9]}}
	cw := (w - 12) / 2
	for i, st := range stats {
		sx := x + (i%2)*(cw+12)
		sy := y + (i/2)*74
		a.kRound(sx, sy, cw, 64, 12, mPanel)
		a.kText(0, st.label, sx+16, sy+10, kMuted)
		a.kText(2, gxprog.Group(st.v), sx+16, sy+16+a.kFontH(0), kText)
	}
	return ""
}
