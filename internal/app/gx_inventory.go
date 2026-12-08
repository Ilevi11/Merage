package app

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX inventory frame, in the style of the GX menu. The hit layout lives in
// ui (InventoryCell, InventoryTabRect, InventoryTool, ...); this draws the
// chrome under the item icons that drawInventory adds on top.

var equipmentNames = [...]string{"Helmet", "Armor", "Pants", "Gloves", "Boots", "Weapon", "Shield", "Cape",
	"Necklace", "Ring", "Ring", "Bracelet", "Bracelet", "Mount", "Pet", "Costume", "Wings"}

var bagNames = [...]string{"I", "II", "III", "IV", "V"}

func (a *App) drawInventoryFrame(x, y int, bag uint8, money uint32, locked uint8, free int) {
	W, H := ui.InventoryWidth, ui.InventoryHeight
	mx, my := a.lastMouseX-x, a.lastMouseY-y
	inside := func(rx, ry, rw, rh int) bool { return mx >= rx && mx < rx+rw && my >= ry && my < ry+rh }

	// Body.
	a.kShadowBox(x, y, W, H, 1)
	a.kRound(x, y, W, H, 16, mBg)
	a.kVGrad(x, y, W, 160, withAlpha(mCyan, .06), true)
	a.kBorder(x, y, W, H, 16, withAlpha(mCyan, .22))

	// Header.
	a.kRound(x+18, y+20, 3, 16, 1, mCyan)
	a.kSpaced(1, "INVENTORY", x+30, y+18+(20-a.kFontH(1))/2, kText)
	cx, cy, cs := ui.InventoryCloseRect()
	hot := inside(cx, cy, cs, cs)
	a.kCircle(x+cx+cs/2, y+cy+cs/2, cs/2, [4]float32{1, 1, 1, map[bool]float32{true: .14, false: .06}[hot]})
	lc := kMuted
	if hot {
		lc = kText
	}
	a.kLine(float32(x+cx+9), float32(y+cy+9), float32(x+cx+cs-9), float32(y+cy+cs-9), 2, lc)
	a.kLine(float32(x+cx+cs-9), float32(y+cy+9), float32(x+cx+9), float32(y+cy+cs-9), 2, lc)

	// Equipment card and the preview stage.
	a.kRound(x+10, y+52, W-20, 334, 14, withAlpha(mPanel, .85))
	a.kBorder(x+10, y+52, W-20, 334, 14, mLine)
	r := ui.InventoryPreviewRect
	a.kRound(x+r[0], y+r[1], r[2], r[3], 12, [4]float32{.02, .03, .05, .9})
	a.kVGrad(x+r[0], y+r[1]+r[3]/2, r[2], r[3]/2, withAlpha(mCyan, .08), false)
	a.kGlow(x+r[0]+r[2]/2, y+r[1]+r[3]-22, r[2]/2, withAlpha(mCyan, .10))
	a.kRound(x+r[0]+r[2]/2-70, y+r[1]+r[3]-26, 140, 10, 5, withAlpha(mCyan, .10))
	a.kBorder(x+r[0], y+r[1], r[2], r[3], 12, mLine)

	// Equipment slots.
	for slot := uint8(0); slot < uint8(len(equipmentNames)); slot++ {
		sx, sy, size, ok := ui.InventoryCell(0, slot)
		if !ok {
			continue
		}
		_, filled := a.state.Inventory[[2]uint8{0, slot}]
		a.gxSlot(x+sx, y+sy, size, filled, inside(sx, sy, size, size))
		if !filled {
			label := equipmentNames[slot]
			if size < 40 {
				label = string([]rune(label)[:1])
			}
			a.kTextC(0, a.kFit(0, label, size-4), x+sx, y+sy+(size-a.kFontH(0))/2, size, withAlpha(kFaint, .8))
		}
	}

	// Bag tabs with their sort locks.
	for b := 0; b < 5; b++ {
		tx, ty, tw, th := ui.InventoryTabRect(b)
		active := uint8(b+1) == bag
		hot := inside(tx, ty, tw, th)
		switch {
		case active:
			a.kRound(x+tx, y+ty, tw, th, th/2, withAlpha(mCyan, .85))
		case hot:
			a.kRound(x+tx, y+ty, tw, th, th/2, [4]float32{1, 1, 1, .10})
		default:
			a.kRound(x+tx, y+ty, tw, th, th/2, withAlpha(mPanel2, .9))
		}
		tc := mSilver
		if active {
			tc = [4]float32{.03, .06, .1, 1}
		}
		a.kTextC(1, bagNames[b], x+tx, y+ty+(th-a.kFontH(1))/2, tw-16, tc)
		lx, ly, ls := ui.InventoryLockRect(b)
		lockC := withAlpha(tc, .35)
		if locked&(1<<b) != 0 {
			lockC = tc
			if !active {
				lockC = kGold
			}
		}
		a.kLock(x+lx+ls/2, y+ly+ls/2, ls, lockC)
	}

	// Bag grid.
	for slot := uint8(0); slot < ui.InventoryBagSlots; slot++ {
		sx, sy, size, _ := ui.InventoryCell(max(bag, 1), slot)
		_, filled := a.state.Inventory[[2]uint8{max(bag, 1), slot}]
		a.gxSlot(x+sx, y+sy, size, filled, inside(sx, sy, size, size))
	}

	// Footer: sort, trash, free slots and gold.
	a.kRect(x+16, y+H-54, W-32, 1, mLine)
	for tool := ui.InventoryToolSort; tool <= ui.InventoryToolTrash; tool++ {
		tx, ty, ts := ui.InventoryToolRect(tool)
		hot := inside(tx, ty, ts, ts)
		bg := withAlpha(mPanel2, .9)
		if hot {
			bg = mix(mPanel2, withAlpha(mCyan, .5), .4)
		}
		a.kRound(x+tx, y+ty, ts, ts, 8, bg)
		a.kBorder(x+tx, y+ty, ts, ts, 8, mLine)
		c := mSilver
		ccx, ccy := float32(x+tx+ts/2), float32(y+ty+ts/2)
		if tool == ui.InventoryToolSort {
			for i, l := range []float32{12, 9, 6} {
				yy := ccy - 5 + float32(i)*5
				a.kLine(ccx-6, yy, ccx-6+l, yy, 2, c)
			}
		} else {
			a.kLine(ccx-7, ccy-5, ccx+7, ccy-5, 2, c)
			a.kLine(ccx-2, ccy-8, ccx+2, ccy-8, 2, c)
			a.kLine(ccx-5, ccy-3, ccx-4, ccy+7, 2, c)
			a.kLine(ccx+5, ccy-3, ccx+4, ccy+7, 2, c)
			a.kLine(ccx-4, ccy+7, ccx+4, ccy+7, 2, c)
		}
	}
	if free >= 0 {
		a.kText(0, fmt.Sprintf("%d / %d slots free", free, 5*ui.InventoryBagSlots), x+92, y+H-34, kMuted)
	}
	gold := ui.GoldText(money)
	gw := a.kWidth(1, gold)
	a.kCircle(x+W-26-gw-12, y+H-28, 8, kGold)
	a.kCircle(x+W-26-gw-12, y+H-28, 4, [4]float32{.6, .4, .1, 1})
	a.kTextR(1, gold, x+W-18, y+H-28-a.kFontH(1)/2, kGold)
}

// gxSlot draws an item cell.
func (a *App) gxSlot(x, y, size int, filled, hot bool) {
	bg := [4]float32{.015, .022, .04, .9}
	border := mLine
	if filled {
		bg = withAlpha(mPanel2, .95)
		border = withAlpha(mCyan, .22)
	}
	if hot {
		border = withAlpha(mCyan, .85)
		a.kGlow(x+size/2, y+size/2, size, withAlpha(mCyan, .10))
	}
	a.kRound(x, y, size, size, 8, bg)
	a.kBorder(x, y, size, size, 8, border)
}
