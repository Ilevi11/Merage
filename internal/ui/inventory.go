package ui

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const InventoryWidth, InventoryHeight = 256, 486
const InventoryBagSlots = 24

// Original slots: Game.exe 0x4f6750, table 0x70a2f8 (14 position pairs).
// GX moves them into side columns and adds the EP6 cosmetic slots 14-16
// (pet, costume, wings); slot coordinates match the GX inventory art.
// GX layout: armour + costume on the left, weapon/shield/cape + wings, pet and
// mount on the right (28px), accessories in a row under the preview (20px).
var equipmentCells = [...][3]int{
	{16, 50, 28}, {16, 83, 28}, {16, 116, 28}, {16, 149, 28}, {16, 182, 28}, // helmet..boots
	{212, 50, 28}, {212, 83, 28}, {212, 116, 28}, // weapon, shield, cape
	{58, 224, 20}, {88, 224, 20}, {118, 224, 20}, {148, 224, 20}, {178, 224, 20}, // necklace, rings, bracelets
	{212, 215, 28},                                // mount
	{212, 182, 28}, {16, 215, 28}, {212, 149, 28}, // pet, costume, wings
}

func InventoryToolRect(tool int) (x, y, size int) {
	if tool <= InventoryToolNone || tool >= len(inventoryTools) {
		return
	}
	t := inventoryTools[tool]
	return t[0], t[1], t[2]
}

// InventoryPreviewRect is the character preview opening (x, y, width, height).
var InventoryPreviewRect = [4]int{48, 46, 160, 174}

// GX inventory tools at the bottom of the frame and the lock on every bag tab.
const (
	InventoryToolNone = iota
	InventoryToolSort
	InventoryToolTrash
)

var inventoryTools = [...][3]int{{}, {14, 451, 24}, {42, 451, 24}}

// InventoryTool identifies the sort or trash button under a frame position.
func InventoryTool(x, y int) int {
	for i := InventoryToolSort; i < len(inventoryTools); i++ {
		t := inventoryTools[i]
		if x >= t[0] && x < t[0]+t[2] && y >= t[1] && y < t[1]+t[2] {
			return i
		}
	}
	return InventoryToolNone
}

func inventoryLockRect(bag int) (x, y, size int) { return 11 + bag*47 + 31, 257, 14 }

// InventoryLock identifies the lock of a bag tab (0-4) under a frame position.
func InventoryLock(x, y int) int {
	for bag := range 5 {
		lx, ly, size := inventoryLockRect(bag)
		if x >= lx && x < lx+size && y >= ly && y < ly+size {
			return bag
		}
	}
	return -1
}

// cosmeticLabels name the cosmetic slots while they are empty.
var cosmeticLabels = [...]string{"Pet", "Costume", "Wings"}

// InventoryOrigin is the default anchor before the player moves the frame.
func InventoryOrigin(w, h int) (int, int) {
	return max(0, w-InventoryWidth-16), min(82, max(0, h-InventoryHeight))
}

func InventoryCell(bag, slot uint8) (x, y, size int, ok bool) {
	if bag == 0 {
		if int(slot) >= len(equipmentCells) {
			return
		}
		p := equipmentCells[slot]
		return p[0], p[1], p[2], true
	}
	if bag > 5 || slot >= InventoryBagSlots {
		return
	}
	return 15 + int(slot%6)*39, 283 + int(slot/6)*39, 32, true
}
func InventoryHit(mx, my int, bag uint8) ([2]uint8, bool) {
	for _, b := range []uint8{0, bag} {
		for slot := uint8(0); slot < InventoryBagSlots; slot++ {
			x, y, size, ok := InventoryCell(b, slot)
			if ok && mx >= x && mx < x+size && my >= y && my < y+size {
				return [2]uint8{b, slot}, true
			}
		}
	}
	return [2]uint8{}, false
}

// Inventory uses 0x4f4210's original atlases and 0x4f6750's grid/gold layout.
// Close art is the common native 22px control, also used by the Phoenix reference.
type Inventory struct {
	Position    WindowPosition
	DockOrigin  func(w, h int) (x, y int, active bool)
	frame, bag  *render.Texture
	lock        *render.Texture // GX lock icons (closed, open); optional
	gxTabs      *render.Texture // GX bag tabs: 5 numerals x (normal, hover, active); optional
	tabs        [2]*render.Texture
	close       Button
	hover, held int
}

func NewInventory(t Textures) (*Inventory, error) {
	ld := &loader{t: t}
	v := &Inventory{frame: ld.get("inven.png"), bag: ld.get("inven_bag.png"), hover: -1, held: -1}
	v.tabs = [2]*render.Texture{ld.get("inven_button1.png"), ld.get("inven_button2.png")}
	v.close = nativeClose(ld.get("talk1_close_button.png"), 231, 8)
	if tex, err := t.Interface("gx_inven_lock.png"); err == nil {
		v.lock = tex
	}
	if tex, err := t.Interface("gx_inven_tabs.png"); err == nil {
		v.gxTabs = tex
	}
	return v, ld.err
}
func (v *Inventory) Update(in *platform.Input, w, h int, bag uint8) (uint8, bool) {
	x, y := v.Origin(w, h)
	v.close.OriginX, v.close.OriginY = x, y
	closed := v.close.Update(in)
	v.hover = InventoryBagTab(in.MouseX-x, in.MouseY-y)
	if InventoryLock(in.MouseX-x, in.MouseY-y) >= 0 {
		v.hover = -1 // the tab's lock toggles, it does not open the bag
	}
	if in.Pressed {
		v.held = v.hover
	}
	if in.Clicked {
		if v.hover >= 0 && v.held == v.hover {
			bag = uint8(v.hover + 1)
		}
		v.held = -1
	}
	return bag, closed
}
func (v *Inventory) Draw(s render.QuadDrawer, f *Font, w, h int, bag uint8, money uint32, message string) {
	v.DrawTools(s, f, w, h, bag, money, 0, -1)
}

// DrawTools is Draw with the GX bag locks (bit per bag) and the free-slot
// count (negative hides it).
func (v *Inventory) DrawTools(s render.QuadDrawer, f *Font, w, h int, bag uint8, money uint32, locked uint8, free int) {
	x, y := v.Origin(w, h)
	s.Draw(v.frame, float32(x), float32(y), 256, 486, 0, 0, 1, 486.0/512, white)
	for i := 0; v.gxTabs != nil && i < 5; i++ {
		row := float32(0)
		switch {
		case uint8(i+1) == bag:
			row = 2
		case i == v.hover:
			row = 1
		}
		s.Draw(v.gxTabs, float32(x+11+i*47), float32(y+254), 48, 24, float32(i)/5, row/3, float32(i+1)/5, (row+1)/3, white)
	}
	for i := 0; v.gxTabs == nil && i < 5; i++ {
		selected := uint8(i+1) == bag
		sheet, dy, gx, gu := 1, 257, 16, float32(.5)
		if selected {
			sheet, dy, gx, gu = 0, 251, 14, 0
		}
		u := float32(0)
		if i == v.hover {
			u = .5
		}
		s.Draw(v.tabs[sheet], float32(x+11+i*47), float32(y+dy), 64, 32, u, float32(i)/8, u+.5, float32(i+1)/8, white)
		s.Draw(v.bag, float32(x+11+i*47+gx), float32(y+dy), 32, 32, gu, 0, gu+.5, 1, white)
	}
	if v.lock != nil {
		for b := range 5 {
			lx, ly, size := inventoryLockRect(b)
			u := float32(.5)
			tint := [4]float32{1, 1, 1, .55}
			if locked&(1<<b) != 0 {
				u, tint = 0, white
			}
			s.Draw(v.lock, float32(x+lx), float32(y+ly), float32(size), float32(size), u, 0, u+.5, 1, tint)
		}
	}
	if free >= 0 {
		text := fmt.Sprintf("%d/%d", free, 5*InventoryBagSlots)
		f.DrawScaled(s, text, float32(x+71), float32(y+457), .85, [4]float32{.8, .82, .86, 1}, 40)
	}
	v.close.OriginX, v.close.OriginY = x, y
	v.close.Draw(s)
	text := GoldText(money)
	f.Draw(s, text, x+234-f.Width(text), y+459, goldTint(money), 110)
}

func (v *Inventory) Origin(w, h int) (int, int) {
	x, y := InventoryOrigin(w, h)
	if v == nil {
		return x, y
	}
	if v.DockOrigin != nil {
		if dx, dy, active := v.DockOrigin(w, h); active {
			return dx, dy
		}
	}
	return v.Position.Origin(w, h, InventoryWidth, InventoryHeight, x, y)
}

// InventoryBagTab identifies native bag tabs for clicks and held-item drags.
func InventoryBagTab(x, y int) int {
	if y >= 251 && y < 279 && x >= 11 && x < 246 {
		return (x - 11) / 47
	}
	return -1
}

// commerceOrigin reserves space for a temporary inventory on the left.
func commerceOrigin(x, y, w, serviceWidth int) (int, int) {
	if w >= InventoryWidth+serviceWidth {
		x = max(x, InventoryWidth)
	}
	return x, y
}

// FreeAt reports whether a press at the absolute point is on empty frame
// background. Native 0x4f54e0 resolves item cells, bag tabs and the close
// control first and drags the whole 256x486 frame otherwise.
func (v *Inventory) FreeAt(mx, my, w, h int, bag uint8) bool {
	x, y := v.Origin(w, h)
	rx, ry := mx-x, my-y
	// Every bag page shares one cell layout, so the grid is never free.
	if _, ok := InventoryHit(rx, ry, max(bag, 1)); ok || InventoryBagTab(rx, ry) >= 0 ||
		InventoryTool(rx, ry) != InventoryToolNone || InventoryLock(rx, ry) >= 0 {
		return false
	}
	return !(rx >= 231 && rx < 253 && ry >= 8 && ry < 30) // native 22px close control
}

// DrawCosmeticSlots names the empty cosmetic slots (pet, costume, wings)
// inside their cells; filled reports whether an equipment slot holds an item.
func (v *Inventory) DrawCosmeticSlots(s render.QuadDrawer, f *Font, w, h int, filled func(slot uint8) bool) {
	x, y := v.Origin(w, h)
	for i, label := range cosmeticLabels {
		slot := uint8(14 + i)
		cx, cy, size, ok := InventoryCell(0, slot)
		if !ok || filled != nil && filled(slot) {
			continue
		}
		const scale = .62
		tw := float32(f.Width(label)) * scale
		f.DrawScaled(s, label, float32(x+cx)+(float32(size)-tw)/2, float32(y+cy+size/2-5), scale, [4]float32{.78, .8, .86, .9}, size)
	}
}
