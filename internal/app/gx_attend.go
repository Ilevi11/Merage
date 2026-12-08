package app

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
)

// drawGXAttend draws the daily check-in calendar page of the GX menu and
// returns the hover text for the footer.
func (a *App) drawGXAttend(u *kUI, px, pw, top, bottom int) string {
	p := &a.progress
	snap := p.snap
	pad := 28
	hover := ""
	done := snap.Attend
	today := snap.AttendToday
	next := done + 1 // the day the next check-in collects
	if today {
		next = done
	}

	a.kSpaced(0, "DAILY CHECK-IN", px+pad, top+4, withAlpha(mSilver, .7))
	a.kText(2, fmt.Sprintf("Day %d of %d", max(1, next), gxprog.AttendDays), px+pad, top+24, kText)
	a.kBar(px+pad, top+30+a.kFontH(2), pw-2*pad, 6, float32(done)/gxprog.AttendDays, mCyan)
	y := top + 50 + a.kFontH(2)

	cols, gap := 7, 8
	cw := (pw - 2*pad - (cols-1)*gap) / cols
	ch := min(112, max(86, (bottom-y-96)/4-gap))
	for i := 0; i < gxprog.AttendDays; i++ {
		day := i + 1
		x := px + pad + (i%cols)*(cw+gap)
		cy := y + (i/cols)*(ch+gap)
		r := gxprog.AttendReward(day)
		claimed := day <= done
		isNext := !today && day == next
		milestone := day%7 == 0
		hot := u.hit(x, cy, cw, ch)
		t := u.hover(fmt.Sprintf("att-%d", day), hot)
		if hot {
			hover = fmt.Sprintf("Day %d  —  %s", day, r.Text(a.rewardItemName))
		}
		bg := mix(mPanel, mPanel2, t)
		if milestone {
			bg = mix([4]float32{.12, .095, .045, 1}, [4]float32{.16, .125, .06, 1}, t)
		}
		if isNext {
			pulse := float32(.5 + .5*math.Sin(a.clock*3))
			a.kGlow(x+cw/2, cy+ch/2, cw, withAlpha(mCyan, .10+.10*pulse))
		}
		a.kRound(x, cy, cw, ch, 10, bg)
		border := mLine
		switch {
		case isNext:
			border = withAlpha(mCyan, .9)
		case milestone:
			border = withAlpha(kGold, .55)
		}
		a.kBorder(x, cy, cw, ch, 10, border)
		dc := withAlpha(mSilver, .75)
		if milestone {
			dc = kGold
		}
		a.kTextC(0, fmt.Sprintf("DAY %d", day), x, cy+8, cw, dc)
		icon := min(40, cw-26)
		ix, iy := x+(cw-icon)/2, cy+12+a.kFontH(0)
		if len(r.Items) > 0 {
			it := r.Items[0]
			a.drawChatItem(it.Type, it.ID, ix, iy, icon, 1)
			if it.Count > 1 {
				a.kTextR(0, fmt.Sprintf("x%d", it.Count), ix+icon+2, iy+icon-a.kFontH(0)+2, kText)
			}
		} else {
			a.kCircle(ix+icon/2, iy+icon/2, icon/2-3, kGold)
			a.kTextC(2, "G", ix, iy+icon/2-a.kFontH(2)/2, icon, [4]float32{.25, .15, .02, 1})
		}
		label := compactGold(r.Money)
		if r.Points > 0 {
			label = fmt.Sprintf("+%d Pts", r.Points)
		}
		a.kTextC(0, a.kFit(0, label, cw-6), x, cy+ch-a.kFontH(0)-8, cw, withAlpha(kText, .8))
		if claimed {
			a.kRound(x, cy, cw, ch, 10, [4]float32{0, .01, .03, .55})
			a.kCircle(x+cw/2, cy+ch/2, 15, withAlpha(mCyan, .9))
			a.kCheck(x+cw/2, cy+ch/2, 17, [4]float32{.03, .06, .1, 1})
		}
		if isNext {
			a.kRound(x+cw/2-24, cy-8, 48, 16, 8, mCyan)
			a.kTextC(0, "TODAY", x+cw/2-24, cy-8+(16-a.kFontH(0))/2, 48, [4]float32{.03, .06, .1, 1})
		}
	}
	by := y + 4*(ch+gap) + 12
	bw := pw - 2*pad
	switch {
	case !p.have:
		u.button("att-wait", px+pad, by, bw, 48, "Loading…", kDisabled)
	case today:
		u.button("att-done", px+pad, by, bw, 48, "Checked in today  •  come back tomorrow", kDisabled)
	default:
		r := gxprog.AttendReward(next)
		if u.button("att-claim", px+pad, by, bw, 48, fmt.Sprintf("Check in  •  Day %d gift", next), kPrimary) {
			a.progressCommand("/gxp attend")
			a.playUI()
		}
		if hover == "" {
			hover = "Today: " + r.Text(a.rewardItemName)
		}
	}
	return hover
}
