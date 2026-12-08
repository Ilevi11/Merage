package app

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// GX progression client: the server owns every rule and reward and answers
// "/gxp ..." with "GXP|" GM replies that never reach the chat. This file
// keeps the received data, routes input to the Battle Pass (Y) and Journal
// (J) windows and draws the notification toasts and the kill streak HUD.

type progressMob struct {
	id    uint16
	kills uint32
	name  string
	level int
}

type progressRank struct {
	name               string
	level, job, family int
	value              int
}

type progressToast struct {
	kind, title, body string
	at                float64
}

type progressData struct {
	snap     gxprog.Snapshot
	have     bool
	cfg      gxprog.SeasonConfig
	haveCfg  bool
	cfgAsked float64
	mobs     []progressMob
	ranks    []progressRank
	ranksCat int
	titles   map[uint32]int // other players' titles on this map
	toasts   []progressToast
	streak   float32 // streak HUD alpha
	clockAt  float64 // a.clock when snap.Now was received
	splash   progressSplash
	ev       gxprog.Events
	haveEv   bool
	evClock  float64 // a.clock when ev arrived
	evAsked  float64
	spinTo   int     // wheel slot of the last spin
	spinAt   float64 // a.clock when that spin started (0: idle)
	spinWait bool    // a spin was requested
	card     []string
}

// progressSplash is the big centre celebration for a new tier or achievement.
type progressSplash struct {
	label, title, body string
	color              [4]float32
	at                 float64
	on                 bool
}

func (a *App) progressCommand(text string) { a.adminCommand("%s", text) }

// serverNow estimates the server's unix time for countdowns.
func (a *App) serverNow() int64 {
	p := &a.progress
	return p.snap.Now + int64(a.clock-p.clockAt)
}

// progressInput routes the pointer to the GX windows.
func (a *App) progressInput(in *platform.Input, w, h int) *platform.Input {
	// gxEscEaten is reset by gxMenuInput, which runs first.
	if a.state == nil {
		a.passWin.open, a.journal.open = false, false
		return in
	}
	if (a.passWin.open || a.journal.open) && in.HasKey(platform.KeyEscape) && a.admin.focus == nil && !a.chatOpen {
		if a.passWin.open && (!a.journal.open || a.gxTop == &a.passWin) {
			a.passWin.open = false
		} else {
			a.journal.open = false
		}
		out := *in
		out.Keys = slices.DeleteFunc(slices.Clone(in.Keys), func(k platform.Key) bool { return k == platform.KeyEscape })
		in = &out
		a.gxEscEaten = true
	}
	// The dock buttons at the right edge open the windows.
	if i := a.dockHit(in.MouseX, in.MouseY, w, h); i >= 0 && (in.Pressed || in.Clicked || in.MouseDown) {
		if in.Pressed {
			switch i {
			case 0:
				a.togglePass()
			case 1:
				a.toggleJournal()
			default:
				a.toggleGXMenu()
			}
		}
		out := *in
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		in = &out
	}
	// The window on top takes the pointer first.
	first, second := &a.journal, &a.passWin
	if a.gxTop == &a.passWin {
		first, second = &a.passWin, &a.journal
	}
	if second.open && in.Pressed && second.contains(in.MouseX, in.MouseY) && !(first.open && first.contains(in.MouseX, in.MouseY)) {
		a.gxTop = second
		first, second = second, first
	}
	over := first.open && first.contains(in.MouseX, in.MouseY)
	out := first.capture(in)
	if second.open {
		if over || first.busy() {
			second.frame, second.fresh = platform.Input{MouseX: -10000, MouseY: -10000}, true
		} else {
			out = second.capture(out)
			second.frame = *in
		}
	}
	return out
}

func (a *App) togglePass() {
	wd := &a.passWin
	wd.open = !wd.open
	if wd.open {
		wd.anim = 0
		if wd.w == 0 {
			wd.w, wd.h = 1160, 740
		}
		a.gxTop = wd
		a.pass.scrollToTier = true
		a.progressCommand("/gxp sync")
		a.progressCommand("/gxp season")
	}
}

func (a *App) toggleJournal() {
	wd := &a.journal
	wd.open = !wd.open
	if wd.open {
		wd.anim = 0
		if wd.w == 0 {
			wd.w, wd.h = 1100, 720
		}
		a.gxTop = wd
		a.journalState.poll, a.journalState.mobsAt, a.journalState.topAt = 0, 0, 0
		a.progressCommand("/gxp sync")
	}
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
				if p.have && p.haveCfg && s.Season == p.snap.Season {
					if t := p.cfg.TierOf(s.XP); t > p.cfg.TierOf(p.snap.XP) {
						p.splash = progressSplash{label: "BATTLE PASS", title: fmt.Sprintf("TIER %d", t), body: "New rewards are ready to claim  •  Y", color: kGold, at: a.clock, on: true}
					}
					for i, ach := range gxprog.Achievements {
						bit := uint64(1) << uint(i)
						if s.Achieved&bit != 0 && p.snap.Achieved&bit == 0 {
							p.splash = progressSplash{label: "ACHIEVEMENT UNLOCKED", title: strings.ToUpper(ach.Name), body: "New title: " + ach.Title + "  •  J", color: [4]float32{1, .86, .4, 1}, at: a.clock, on: true}
						}
					}
				}
				p.snap, p.have, p.clockAt = s, true, a.clock
			}
		case "cfg":
			if c, ok := gxprog.DecodeSeason(parts[2]); ok {
				p.cfg, p.haveCfg = c, true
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
				m := progressMob{id: uint16(id), kills: uint32(n), name: "Monster #" + f[0]}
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
		case "ev":
			if e, ok := gxprog.DecodeEvents(parts[2]); ok {
				p.ev, p.haveEv, p.evClock = e, true, a.clock
			}
		case "spin":
			p.spinTo, _ = strconv.Atoi(parts[2])
			p.spinAt, p.spinWait = a.clock, false
		case "evadmin":
			a.admin.events = parts[2]
			a.admin.eventsAt = a.clock
		case "card":
			p.card = strings.Split(parts[2], "~")
			a.gxMenu.open, a.gxMenu.page = true, "card"
			if !a.gxMenu.loaded {
				a.gxMenu.load()
			}
		case "toast":
			f := strings.SplitN(parts[2], "~", 3)
			for len(f) < 3 {
				f = append(f, "")
			}
			p.toasts = append(p.toasts, progressToast{kind: f[0], title: f[1], body: f[2], at: a.clock})
			if len(p.toasts) > 8 {
				p.toasts = p.toasts[len(p.toasts)-8:]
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

// rewardItemName names a reward item from the client item data.
func (a *App) rewardItemName(it gxprog.Item) string {
	if d := a.itemsItem(it.Type, it.ID); d != nil && strings.TrimSpace(d.Name) != "" {
		return d.Name
	}
	if it.Name != "" {
		return it.Name
	}
	return fmt.Sprintf("Item %d-%d", it.Type, it.ID)
}

// ---------------------------------------------------------------- HUD

func toastAccent(kind string) [4]float32 {
	switch kind {
	case "reward":
		return kGold
	case "tier":
		return kPurple
	case "ach":
		return [4]float32{1, .86, .4, 1}
	case "warn":
		return kRed
	case "news":
		return kBlue
	}
	return kGreen
}

func toastGlyph(kind string) string {
	switch kind {
	case "reward":
		return "+"
	case "tier":
		return "^"
	case "ach":
		return "*"
	case "warn":
		return "!"
	}
	return "i"
}

// drawProgressHUD draws the toasts, the kill streak counter and the GX
// windows.
func (a *App) drawProgressHUD(w, h int) {
	if a.state == nil || a.white == nil || a.font == nil {
		return
	}
	if a.state.Phase != game.PhaseInWorld {
		a.passWin.open, a.journal.open = false, false
	}
	a.gxSW, a.gxSH = w, h
	a.progressConsume()
	p := &a.progress
	if !p.haveCfg && a.world != nil && a.clock-p.cfgAsked > 10 {
		p.cfgAsked = a.clock
		a.progressCommand("/gxp season")
	}
	const life = 5.5
	y := 92
	shown := 0
	for i := len(p.toasts) - 1; i >= 0 && shown < 3; i-- {
		t := p.toasts[i]
		age := a.clock - t.at
		if age > life {
			continue
		}
		in := float32(min(1, age/.3))
		alpha := in
		if age > life-.6 {
			alpha = float32((life - age) / .6)
		}
		slide := int((1 - in) * -14)
		bw := max(380, min(w-80, max(a.kWidth(1, t.title), a.kWidth(0, t.body))+92))
		bh := 58
		if t.body == "" {
			bh = 42
		}
		x := (w - bw) / 2
		yy := y + slide
		acc := toastAccent(t.kind)
		a.kRound(x+2, yy+5, bw, bh, 12, [4]float32{0, 0, 0, .35 * alpha})
		a.kRound(x, yy, bw, bh, 12, withAlpha([4]float32{.05, .055, .07, .94}, alpha))
		a.kHGrad(x, yy, bw/2, bh, withAlpha(acc, .10*alpha), true)
		a.kBorder(x, yy, bw, bh, 12, withAlpha(acc, .45*alpha))
		cx, cy := x+30, yy+bh/2
		a.kGlow(cx, cy, 26, withAlpha(acc, .25*alpha))
		a.kCircle(cx, cy, 14, withAlpha(acc, alpha))
		a.kTextC(1, toastGlyph(t.kind), cx-14, cy-a.kFontH(1)/2, 28, withAlpha([4]float32{.08, .06, .03, 1}, alpha))
		ty := yy + 9
		if t.body == "" {
			ty = yy + (bh-a.kFontH(1))/2
		}
		a.kText(1, a.kFit(1, t.title, bw-70), x+54, ty, withAlpha(kText, alpha))
		if t.body != "" {
			a.kText(0, a.kFit(0, t.body, bw-70), x+54, yy+33, withAlpha(kMuted, alpha))
		}
		y += bh + 8
		shown++
	}
	// Kill streak counter.
	want := float32(0)
	if p.have && p.snap.Streak >= 5 {
		want = 1
	}
	p.streak += (want - p.streak) * min(1, float32(a.frameDT)*6)
	if p.streak > .02 && p.snap.Streak > 0 {
		label := fmt.Sprintf("%d", p.snap.Streak)
		sub := "KILL STREAK"
		if b := gxprog.StreakBonus(p.snap.Streak); b > 0 {
			sub = fmt.Sprintf("KILL STREAK  +%d%% PASS XP", b)
		}
		bw := a.kWidth(3, label) + a.kSpacedWidth(0, sub) + 52
		x := (w - bw) / 2
		al := p.streak
		fire := [4]float32{1, .45, .15, 1}
		a.kGlow(x+bw/2, y+22, bw/2+30, withAlpha(fire, .18*al))
		a.kRound(x, y, bw, 44, 22, withAlpha([4]float32{.10, .04, .02, .9}, al))
		a.kBorder(x, y, bw, 44, 22, withAlpha(fire, .6*al))
		a.kText(3, label, x+18, y+(44-a.kFontH(3))/2, withAlpha([4]float32{1, .85, .5, 1}, al))
		a.kSpaced(0, sub, x+32+a.kWidth(3, label), y+(44-a.kFontH(0))/2, withAlpha([4]float32{1, .7, .45, 1}, al))
	}
	a.drawDock(w, h)
	a.drawSplash(w, h)
	// Windows: the last focused one is drawn on top.
	if a.gxTop == &a.journal {
		a.drawPassWindow(w, h)
		a.drawJournalWindow(w, h)
	} else {
		a.drawJournalWindow(w, h)
		a.drawPassWindow(w, h)
	}
	a.drawGXMenu(w, h)
}

// fmtCountdown formats seconds as "3d 04h", "5h 12m" or "12m 08s".
func fmtCountdown(sec int64) string {
	if sec < 0 {
		sec = 0
	}
	d, h, m, s := sec/86400, sec/3600%24, sec/60%60, sec%60
	switch {
	case d > 0:
		return fmt.Sprintf("%dd %02dh", d, h)
	case h > 0:
		return fmt.Sprintf("%dh %02dm", h, m)
	}
	return fmt.Sprintf("%dm %02ds", m, s)
}

// The dock: two round buttons at the right edge of the screen.
func dockRect(i, w, h int) (int, int, int) {
	r := 22
	return w - 34, h*42/100 + i*56, r
}

func (a *App) dockHit(mx, my, w, h int) int {
	if a.state == nil || a.world == nil || a.state.Phase != game.PhaseInWorld {
		return -1
	}
	for i := 0; i < 3; i++ {
		cx, cy, r := dockRect(i, w, h)
		if (mx-cx)*(mx-cx)+(my-cy)*(my-cy) <= r*r {
			return i
		}
	}
	return -1
}

func (a *App) drawDock(w, h int) {
	if a.world == nil || a.state.Phase != game.PhaseInWorld {
		return
	}
	labels := []string{"BP", "J", ""}
	tips := []string{"Battle Pass  (Y)", "Journal  (J)", "Menu  (Esc)"}
	open := []bool{a.passWin.open, a.journal.open, a.gxMenu.open}
	hover := a.dockHit(a.lastMouseX, a.lastMouseY, w, h)
	claim := a.passClaimable()
	for i := 0; i < 3; i++ {
		cx, cy, r := dockRect(i, w, h)
		hot := hover == i
		bg := [4]float32{.05, .055, .07, .88}
		if hot || open[i] {
			bg = [4]float32{.12, .1, .05, .95}
		}
		a.kGlow(cx, cy, r+14, withAlpha(kGold, .10))
		a.kCircle(cx, cy, r, bg)
		ring := withAlpha(kGold, .55)
		if hot || open[i] {
			ring = kGold
		}
		a.kRingCircle(cx, cy, r, ring)
		if labels[i] != "" {
			a.kTextC(1, labels[i], cx-r, cy-a.kFontH(1)/2, 2*r, kGold)
		} else {
			for k := -1; k <= 1; k++ { // menu glyph
				a.kRound(cx-8, cy+k*6-1, 16, 2, 1, kGold)
			}
		}
		if i == 0 && claim > 0 {
			a.kCircle(cx+r-4, cy-r+4, 9, kRed)
			a.kTextC(0, fmt.Sprintf("%d", min(claim, 99)), cx+r-13, cy-r+4-a.kFontH(0)/2, 18, kText)
		}
		if hot {
			tw := a.kWidth(0, tips[i]) + 20
			a.kRound(cx-r-12-tw, cy-13, tw, 26, 13, [4]float32{.05, .055, .07, .95})
			a.kText(0, tips[i], cx-r-2-tw, cy-a.kFontH(0)/2, kText)
		}
	}
}

// passClaimable counts reached battle pass rewards not claimed yet.
func (a *App) passClaimable() int {
	p := &a.progress
	if !p.have || !p.haveCfg {
		return 0
	}
	n := 0
	tier := p.cfg.TierOf(p.snap.XP)
	for t := 1; t <= tier && t <= p.cfg.TierCount(); t++ {
		if !gxprog.Claimed(p.snap.ClaimedFree, t) && !p.cfg.Tiers[t-1].Free.Empty() {
			n++
		}
		if p.snap.Premium && !gxprog.Claimed(p.snap.ClaimedPrem, t) && !p.cfg.Tiers[t-1].Premium.Empty() {
			n++
		}
	}
	return n
}

// drawSplash shows the tier and achievement celebration.
func (a *App) drawSplash(w, h int) {
	sp := &a.progress.splash
	if !sp.on {
		return
	}
	const life = 3.2
	age := float32(a.clock - sp.at)
	if age > life {
		sp.on = false
		return
	}
	in := min(1, age/.35)
	alpha := in
	if age > life-.6 {
		alpha = (life - age) / .6
	}
	scale := 1.25 - .25*(1-(1-in)*(1-in))
	cx, cy := w/2, h*30/100
	c := sp.color
	a.kGlow(cx, cy, int(260*scale), withAlpha(c, .22*alpha))
	a.kGlow(cx, cy, int(140*scale), withAlpha(c, .25*alpha))
	lw := a.kSpacedWidth(1, sp.label)
	a.kSpaced(1, sp.label, cx-lw/2, cy-58, withAlpha(c, alpha))
	tw := a.kWidth(3, sp.title)
	a.kFont(3).DrawScaled(a.sprites, sp.title, float32(cx)-float32(tw)*scale, float32(cy-30)-float32(a.kFontH(3))*(scale-1), 2*scale, withAlpha(kText, alpha), 0)
	bw := a.kWidth(1, sp.body)
	a.kRound(cx-bw/2-18, cy+46, bw+36, 30, 15, withAlpha([4]float32{0, 0, 0, .55}, alpha))
	a.kText(1, sp.body, cx-bw/2, cy+46+(30-a.kFontH(1))/2, withAlpha(kText, alpha*.9))
	a.kRect(cx-140, cy+34, 280, 1, withAlpha(c, .5*alpha))
}
