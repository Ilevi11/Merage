package app

import (
	"fmt"
	"math"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// GX Battle Pass window (Y): the season banner, the tier track with the free
// and premium reward of every tier (claimed by clicking), the daily and
// weekly missions and how to earn pass XP.

const (
	passMinW = 900
	passMinH = 620
	passColW = 138
)

type passState struct {
	tab          int
	scrollToTier bool
	pos, target  float32
	scrubDrag    bool
	poll         float64
	claimed      map[string]float64 // optimistic claims until the next snapshot
}

var passTabs = []string{"Rewards", "Missions", "Earn Pass XP"}

func (a *App) seasonBanner(cfg gxprog.SeasonConfig) *render.Texture {
	if a.assets == nil {
		return nil
	}
	if t := a.bannerTexture(cfg.Banner); t != nil {
		return t
	}
	return a.assets.Texture("interface/random_loading07.png")
}

func (a *App) drawPassWindow(sw, sh int) {
	wd := &a.passWin
	if !wd.open {
		return
	}
	p, ps := &a.progress, &a.pass
	if a.clock >= ps.poll {
		ps.poll = a.clock + 4
		a.progressCommand("/gxp sync")
	}
	u := a.kBegin(wd, sw, sh, passMinW, passMinH, 200)
	x, y, W, H := wd.x, wd.y, wd.w, wd.h
	cfg, s := p.cfg, p.snap
	if !p.haveCfg || !p.have {
		a.kTextC(2, "Loading the season...", x, y+H/2-12, W, kMuted)
		if u.close("pass-close", x+W-46, y+16) {
			wd.open = false
		}
		a.kEnd(wd, u)
		return
	}
	now := a.serverNow()
	tier := cfg.TierOf(s.XP)

	// ---------------------------------------------------------------- banner
	m := 10
	bx, by, bw := x+m, y+m, W-2*m
	bh := min(236, max(150, H*27/100))
	a.kRound(bx, by, bw, bh, 12, kPanel)
	if t := a.seasonBanner(cfg); t != nil {
		a.kImageCover(t, bx, by, bw, bh, [4]float32{1, 1, 1, 1})
	}
	a.kHGrad(bx, by, bw*62/100, bh, [4]float32{.02, .02, .03, .82}, true)
	a.kVGrad(bx, by+bh/3, bw, bh-bh/3, [4]float32{.043, .046, .058, .95}, false)
	a.kMaskCorners(bx, by, bw, bh, 12, kBg, true, true)

	lx := bx + 30
	a.kSpaced(1, fmt.Sprintf("SEASON %d  •  BATTLE PASS", cfg.Season), lx, by+28, kGold)
	a.kText(3, a.kFit(3, cfg.Name, bw-420), lx, by+56, kText)
	sub := cfg.Subtitle
	if sub == "" {
		sub = fmt.Sprintf("%d tiers of rewards", cfg.TierCount())
	}
	a.kText(1, a.kFit(1, sub, bw-420), lx, by+62+a.kFontH(3), withAlpha(kText, .75))

	// Countdown chip.
	cd := "NO END DATE"
	cdc := kMuted
	switch {
	case cfg.Ended(now):
		cd, cdc = "SEASON ENDED", kRed
	case cfg.EndsAt > 0:
		cd = "ENDS IN " + strings.ToUpper(fmtCountdown(cfg.EndsAt-now))
		if cfg.EndsAt-now < 3*86400 {
			cdc = kRed
		} else {
			cdc = kText
		}
	}
	cw := a.kSpacedWidth(0, cd) + 28
	cx := bx + bw - 58 - cw
	a.kRound(cx, by+18, cw, 30, 15, [4]float32{0, 0, 0, .55})
	a.kBorder(cx, by+18, cw, 30, 15, kLine)
	a.kSpaced(0, cd, cx+14, by+18+(30-a.kFontH(0))/2, cdc)
	if u.close("pass-close", bx+bw-46, by+18) {
		wd.open = false
	}

	// Premium call to action.
	pw, ph := 330, 46
	px, py := bx+bw-pw-28, by+bh-ph-24
	if s.Premium {
		a.kGlow(px+pw/2, py+ph/2, pw/2+20, withAlpha(kGold, .12))
		a.kRound(px, py, pw, ph, 12, [4]float32{.12, .09, .03, .92})
		a.kBorder(px, py, pw, ph, 12, kGold)
		a.kCircle(px+28, py+ph/2, 11, kGold)
		a.kCheck(px+28, py+ph/2, 14, [4]float32{.1, .07, .02, 1})
		a.kText(1, "PREMIUM PASS ACTIVE", px+50, py+(ph-a.kFontH(1))/2, kGold)
	} else {
		label := fmt.Sprintf("Unlock Premium Pass  •  %s Points", gxprog.Group(int(cfg.PremiumCost)))
		style := kPrimary
		if cfg.Ended(now) {
			style = kDisabled
		}
		pulse := float32(.5 + .5*math.Sin(a.clock*2.4))
		a.kGlow(px+pw/2, py+ph/2, pw/2+30, withAlpha(kGold, .08+.08*pulse))
		if u.button("pass-premium", px, py, pw, ph, label, style) {
			a.progressCommand("/gxp premium")
		}
	}

	a.passShowcase(cfg, lx, by+bh-24-58, min(340, px-lx-24), 58, bh)

	// ---------------------------------------------------------------- tier row
	ry := by + bh + 18
	badge := 72
	a.kGlow(x+28+badge/2, ry+badge/2, badge, withAlpha(kGold, .16))
	a.kRound(x+28, ry, badge, badge, 18, kGold2)
	a.kVGrad(x+28, ry, badge, badge, withAlpha(kGold, 1), true)
	a.kSpaced(0, "TIER", x+28+(badge-a.kSpacedWidth(0, "TIER"))/2, ry+9, [4]float32{.2, .12, .02, .85})
	a.kTextC(3, fmt.Sprintf("%d", tier), x+28, ry+badge-a.kFontH(3)-8, badge, [4]float32{.12, .07, .01, 1})

	tx := x + 28 + badge + 20
	rightW := 330
	barW := W - (tx - x) - rightW - 40
	head := fmt.Sprintf("Tier %d of %d", tier, cfg.TierCount())
	a.kText(2, head, tx, ry+4, kText)
	frac := float32(1)
	detail := "Maximum tier reached. Legendary!"
	if tier < cfg.TierCount() {
		into := s.XP - uint32(tier)*cfg.TierXP
		frac = float32(into) / float32(max(cfg.TierXP, 1))
		detail = fmt.Sprintf("%s / %s XP  •  %s XP to tier %d", gxprog.Group(int(into)), gxprog.Group(int(cfg.TierXP)),
			gxprog.Group(int(cfg.TierXP-into)), tier+1)
	}
	a.kText(0, detail, tx, ry+10+a.kFontH(2), kMuted)
	a.kBar(tx, ry+badge-16, barW, 12, frac, kGold)

	// Right block: boosts and claim all.
	rx := x + W - 28 - rightW
	claimable := a.passClaimable()
	chipX := rx
	if s.Peak {
		chipX += a.kChip(chipX, ry+4, 26, "PEAK HOUR  x2 XP", [4]float32{.1, .06, .02, 1}, kGold) + 8
	}
	if b := gxprog.StreakBonus(s.Streak); b > 0 {
		chipX += a.kChip(chipX, ry+4, 26, fmt.Sprintf("STREAK +%d%%", b), [4]float32{1, .7, .45, 1}, [4]float32{.25, .08, .03, 1}) + 8
	}
	if chipX == rx {
		a.kChip(chipX, ry+4, 26, fmt.Sprintf("Peak hour %d:00-%d:00  •  x2 XP", gxprog.PeakHour, gxprog.PeakHour+1), kMuted, kPanel2)
	}
	if claimable > 0 {
		if u.button("pass-claimall", rx, ry+badge-42, rightW, 42, fmt.Sprintf("Claim All Rewards (%d)", claimable), kPrimary) {
			a.progressCommand("/gxp claimall")
			a.passMarkAll(tier)
		}
	} else {
		u.button("pass-claimall", rx, ry+badge-42, rightW, 42, "All reached rewards claimed", kDisabled)
	}

	// ---------------------------------------------------------------- tabs
	ty := ry + badge + 18
	tabx := x + 20
	for i, t := range passTabs {
		c, tw := u.tab(fmt.Sprintf("pass-tab%d", i), tabx, ty, 42, t, ps.tab == i)
		if c {
			ps.tab = i
			if i == 0 {
				ps.scrollToTier = true
			}
		}
		tabx += tw + 4
	}
	if s.Pending > 0 {
		label := fmt.Sprintf("%d reward items waiting for bag space", s.Pending)
		bw2 := 96
		lw := a.kWidth(0, label)
		a.kText(0, label, x+W-28-bw2-12-lw, ty+(42-a.kFontH(0))/2, kRed)
		if u.button("pass-deliver", x+W-28-bw2, ty+6, bw2, 30, "Deliver", kSecondary) {
			a.progressCommand("/gxp deliver")
		}
	}
	a.kRect(x+20, ty+42, W-40, 1, kLine)

	top := ty + 56
	area := [4]int{x + 20, top, W - 40, y + H - 22 - top}
	switch ps.tab {
	case 0:
		a.passRewardsTab(u, area, cfg, s, tier)
	case 1:
		a.passMissionsTab(u, area, s, now)
	case 2:
		a.passEarnTab(u, area)
	}
	a.kEnd(wd, u)
}

func (a *App) passOptimistic(track string, t int) bool {
	ps := &a.pass
	at, ok := ps.claimed[fmt.Sprintf("%s%d", track, t)]
	return ok && a.clock-at < 3
}

func (a *App) passMark(track string, t int) {
	ps := &a.pass
	if ps.claimed == nil {
		ps.claimed = map[string]float64{}
	}
	ps.claimed[fmt.Sprintf("%s%d", track, t)] = a.clock
}

func (a *App) passMarkAll(tier int) {
	for t := 1; t <= tier; t++ {
		a.passMark("f", t)
		if a.progress.snap.Premium {
			a.passMark("p", t)
		}
	}
}

// ---------------------------------------------------------------- rewards tab

func (a *App) passRewardsTab(u *kUI, area [4]int, cfg gxprog.SeasonConfig, s gxprog.Snapshot, tier int) {
	ps := &a.pass
	x, y, W, H := area[0], area[1], area[2], area[3]
	labelW := 112
	headH := 48
	scrubH := 26
	cardH := min(196, (H-headH-scrubH-24)/2)
	vx, vw := x+labelW, W-labelW
	n := cfg.TierCount()
	content := n * passColW
	maxOff := float32(max(0, content-vw))

	if ps.scrollToTier {
		ps.scrollToTier = false
		ps.target = float32(max(0, tier-2) * passColW)
	}
	if u.hit(x, y, W, H) && u.in.Wheel != 0 {
		ps.target -= float32(u.in.Wheel) / 120 * passColW * 1.5
	}
	ps.target = max(0, min(maxOff, ps.target))
	ps.pos += (ps.target - ps.pos) * min(1, float32(a.frameDT)*12)
	off := int(ps.pos)

	// Track labels.
	fy, py := y+headH, y+headH+cardH+12
	a.kRound(x, fy, labelW-12, cardH, 12, kPanel)
	a.kCircle(x+(labelW-12)/2, fy+cardH/2-14, 18, withAlpha(kBlue, .2))
	a.kTextC(2, "F", x, fy+cardH/2-14-a.kFontH(2)/2, labelW-12, kBlue)
	a.kSpaced(0, "FREE", x+(labelW-12-a.kSpacedWidth(0, "FREE"))/2, fy+cardH/2+14, kText)
	a.kRound(x, py, labelW-12, cardH, 12, [4]float32{.12, .09, .035, 1})
	a.kBorder(x, py, labelW-12, cardH, 12, withAlpha(kGold, .5))
	a.kCircle(x+(labelW-12)/2, py+cardH/2-14, 18, withAlpha(kGold, .25))
	if s.Premium {
		a.kTextC(2, "P", x, py+cardH/2-14-a.kFontH(2)/2, labelW-12, kGold)
	} else {
		a.kLock(x+(labelW-12)/2, py+cardH/2-14, 18, kGold)
	}
	a.kSpaced(0, "PREMIUM", x+(labelW-12-a.kSpacedWidth(0, "PREMIUM"))/2, py+cardH/2+14, kGold)

	restore := a.sprites.ClipRect(float32(vx), float32(y), float32(vw), float32(H))
	// Progress line through the tier numbers.
	lineY := y + 22
	first := max(0, off/passColW-1)
	last := min(n, (off+vw)/passColW+2)
	if first < last {
		lx0 := vx + first*passColW + passColW/2 - off
		lx1 := vx + (last-1)*passColW + passColW/2 - off
		a.kRect(lx0, lineY-2, lx1-lx0, 4, kPanel3)
		reachX := vx + (tier-1)*passColW + passColW/2 - off
		if tier >= 1 {
			a.kRect(lx0, lineY-2, max(0, min(lx1, reachX)-lx0), 4, kGold)
		}
	}
	var tip *gxprog.Reward
	tipX, tipY := 0, 0
	for i := first; i < last; i++ {
		t := i + 1
		cx := vx + i*passColW - off
		mid := cx + passColW/2
		reached := t <= tier
		switch {
		case reached:
			a.kGlow(mid, lineY, 26, withAlpha(kGold, .18))
			a.kCircle(mid, lineY, 16, kGold)
			a.kTextC(1, fmt.Sprintf("%d", t), mid-16, lineY-a.kFontH(1)/2, 32, [4]float32{.12, .07, .01, 1})
		case t == tier+1:
			pulse := float32(.6 + .4*math.Sin(a.clock*3))
			a.kCircle(mid, lineY, 16, kPanel3)
			a.kRingCircle(mid, lineY, 17, withAlpha(kGold, pulse))
			a.kTextC(1, fmt.Sprintf("%d", t), mid-16, lineY-a.kFontH(1)/2, 32, kGold)
		default:
			a.kCircle(mid, lineY, 15, kPanel2)
			a.kTextC(0, fmt.Sprintf("%d", t), mid-16, lineY-a.kFontH(0)/2, 32, kFaint)
		}
		tr := cfg.Tiers[i]
		cardX, cardW := cx+8, passColW-16
		for _, track := range []struct {
			key     string
			r       gxprog.Reward
			premium bool
			y       int
			claimed bool
		}{
			{"f", tr.Free, false, fy, gxprog.Claimed(s.ClaimedFree, t) || a.passOptimistic("f", t)},
			{"p", tr.Premium, true, py, gxprog.Claimed(s.ClaimedPrem, t) || a.passOptimistic("p", t)},
		} {
			state := passLocked
			switch {
			case track.r.Empty():
				state = passEmpty
			case track.claimed:
				state = passClaimed
			case !reached:
				state = passLocked
			case track.premium && !s.Premium:
				state = passNeedsPremium
			default:
				state = passReady
			}
			id := fmt.Sprintf("pass-%s%d", track.key, t)
			hot := u.hit(cardX, track.y, cardW, cardH) && u.hit(vx, y, vw, H)
			if a.passCard(u, id, cardX, track.y, cardW, cardH, track.r, state, track.premium, hot) {
				a.progressCommand(fmt.Sprintf("/gxp claim %s %d", track.key, t))
				a.passMark(track.key, t)
			}
			if hot && !track.r.Empty() {
				r := track.r
				tip, tipX, tipY = &r, cardX+cardW+8, track.y
			}
		}
	}
	restore()
	// Edge fades.
	a.kHGrad(vx, y+headH-4, 40, H-headH-scrubH, kBg, true)
	a.kHGrad(vx+vw-40, y+headH-4, 40, H-headH-scrubH, kBg, false)

	// Scrubber.
	sy := y + H - 10
	a.kRound(vx, sy, vw, 6, 3, kPanel2)
	if maxOff > 0 {
		thumbW := max(60, vw*vw/max(content, 1))
		thumbX := vx + int(float32(vw-thumbW)*(ps.pos/maxOff))
		hot := u.hit(vx, sy-8, vw, 22)
		if u.in.Pressed && hot {
			ps.scrubDrag = true
		}
		if ps.scrubDrag {
			if u.in.MouseDown {
				ps.target = float32(u.in.MouseX-vx-thumbW/2) * maxOff / float32(max(1, vw-thumbW))
			} else {
				ps.scrubDrag = false
			}
		}
		c := withAlpha(kGold, .55)
		if hot || ps.scrubDrag {
			c = kGold
		}
		a.kRound(thumbX, sy, thumbW, 6, 3, c)
		// Arrows.
		if ps.pos > 1 && u.button("pass-left", vx+4, y+headH+cardH-11, 30, 34, "<", kSecondary) {
			ps.target -= float32(vw) * .8
		}
		if ps.pos < maxOff-1 && u.button("pass-right", vx+vw-34, y+headH+cardH-11, 30, 34, ">", kSecondary) {
			ps.target += float32(vw) * .8
		}
	}
	if tip != nil {
		a.passTooltip(*tip, tipX, tipY)
	}
}

const (
	passLocked = iota
	passReady
	passClaimed
	passNeedsPremium
	passEmpty
)

// passCard draws one reward card; it returns true when a ready reward is
// clicked.
func (a *App) passCard(u *kUI, id string, x, y, w, h int, r gxprog.Reward, state int, premium, hot bool) bool {
	t := u.hover(id, hot)
	alpha := float32(1)
	if state == passLocked || state == passEmpty {
		alpha = .55
	}
	bg := kPanel
	if premium {
		bg = [4]float32{.11, .085, .04, 1}
	}
	bg = mix(bg, kPanel3, t*.5)
	lift := int(t * 3)
	y -= lift
	if state == passReady {
		pulse := float32(.5 + .5*math.Sin(a.clock*3.2))
		a.kGlow(x+w/2, y+h/2, w, withAlpha(kGold, .12+.10*pulse))
	}
	a.kRound(x, y, w, h, 12, bg)
	if premium {
		a.kVGrad(x, y, w, h/2, withAlpha(kGold, .16*alpha), true)
	}
	border := withAlpha(kLine, 1)
	switch {
	case state == passReady:
		border = kGold
	case premium:
		border = withAlpha(kGold, .28)
	}
	a.kBorder(x, y, w, h, 12, mix(border, withAlpha(kText, .4), t*.3))

	if state == passEmpty {
		a.kTextC(0, "—", x, y+h/2-8, w, kFaint)
		return false
	}
	// Text first, so the icon takes the room that is left.
	var main, extra string
	switch {
	case len(r.Items) > 0:
		main = a.rewardItemName(r.Items[0])
		var more []string
		if len(r.Items) > 1 {
			more = append(more, fmt.Sprintf("+%d more", len(r.Items)-1))
		}
		if r.Points > 0 {
			more = append(more, gxprog.Group(int(r.Points))+" Pts")
		}
		if r.Money > 0 {
			more = append(more, compactGold(r.Money))
		}
		extra = strings.Join(more, "  •  ")
	case r.Points > 0:
		main = gxprog.Group(int(r.Points)) + " Points"
		if r.Money > 0 {
			extra = "+ " + compactGold(r.Money)
		}
	default:
		main = gxprog.Group(int(r.Money)) + " Gold"
	}
	bottomH := 0
	if state == passReady || state == passClaimed || state == passNeedsPremium {
		bottomH = 32
	}
	fh := a.kFontH(0)
	textH := fh + 4
	if extra != "" && h-bottomH-textH-fh-4 >= 64 {
		textH += fh + 3
	} else {
		extra = ""
	}
	icon := max(26, min(56, h-bottomH-textH-28))
	ix, iy := x+(w-icon)/2, y+12
	a.kRound(ix-5, iy-5, icon+10, icon+10, 10, withAlpha([4]float32{0, 0, 0, .35}, alpha))
	switch {
	case len(r.Items) > 0:
		it := r.Items[0]
		a.drawChatItem(it.Type, it.ID, ix, iy, icon, alpha)
		if it.Count > 1 {
			a.kTextR(0, fmt.Sprintf("x%d", it.Count), ix+icon+3, iy+icon-fh+3, withAlpha(kText, alpha))
		}
	case r.Points > 0:
		a.kCircle(ix+icon/2, iy+icon/2, icon/2-3, withAlpha(kPurple, alpha))
		a.kTextC(2, "P", ix, iy+icon/2-a.kFontH(2)/2, icon, withAlpha([4]float32{.1, .05, .2, 1}, alpha))
	default:
		a.kCircle(ix+icon/2, iy+icon/2, icon/2-3, withAlpha(kGold, alpha))
		a.kTextC(2, "G", ix, iy+icon/2-a.kFontH(2)/2, icon, withAlpha([4]float32{.25, .15, .02, 1}, alpha))
	}
	ny := iy + icon + 9
	a.kTextC(0, a.kFit(0, main, w-12), x, ny, w, withAlpha(kText, alpha))
	if extra != "" {
		a.kTextC(0, a.kFit(0, extra, w-12), x, ny+fh+3, w, withAlpha(kMuted, alpha))
	}
	clicked := false
	bh := 26
	byy := y + h - bh - 6
	switch state {
	case passReady:
		clicked = u.button(id+"-claim", x+10, byy, w-20, bh, "CLAIM", kPrimary)
		if !clicked && u.clicked(id, x, y, w, h-bh-14) {
			clicked = true
		}
	case passClaimed:
		a.kRound(x, y, w, h, 12, [4]float32{0, 0, 0, .45})
		a.kCircle(x+w-20, y+20, 11, kGreen)
		a.kCheck(x+w-20, y+20, 14, [4]float32{.02, .15, .06, 1})
		a.kTextC(0, "CLAIMED", x, byy+(bh-a.kFontH(0))/2, w, kGreen)
	case passNeedsPremium:
		a.kCircle(x+w-20, y+20, 12, [4]float32{0, 0, 0, .55})
		a.kLock(x+w-20, y+20, 13, kGold)
		a.kTextC(0, "PREMIUM", x, byy+(bh-a.kFontH(0))/2, w, withAlpha(kGold, .8))
	case passLocked:
		a.kCircle(x+w-20, y+20, 12, [4]float32{0, 0, 0, .5})
		a.kLock(x+w-20, y+20, 13, kFaint)
	}
	return clicked
}

func compactGold(g uint32) string {
	switch {
	case g >= 1_000_000:
		return fmt.Sprintf("%.1fM Gold", float64(g)/1e6)
	case g >= 10_000:
		return fmt.Sprintf("%dK Gold", g/1000)
	}
	return gxprog.Group(int(g)) + " Gold"
}

// passTooltip lists every part of a reward.
func (a *App) passTooltip(r gxprog.Reward, x, y int) {
	type line struct {
		item  *gxprog.Item
		label string
		c     [4]float32
	}
	var lines []line
	for i := range r.Items {
		it := r.Items[i]
		label := a.rewardItemName(it)
		if it.Count > 1 {
			label = fmt.Sprintf("%s  x%d", label, it.Count)
		}
		lines = append(lines, line{&it, label, kText})
	}
	if r.Points > 0 {
		lines = append(lines, line{nil, gxprog.Group(int(r.Points)) + " Points", kPurple})
	}
	if r.Money > 0 {
		lines = append(lines, line{nil, gxprog.Group(int(r.Money)) + " Gold", kGold})
	}
	w := 0
	for _, l := range lines {
		w = max(w, a.kWidth(0, l.label))
	}
	w += 70
	h := 40 + len(lines)*34
	sw, sh := a.gxSW, a.gxSH
	if x+w > sw-8 {
		x -= w + passColW
	}
	y = min(y, sh-h-8)
	a.kRound(x+2, y+4, w, h, 10, [4]float32{0, 0, 0, .4})
	a.kRound(x, y, w, h, 10, [4]float32{.06, .065, .08, .98})
	a.kBorder(x, y, w, h, 10, withAlpha(kGold, .35))
	a.kSpaced(0, "REWARD", x+14, y+12, kGold)
	ly := y + 36
	for _, l := range lines {
		if l.item != nil {
			a.drawChatItem(l.item.Type, l.item.ID, x+14, ly, 28, 1)
		} else {
			a.kCircle(x+28, ly+14, 11, l.c)
		}
		a.kText(0, l.label, x+52, ly+(28-a.kFontH(0))/2, l.c)
		ly += 34
	}
}

// ---------------------------------------------------------------- missions tab

func dailyGlyph(k gxprog.DailyKind) (string, [4]float32) {
	switch k {
	case gxprog.DailyKill, gxprog.DailyKillMany:
		return "M", kRed
	case gxprog.DailyBoss:
		return "B", kPurple
	case gxprog.DailyPvP:
		return "V", [4]float32{1, .5, .3, 1}
	case gxprog.DailyStreak:
		return "S", [4]float32{1, .6, .2, 1}
	case gxprog.DailyMastery:
		return "*", kGold
	case gxprog.DailyPassXP:
		return "X", kBlue
	case gxprog.DailyDailies:
		return "D", kGreen
	case gxprog.DailyQuest:
		return "Q", kGreen
	}
	return "?", kMuted
}

func (a *App) passMissionsTab(u *kUI, area [4]int, s gxprog.Snapshot, now int64) {
	x, y, W, H := area[0], area[1], area[2], area[3]
	level := uint16(0)
	if slot, ok := a.selfSlot(); ok {
		level = slot.Level
	}
	colW := (W - 24) / 2
	cardH := max(58, min(92, (H-140)/3))

	// Daily resets at local midnight on the server.
	local := now + int64(s.TZ)
	daySec := int64(86400) - (local % 86400)
	weekSec := int64(gxprog.WeekNumber(int(local/86400))+1)*7*86400 - 3*86400 - local
	for col := 0; col < 2; col++ {
		cx := x + col*(colW+24)
		title, reset := "Daily Missions", "Resets in "+fmtCountdown(daySec)
		if col == 1 {
			title, reset = "Weekly Missions", "Resets in "+fmtCountdown(weekSec)
		}
		a.kText(2, title, cx, y, kText)
		rw := a.kWidth(0, reset) + 20
		a.kChip(cx+colW-rw, y+2, 24, reset, kMuted, kPanel2)
		cy := y + 40
		for i := 0; i < 3; i++ {
			var def gxprog.DailyDef
			var have uint32
			var done bool
			var reward gxprog.Reward
			if col == 0 {
				d, ok := gxprog.DailyDefOf(s.Daily[i])
				if !ok {
					continue
				}
				def, have, done, reward = d, s.DailyHave[i], s.DailyDone[i], gxprog.DailyReward(level)
			} else {
				def, have, done, reward = gxprog.Weeklies[i], s.WeeklyHave[i], s.WeeklyDone[i], gxprog.WeeklyReward
			}
			a.kRound(cx, cy, colW, cardH, 12, kPanel)
			border := kLine
			if done {
				border = withAlpha(kGreen, .55)
			}
			a.kBorder(cx, cy, colW, cardH, 12, border)
			g, gc := dailyGlyph(def.Kind)
			a.kCircle(cx+36, cy+cardH/2, 22, withAlpha(gc, .16))
			a.kRingCircle(cx+36, cy+cardH/2, 22, withAlpha(gc, .5))
			a.kTextC(2, g, cx+14, cy+cardH/2-a.kFontH(2)/2, 44, gc)
			tx := cx + 74
			rewardText := a.kFit(0, reward.Text(a.rewardItemName), colW/2-40)
			a.kText(1, a.kFit(1, def.Name, colW-110-a.kWidth(0, rewardText)), tx, cy+cardH/2-a.kFontH(1)-2, kText)
			a.kTextR(0, rewardText, cx+colW-16, cy+cardH/2-a.kFontH(0)-3, withAlpha(kGold, .85))
			barY := cy + cardH/2 + 7
			right := 120
			if done {
				right = 70
				a.kCircle(cx+colW-28, barY+4, 11, kGreen)
				a.kCheck(cx+colW-28, barY+4, 14, [4]float32{.02, .15, .06, 1})
			} else if col == 0 && !s.Rerolled {
				label := "Swap " + compactGold(gxprog.RerollCost(level))
				bw := a.kWidth(1, label) + 20
				right = bw + 90
				if u.button(fmt.Sprintf("pass-swap%d", i), cx+colW-bw-10, barY-9, bw, 26, label, kGhost) {
					a.progressCommand(fmt.Sprintf("/gxp reroll %d", i))
				}
			}
			bw := colW - 74 - right
			c := kGold
			if done {
				c = kGreen
			}
			a.kBar(tx, barY, bw, 9, float32(have)/float32(max(def.Target, 1)), c)
			a.kText(0, fmt.Sprintf("%s / %s", gxprog.Group(int(have)), gxprog.Group(int(def.Target))), tx+bw+10, barY-4, kMuted)
			cy += cardH + 12
		}
		// Completion bonus.
		bonus, got, count := gxprog.DailyAllReward, s.DailyBonus, 0
		dones := s.DailyDone
		if col == 1 {
			bonus, got, dones = gxprog.WeeklyAllReward, s.WeeklyBonus, s.WeeklyDone
		}
		for _, d := range dones {
			if d {
				count++
			}
		}
		bh := 54
		a.kRound(cx, cy, colW, bh, 12, [4]float32{.12, .09, .035, 1})
		a.kBorder(cx, cy, colW, bh, 12, withAlpha(kGold, .4))
		label := fmt.Sprintf("Complete all three  •  %d / 3", count)
		if got {
			label = "Completion bonus claimed"
		}
		a.kText(1, label, cx+18, cy+8, kGold)
		a.kText(0, a.kFit(0, bonus.Text(a.rewardItemName), colW-36), cx+18, cy+12+a.kFontH(1), kMuted)
		for i := 0; i < 3; i++ {
			dx := cx + colW - 30 - (2-i)*26
			if dones[i] {
				a.kCircle(dx, cy+bh/2, 9, kGold)
			} else {
				a.kRingCircle(dx, cy+bh/2, 9, withAlpha(kGold, .5))
			}
		}
	}
}

// ---------------------------------------------------------------- earn tab

func (a *App) passEarnTab(u *kUI, area [4]int) {
	x, y, W, H := area[0], area[1], area[2], area[3]
	cards := []struct {
		glyph       string
		c           [4]float32
		title, val  string
		description string
	}{
		{"M", kRed, "Monster kills", "2+ XP", "Every kill gives 2 XP plus 1 per 10 monster levels. Monsters 20+ levels below you give none."},
		{"B", kPurple, "Boss kills", "+150 XP", "Bosses give a big XP bonus. Your first kill of each boss also gives 50 points and a Lucky Bag."},
		{"S", [4]float32{1, .6, .2, 1}, "Kill streaks", "up to +50%", "Chain kills within 90 seconds: every 20 kills add 5% pass XP. Dying ends the streak."},
		{"P", kGold, "Peak hour", "x2 XP", fmt.Sprintf("Every day from %d:00 to %d:00 server time, all monster XP is doubled.", gxprog.PeakHour, gxprog.PeakHour+1)},
		{"D", kGreen, "Daily missions", "+250 XP", "Three new missions every day. Finish all three for a bonus. One can be swapped for gold."},
		{"W", kGreen, "Weekly missions", "+1,000 XP", "Three bigger goals every week, each with points and a Lucky Bag."},
		{"Q", kBlue, "Quests", "+60 XP", "Every quest you complete also advances the battle pass."},
		{"V", [4]float32{1, .5, .3, 1}, "Player kills", "+40 XP", "Defeat enemy players at most 20 levels below you. Five in a row puts a bounty on your head."},
		{"*", [4]float32{1, .86, .4, 1}, "Achievements", "+100 XP", "Every achievement gives XP, points and a title. Open the Journal (J) to see them."},
	}
	cols := 3
	gap := 16
	cw := (W - gap*(cols-1)) / cols
	ch := min(150, (H-gap*2)/3)
	off, end := u.vscroll("pass-earn", x, y, W, H, ((len(cards)+cols-1)/cols)*(ch+gap))
	for i, c := range cards {
		cx := x + (i%cols)*(cw+gap)
		cy := y + (i/cols)*(ch+gap) - off
		a.kRound(cx, cy, cw, ch, 12, kPanel)
		a.kBorder(cx, cy, cw, ch, 12, kLine)
		a.kCircle(cx+34, cy+34, 20, withAlpha(c.c, .16))
		a.kTextC(2, c.glyph, cx+14, cy+34-a.kFontH(2)/2, 40, c.c)
		a.kText(1, c.title, cx+66, cy+16, kText)
		a.kText(2, c.val, cx+66, cy+20+a.kFontH(1), c.c)
		a.kWrap(0, c.description, cx+18, cy+68, cw-36, 3, kMuted)
	}
	end()
}

// kWrap draws text wrapped to w pixels, up to maxLines lines.
func (a *App) kWrap(size int, text string, x, y, w, maxLines int, c [4]float32) int {
	words := strings.Fields(text)
	line := ""
	lines := 0
	lh := a.kFontH(size) + 4
	flush := func() {
		if line != "" && lines < maxLines {
			a.kText(size, line, x, y+lines*lh, c)
			lines++
		}
		line = ""
	}
	for _, wd := range words {
		next := wd
		if line != "" {
			next = line + " " + wd
		}
		if a.kWidth(size, next) > w && line != "" {
			flush()
			line = wd
		} else {
			line = next
		}
	}
	flush()
	return lines * lh
}

// passShowcase shows the season's headline reward on the banner: the last
// tier's premium prize (or the free one), like the "final reward" teaser of
// modern battle passes.
func (a *App) passShowcase(cfg gxprog.SeasonConfig, x, y, w, h, bannerH int) {
	n := cfg.TierCount()
	if n == 0 || w < 200 || bannerH < 190 {
		return
	}
	last := cfg.Tiers[n-1]
	r, premium := last.Premium, true
	if r.Empty() {
		r, premium = last.Free, false
	}
	if r.Empty() {
		return
	}
	accent := kGold
	if !premium {
		accent = kBlue
	}
	a.kRound(x, y, w, h, 12, [4]float32{0, 0, 0, .55})
	a.kBorder(x, y, w, h, 12, withAlpha(accent, .45))
	icon := h - 16
	ix, iy := x+8, y+8
	pulse := float32(.5 + .5*math.Sin(a.clock*2))
	a.kGlow(ix+icon/2, iy+icon/2, icon, withAlpha(accent, .10+.10*pulse))
	a.kRound(ix, iy, icon, icon, 9, [4]float32{0, 0, 0, .45})
	name := ""
	switch {
	case len(r.Items) > 0:
		it := r.Items[0]
		a.drawChatItem(it.Type, it.ID, ix+3, iy+3, icon-6, 1)
		name = a.rewardItemName(it)
		if it.Count > 1 {
			name = fmt.Sprintf("%s x%d", name, it.Count)
		}
	case r.Points > 0:
		a.kCircle(ix+icon/2, iy+icon/2, icon/2-5, kPurple)
		a.kTextC(2, "P", ix, iy+icon/2-a.kFontH(2)/2, icon, [4]float32{.1, .05, .2, 1})
		name = gxprog.Group(int(r.Points)) + " Points"
	default:
		a.kCircle(ix+icon/2, iy+icon/2, icon/2-5, kGold)
		a.kTextC(2, "G", ix, iy+icon/2-a.kFontH(2)/2, icon, [4]float32{.25, .15, .02, 1})
		name = gxprog.Group(int(r.Money)) + " Gold"
	}
	tx := ix + icon + 12
	label := fmt.Sprintf("FINAL REWARD  •  TIER %d", n)
	if premium {
		label += "  •  PREMIUM"
	}
	a.kSpaced(0, a.kFit(0, label, x+w-tx-10), tx, y+10, accent)
	a.kText(1, a.kFit(1, name, x+w-tx-10), tx, y+h-12-a.kFontH(1), kText)
}

// passClaimable counts the reached tier rewards not yet claimed.
func (a *App) passClaimable() int {
	p := &a.progress
	if !p.haveCfg || !p.have {
		return 0
	}
	cfg, s := p.cfg, p.snap
	n := 0
	for t := 1; t <= min(cfg.TierOf(s.XP), len(cfg.Tiers)); t++ {
		if !gxprog.Claimed(s.ClaimedFree, t) && !a.passOptimistic("f", t) && !cfg.Tiers[t-1].Free.Empty() {
			n++
		}
		if s.Premium && !gxprog.Claimed(s.ClaimedPrem, t) && !a.passOptimistic("p", t) && !cfg.Tiers[t-1].Premium.Empty() {
			n++
		}
	}
	return n
}
