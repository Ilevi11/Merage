package app

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

var skillTabNames = [4]string{"I", "II", "III", "IV"}

// drawSkillFrame is the GX skill book chrome under the native rows.
func (a *App) drawSkillFrame(w, h, category, offset, count int, points uint16) {
	x, y := a.skillBook.Origin(w, h)
	W, H := ui.SkillBookWidth, ui.SkillBookHeight
	mx, my := a.lastMouseX-x, a.lastMouseY-y
	inside := func(rx, ry, rw, rh int) bool { return mx >= rx && mx < rx+rw && my >= ry && my < ry+rh }

	a.kShadowBox(x, y, W, H, 1)
	a.kRound(x, y, W, H, 16, mBg)
	a.kVGrad(x, y, W, 150, withAlpha(mCyan, .06), true)
	a.kBorder(x, y, W, H, 16, withAlpha(mCyan, .22))
	a.kRound(x+42, y+18, 3, 16, 1, mCyan)
	a.kSpaced(1, "SKILLS", x+52, y+16+(20-a.kFontH(1))/2, kText)

	// Skill points chip.
	label := fmt.Sprintf("%d points", points)
	cw := a.kWidth(0, label) + 24
	pc := kMuted
	if points > 0 {
		pc = kGold
		a.kGlow(x+W-60-cw/2, y+52, cw/2+10, withAlpha(kGold, .12))
	}
	a.kRound(x+W-48-cw, y+40, cw, 24, 12, mPanel)
	a.kBorder(x+W-48-cw, y+40, cw, 24, 12, withAlpha(pc, .5))
	a.kTextC(0, label, x+W-48-cw, y+40+(24-a.kFontH(0))/2, cw, pc)

	// Close.
	cx, cy, cs := ui.SkillBookCloseRect()
	hot := inside(cx, cy, cs, cs)
	ccx, ccy := x+cx+cs/2, y+cy+cs/2
	a.kCircle(ccx, ccy, 11, [4]float32{1, 1, 1, map[bool]float32{true: .14, false: .06}[hot]})
	lc := kMuted
	if hot {
		lc = kText
	}
	a.kLine(float32(ccx-4), float32(ccy-4), float32(ccx+4), float32(ccy+4), 2, lc)
	a.kLine(float32(ccx+4), float32(ccy-4), float32(ccx-4), float32(ccy+4), 2, lc)

	// Category tabs down the left edge.
	for i := 0; i < 4; i++ {
		ty := y + 70 + i*62
		on := i == category
		h := inside(0, 70+i*62, 32, 58)
		bg := [4]float32{1, 1, 1, .04}
		if on {
			bg = withAlpha(mCyan, .28)
		} else if h {
			bg = [4]float32{1, 1, 1, .10}
		}
		a.kRound(x+4, ty, 28, 56, 10, bg)
		if on {
			a.kRound(x+4, ty+12, 3, 32, 1, mCyan)
		}
		c := kMuted
		if on {
			c = kText
		}
		a.kTextC(1, skillTabNames[i], x+4, ty+28-a.kFontH(1)/2, 28, c)
	}

	// Rows.
	for row := 0; row < ui.SkillBookRows; row++ {
		rx, ry, _ := ui.SkillBookRow(row)
		if offset+row >= count {
			a.kRound(x+rx-4, y+ry-4, 252, 40, 10, [4]float32{1, 1, 1, .02})
			continue
		}
		bg := withAlpha(mPanel, .85)
		if inside(rx-4, ry-4, 252, 40) {
			bg = mPanel2
		}
		a.kRound(x+rx-4, y+ry-4, 252, 40, 10, bg)
		a.kRound(x+rx-1, y+ry-1, 34, 34, 8, [4]float32{0, 0, 0, .4})
	}

	// Scroll bar.
	a.kRound(x+305, y+70, 6, 392, 3, [4]float32{1, 1, 1, .06})
	th := 392
	ty := y + 70
	if count > ui.SkillBookRows {
		th = max(40, 392*ui.SkillBookRows/count)
		ty += (392 - th) * offset / (count - ui.SkillBookRows)
	}
	a.kRound(x+305, ty, 6, th, 3, withAlpha(mCyan, .7))
}
