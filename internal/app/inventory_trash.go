package app

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX inventory tools: the trash window beside the inventory (items dragged
// into it are deleted after a confirmation) and the sort button, which sorts
// every bag whose tab lock is open.

const (
	trashWidth, trashHeight = 200, 150
	trashSlots              = 10
)

type trashView struct {
	open       bool
	staged     [][2]uint8
	snapshot   map[[2]uint8]proto.InventoryItem
	confirm    *ui.Message
	confirming bool
	tex        *render.Texture
	loaded     bool
}

func trashCell(i int) (x, y, size int) { return 16 + (i%5)*36, 32 + (i/5)*38, 32 }

var trashButtons = [2][4]int{{28, 118, 60, 20}, {112, 118, 60, 20}} // delete, cancel

func (a *App) trashOrigin(w, h int) (int, int) {
	x, y := a.inventoryUI.Origin(w, h)
	tx := x - trashWidth - 6
	if tx < 0 {
		tx = min(x+ui.InventoryWidth+6, max(0, w-trashWidth))
	}
	return tx, y + 283
}

// trashValid drops staged items that moved, changed or left the bags.
func (a *App) trashValid() {
	t := &a.trash
	kept := t.staged[:0]
	for _, key := range t.staged {
		if it, ok := a.state.Inventory[key]; ok && key[0] != 0 && it == t.snapshot[key] {
			kept = append(kept, key)
		} else {
			delete(t.snapshot, key)
		}
	}
	t.staged = kept
}

func (a *App) trashStaged(key [2]uint8) bool {
	for _, k := range a.trash.staged {
		if k == key {
			return true
		}
	}
	return false
}

// trashDrop stages a dragged bag item when it is released over the window.
func (a *App) trashDrop(in *platform.Input, w, h int, key [2]uint8) bool {
	t := &a.trash
	if !t.open {
		return false
	}
	x, y := a.trashOrigin(w, h)
	if !pointInside(in, x, y, trashWidth, trashHeight) {
		return false
	}
	it, ok := a.state.Inventory[key]
	if key[0] == 0 || !ok || a.trashStaged(key) || len(t.staged) >= trashSlots {
		return true
	}
	if t.snapshot == nil {
		t.snapshot = map[[2]uint8]proto.InventoryItem{}
	}
	t.staged, t.snapshot[key] = append(t.staged, key), it
	return true
}

func (a *App) toggleTrash() {
	t := &a.trash
	t.open = !t.open
	if !t.open {
		t.staged, t.snapshot, t.confirming = nil, nil, false
	}
}

// updateTrash owns the pointer over the trash window and its confirmation.
func (a *App) updateTrash(in *platform.Input, w, h int) bool {
	t := &a.trash
	if !t.open {
		return false
	}
	a.trashValid()
	if t.confirming && t.confirm != nil {
		switch t.confirm.Update(in, w, h) {
		case ui.MessageOK:
			t.confirming = false
			if a.world != nil && len(t.staged) > 0 && !a.state.Self.Dead {
				if err := a.world.Send(proto.ItemDestroyPacket(t.staged)); err != nil {
					a.backToLoginID(12131)
					return true
				}
			}
			t.staged, t.snapshot = nil, nil
		case ui.MessageCancel:
			t.confirming = false
		}
		return true
	}
	x, y := a.trashOrigin(w, h)
	if !pointInside(in, x, y, trashWidth, trashHeight) {
		return false
	}
	if in.Clicked {
		mx, my := in.MouseX-x, in.MouseY-y
		for i := range t.staged {
			cx, cy, size := trashCell(i)
			if mx >= cx && mx < cx+size && my >= cy && my < cy+size {
				delete(t.snapshot, t.staged[i])
				t.staged = append(t.staged[:i:i], t.staged[i+1:]...)
				return true
			}
		}
		for i, b := range trashButtons {
			if mx < b[0] || mx >= b[0]+b[2] || my < b[1] || my >= b[1]+b[3] {
				continue
			}
			if i == 1 {
				a.toggleTrash()
				return true
			}
			if len(t.staged) > 0 {
				if t.confirm == nil {
					t.confirm, _ = ui.NewMessage(a)
				}
				if t.confirm != nil {
					t.confirm.Open(fmt.Sprintf("Delete %d item(s) forever?", len(t.staged)), true)
					t.confirming = true
				}
			}
			return true
		}
	}
	return in.Pressed || in.Clicked || in.MouseDown || in.RightPressed
}

func (a *App) drawTrash(w, h int) {
	t := &a.trash
	if !t.open {
		return
	}
	if !t.loaded {
		t.loaded = true
		t.tex, _ = a.Interface("gx_trash.png")
	}
	x, y := a.trashOrigin(w, h)
	if t.tex != nil {
		a.sprites.Draw(t.tex, float32(x), float32(y), trashWidth, trashHeight, 0, 0, 1, 1, white)
	} else {
		a.sprites.Draw(a.white, float32(x), float32(y), trashWidth, trashHeight, 0, 0, 1, 1, [4]float32{.08, .08, .1, .92})
		a.font.Draw(a.sprites, "Trash", x+80, y+6, white, 100)
		a.font.Draw(a.sprites, "Delete", x+trashButtons[0][0]+12, y+trashButtons[0][1]+3, white, 60)
		a.font.Draw(a.sprites, "Cancel", x+trashButtons[1][0]+12, y+trashButtons[1][1]+3, white, 60)
	}
	for i, key := range t.staged {
		it := a.state.Inventory[key]
		cx, cy, size := trashCell(i)
		if d := a.itemsItem(it.Type, it.TypeID); d != nil {
			a.drawItemIcon(d, x+cx, y+cy, size, white, &it)
		}
		if a.itemCount(it.Type, it.TypeID, it.Count) > 0 {
			text := fmt.Sprint(it.Count)
			a.font.DrawOutlined(a.sprites, text, x+cx+size-a.font.Width(text), y+cy+size-14, white)
		}
	}
	if t.confirming && t.confirm != nil {
		t.confirm.Draw(a.sprites, a.font, w, h)
	}
}

// inventoryTools handles the sort and trash buttons and the bag-tab locks.
func (a *App) inventoryTools(in *platform.Input, w, h int) bool {
	if !in.Clicked {
		return false
	}
	x, y := a.inventoryUI.Origin(w, h)
	mx, my := in.MouseX-x, in.MouseY-y
	if bag := ui.InventoryLock(mx, my); bag >= 0 && a.gameMenu != nil {
		a.gameMenu.Settings.BagLock ^= 1 << bag
		a.saveClientSettings()
		return true
	}
	switch ui.InventoryTool(mx, my) {
	case ui.InventoryToolTrash:
		a.toggleTrash()
		return true
	case ui.InventoryToolSort:
		if a.world == nil || a.state.Self.Dead || a.inventory.pending || a.shop.pending {
			return true
		}
		a.trash.staged, a.trash.snapshot = nil, nil
		if err := a.world.Send(proto.BagSortPacket(a.bagLocks())); err != nil {
			a.backToLoginID(12128)
		}
		return true
	}
	return false
}

func (a *App) bagLocks() uint8 {
	if a.gameMenu == nil {
		return 0
	}
	return uint8(a.gameMenu.Settings.BagLock & 0x1f)
}

func (a *App) freeBagSlots() int {
	used := 0
	for key := range a.state.Inventory {
		if key[0] >= 1 && key[0] <= 5 {
			used++
		}
	}
	return 5*ui.InventoryBagSlots - used
}
