package app

import "github.com/Spelunkern/Shaiya-GX/internal/ui"

// drawQuestFrame is the GX quest journal chrome under the native text.
func (a *App) drawQuestFrame(w, h, count, offset, selected int, ready []bool) {
	x, y := a.questUI.Origin(w, h)
	W, H := ui.QuestWidth, ui.QuestHeight
	mx, my := a.lastMouseX-x, a.lastMouseY-y
	inside := func(rx, ry, rw, rh int) bool { return mx >= rx && mx < rx+rw && my >= ry && my < ry+rh }

	a.kShadowBox(x, y, W, H, 1)
	a.kRound(x, y, W, H, 16, mBg)
	a.kVGrad(x, y, W, 150, withAlpha(mCyan, .06), true)
	a.kBorder(x, y, W, H, 16, withAlpha(mCyan, .22))
	a.kRound(x+18, y+16, 3, 16, 1, mCyan)
	a.kSpaced(1, "QUEST JOURNAL", x+28, y+14+(20-a.kFontH(1))/2, kText)

	// Close.
	ccx, ccy := x+480+11, y+7+11
	hot := inside(480, 7, 22, 22)
	a.kCircle(ccx, ccy, 11, [4]float32{1, 1, 1, map[bool]float32{true: .14, false: .06}[hot]})
	lc := kMuted
	if hot {
		lc = kText
	}
	a.kLine(float32(ccx-4), float32(ccy-4), float32(ccx+4), float32(ccy+4), 2, lc)
	a.kLine(float32(ccx+4), float32(ccy-4), float32(ccx-4), float32(ccy+4), 2, lc)

	card := func(cx, cy, cw, ch int, title string) {
		a.kRound(x+cx, y+cy, cw, ch, 12, withAlpha(mPanel, .85))
		a.kBorder(x+cx, y+cy, cw, ch, 12, mLine)
		if title != "" {
			a.kSpaced(0, title, x+cx+12, y+cy-a.kFontH(0)-4, withAlpha(mSilver, .65))
		}
	}
	// Quest list.
	card(12, 56, 228, 240, "ACTIVE QUESTS")
	for i := 0; i < ui.QuestRows && offset+i < count; i++ {
		ry := 65 + i*31 - 7
		on := offset+i == selected
		if on {
			a.kRound(x+18, y+ry, 216, 28, 8, withAlpha(mCyan, .22))
			a.kRound(x+18, y+ry+6, 3, 16, 1, mCyan)
		} else if inside(18, ry, 216, 28) {
			a.kRound(x+18, y+ry, 216, 28, 8, [4]float32{1, 1, 1, .06})
		}
		dot := kFaint
		if offset+i < len(ready) && ready[offset+i] {
			dot = kGreen
			a.kGlow(x+34, y+ry+14, 10, withAlpha(kGreen, .35))
		}
		a.kCircle(x+34, y+ry+14, 4, dot)
	}
	if count == 0 {
		a.kTextC(0, "No active quests", x+12, y+160, 228, kFaint)
	}
	a.slimScroll(x+230, y+62, 228, count, ui.QuestRows, offset)

	// Objectives and details.
	card(12, 318, 228, 132, "OBJECTIVES")
	card(266, 56, 232, 396, "DETAILS")
	if selected >= 0 {
		a.kRect(x+278, y+96, 208, 1, mLine)
	} else {
		a.kTextC(0, "Select a quest", x+266, y+240, 232, kFaint)
	}
}

// slimScroll draws a thin GX scroll bar for a list.
func (a *App) slimScroll(x, y, h, count, visible, offset int) {
	if count <= visible {
		return
	}
	a.kRound(x, y, 4, h, 2, [4]float32{1, 1, 1, .06})
	th := max(24, h*visible/count)
	ty := y + (h-th)*offset/max(1, count-visible)
	a.kRound(x, ty, 4, th, 2, withAlpha(mCyan, .7))
}
