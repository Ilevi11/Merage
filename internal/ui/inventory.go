package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const InventoryWidth, InventoryHeight = 420, 704
const InventoryBagSlots = 24

// Original slots: Game.exe 0x4f6750, table 0x70a2f8 (14 position pairs).
// GX moves them into side columns and adds the EP6 cosmetic slots 14-16
// (pet, costume, wings); slot coordinates match the GX inventory art.
// GX layout: armour + costume on the left, weapon/shield/cape + wings, pet and
// mount on the right (28px), accessories in a row under the preview (20px).
var equipmentCells = [...][3]int{
	{16, 60, 40}, {16, 106, 40}, {16, 152, 40}, {16, 198, 40}, {16, 244, 40}, // helmet..boots
	{364, 60, 40}, {364, 106, 40}, {364, 152, 40}, // weapon, shield, cape
	{96, 342, 36}, {144, 342, 36}, {192, 342, 36}, {240, 342, 36}, {288, 342, 36}, // necklace, rings, bracelets
	{364, 290, 40},                                // mount
	{364, 244, 40}, {16, 290, 40}, {364, 198, 40}, // pet, costume, wings
}

func InventoryToolRect(tool int) (x, y, size int) {
	if tool <= InventoryToolNone || tool >= len(inventoryTools) {
		return
	}
	t := inventoryTools[tool]
	return t[0], t[1], t[2]
}

// InventoryPreviewRect is the character preview opening (x, y, width, height).
var InventoryPreviewRect = [4]int{68, 60, 284, 270}

// GX inventory tools at the bottom of the frame and the lock on every bag tab.
const (
	InventoryToolNone = iota
	InventoryToolSort
	InventoryToolTrash
)

var inventoryTools = [...][3]int{{}, {16, 662, 30}, {52, 662, 30}}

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

// GX inventory: bag tabs at y 392 (72x32, 77 apart), a 6x4 grid of 48px
// cells from (51, 436), tools and gold in the footer.
const (
	invTabX, invTabY, invTabW, invTabH, invTabPitch = 20, 392, 72, 32, 77
	invGridX, invGridY, invCell, invGap             = 51, 436, 48, 6
)

// InventoryTabRect is the frame rectangle of bag tab 0-4.
func InventoryTabRect(bag int) (x, y, w, h int) {
	return invTabX + bag*invTabPitch, invTabY, invTabW, invTabH
}

// InventoryCloseRect is the close control of the frame.
func InventoryCloseRect() (x, y, size int) { return InventoryWidth - 42, 12, 28 }

// InventoryLockRect is the sort lock of bag tab 0-4.
func InventoryLockRect(bag int) (x, y, size int) { return inventoryLockRect(bag) }

func inventoryLockRect(bag int) (x, y, size int) {
	return invTabX + bag*invTabPitch + invTabW - 22, invTabY + 9, 14
}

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
	return invGridX + int(slot%6)*(invCell+invGap), invGridY + int(slot/6)*(invCell+invGap), invCell, true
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
	cx, cy, cs := InventoryCloseRect()
	v.close = nativeClose(ld.get("talk1_close_button.png"), cx, cy)
	v.close.HitW, v.close.HitH = cs, cs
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
	// GX: the frame, tabs, locks, tools and gold are drawn by the client in
	// the GX style (app.drawInventoryFrame); this keeps the hit layout only.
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
	for bag := range 5 {
		tx, ty, tw, th := InventoryTabRect(bag)
		if x >= tx && x < tx+tw && y >= ty && y < ty+th {
			return bag
		}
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
	cx, cy, cs := InventoryCloseRect()
	return !(rx >= cx && rx < cx+cs && ry >= cy && ry < cy+cs)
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
