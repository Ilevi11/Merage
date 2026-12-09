package app

import "fmt"

// GX character sheet frame: the native status window's values and
// allocation buttons stay where they are; this draws the panel, labels,
// bars and window buttons under them in the GX menu style.

func (a *App) drawStatusFrame(w, h int) {
	v := a.statusUI
	st := a.statusState()
	x, y, W, mx, closeR, expandR := v.GXLayout(w, h)
	H := 486
	in := func(r [4]int) bool {
		return a.lastMouseX >= r[0] && a.lastMouseX < r[0]+r[2] && a.lastMouseY >= r[1] && a.lastMouseY < r[1]+r[3]
	}

	a.kShadowBox(x, y, W, H, 1)
	a.kRound(x, y, W, H, 16, mBg)
	a.kVGrad(x, y, W, 150, withAlpha(mCyan, .06), true)
	a.kBorder(x, y, W, H, 16, withAlpha(mCyan, .22))

	// Header: accent, title, name and level.
	a.kRound(mx+16, y+16, 3, 16, 1, mCyan)
	a.kSpaced(1, "CHARACTER", mx+26, y+14+(20-a.kFontH(1))/2, kText)
	name := a.adminSelfName()
	slot, _ := a.selfSlot()
	a.kText(0, a.kFit(0, fmt.Sprintf("%s  •  Lv %d", name, slot.Level), 220), mx+16, y+40, mSilver)

	// Close.
	hot := in(closeR)
	cx, cy := closeR[0]+closeR[2]/2, closeR[1]+closeR[3]/2
	a.kCircle(cx, cy, 11, [4]float32{1, 1, 1, map[bool]float32{true: .14, false: .06}[hot]})
	lc := kMuted
	if hot {
		lc = kText
	}
	a.kLine(float32(cx-4), float32(cy-4), float32(cx+4), float32(cy+4), 2, lc)
	a.kLine(float32(cx+4), float32(cy-4), float32(cx-4), float32(cy+4), 2, lc)

	// Value wells and labels.
	well := func(vx, vy, vw int) {
		a.kRound(vx-2, vy-2, vw+4, 19, 6, [4]float32{0, 0, 0, .32})
	}
	label := func(t string, lx, ly int) {
		a.kText(0, t, lx, ly+(15-a.kFontH(0))/2, kMuted)
	}
	section := func(t string, sy int) {
		a.kSpaced(0, t, mx+14, sy, withAlpha(mSilver, .65))
		lw := a.kSpacedWidth(0, t)
		a.kRect(mx+22+lw, sy+a.kFontH(0)/2, 256-lw-22, 1, mLine)
	}
	L, R := mx+73, mx+188
	section("PROFILE", y+60)
	label("Class", mx+14, y+79)
	well(L, y+79, 68)
	label("Title", mx+14, y+99)
	well(L, y+99, 183)
	label("EXP", mx+14, y+132)
	xp := float32(0)
	if d := st.Details; d.NextExp > d.PrevExp {
		xp = float32(d.Exp-min(d.Exp, d.PrevExp)) / float32(d.NextExp-d.PrevExp)
	}
	well(L, y+132, 183)
	a.kBar(L, y+146, 183, 4, xp, mCyan)

	section("ATTRIBUTES", y+156)
	for i, n := range []string{"STR", "REC", "INT", "WIS", "DEX", "LUC"} {
		col, row := i/3, i%3
		lx := mx + 14 + col*(188-73)
		label(n, lx+col*20, y+172+row*20)
		well([2]int{L, R}[col], y+172+row*20, 68)
	}
	label("Points", mx+14+115, y+232)
	well(R, y+232, 68)
	if st.Points > 0 {
		a.kGlow(R+34, y+239, 40, withAlpha(kGold, .12))
	}

	section("COMBAT", y+250)
	pools := []struct {
		n    string
		c    [4]float32
		v, m uint32
	}{{"HP", kRed, st.HP, st.Details.MaxHP}, {"MP", mCyan, st.MP, st.Details.MaxMP}, {"SP", kGold, st.SP, st.Details.MaxSP}}
	for i, p := range pools {
		ry := y + 265 + i*20
		label(p.n, mx+14, ry)
		f := float32(0)
		if p.m > 0 {
			f = float32(p.v) / float32(p.m)
		}
		a.kRound(L-2, ry-2, 72, 19, 6, withAlpha(p.c, .12))
		a.kRound(L-2, ry-2, int(72*min(f, 1)), 19, 6, withAlpha(p.c, .35))
	}
	for i, n := range []string{"Attack", "Magic", "Defense", "Resist"} {
		label(n, mx+144, y+265+i*20)
		well(R, y+265+i*20, 68)
	}
	label("Element", mx+14, y+325)
	well(L, y+325, 68)
	label("Atk speed", mx+14, y+345)
	well(mx+92, y+345, 96)
	label("Move speed", mx+14, y+365)
	well(mx+92, y+365, 96)

	section("PVP RECORD", y+388)
	for i, n := range []string{"Kills", "Deaths", "Wins", "Losses"} {
		col := i % 2
		label(n, mx+14+col*130, y+405+i/2*20)
		well([2]int{L, R}[col], y+405+i/2*20, 68)
	}

	// Allocation panel (expanded) or the side handle that opens it.
	if v.Expanded {
		a.kRound(x+8, y+56, 124, 250, 12, withAlpha(mPanel, .85))
		a.kBorder(x+8, y+56, 124, 250, 12, withAlpha(kGold, .35))
		a.kSpaced(0, "ALLOCATE", x+18, y+66, kGold)
		label("Left", x+18, y+102)
		well(x+78, y+102, 68)
		for i, n := range []string{"STR", "REC", "INT", "WIS", "DEX", "LUC"} {
			label(n, x+18, y+131+i*20)
			well(x+51, y+131+i*20, 30)
		}
	} else {
		r := expandR
		hot := in(r)
		a.kRound(r[0]-6, r[1], 12, r[3], 6, withAlpha(mCyan, map[bool]float32{true: .45, false: .2}[hot]))
		if st.Points > 0 {
			a.kGlow(r[0], r[1]+r[3]/2, 22, withAlpha(kGold, .3))
		}
	}
}
