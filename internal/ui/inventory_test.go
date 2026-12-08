package ui

import "testing"

func TestInventoryCellsAndGaps(t *testing.T) {
	for _, tc := range []struct {
		bag, slot  uint8
		x, y, size int
	}{
		{1, 0, 51, 436, 48}, {5, 23, 321, 598, 48},
		{0, 0, 16, 60, 40}, {0, 5, 364, 60, 40}, {0, 8, 96, 342, 36}, {0, 13, 364, 290, 40},
		{0, 14, 364, 244, 40}, {0, 15, 16, 290, 40}, {0, 16, 364, 198, 40},
	} {
		x, y, size, ok := InventoryCell(tc.bag, tc.slot)
		if !ok || x != tc.x || y != tc.y || size != tc.size {
			t.Fatalf("cell %d/%d=%d,%d,%d", tc.bag, tc.slot, x, y, size)
		}
		// Equipment is always visible, regardless of the selected bag.
		bag := tc.bag
		if bag == 0 {
			bag = 3
		}
		key, ok := InventoryHit(x+size-1, y+size-1, bag)
		if !ok || key != [2]uint8{tc.bag, tc.slot} {
			t.Fatalf("hit=%v %v", key, ok)
		}
	}
	for _, p := range [][2]int{{100, 436}, {51, 485}, {380, 600}, {120, 120}, {60, 60}} {
		if _, ok := InventoryHit(p[0], p[1], 1); ok {
			t.Fatalf("gap %v selected an item", p)
		}
	}
	if _, _, _, ok := InventoryCell(0, 17); ok {
		t.Fatal("invented equipment slot")
	}
	if _, _, _, ok := InventoryCell(1, 24); ok {
		t.Fatal("invented bag slot")
	}
	// No equipment cell overlaps another or the preview opening.
	r := InventoryPreviewRect
	for i, a := range equipmentCells {
		for j, b := range equipmentCells {
			if i != j && a[0] < b[0]+b[2] && b[0] < a[0]+a[2] && a[1] < b[1]+b[2] && b[1] < a[1]+a[2] {
				t.Fatalf("cells %d and %d overlap", i, j)
			}
		}
		if a[0] < r[0]+r[2] && r[0] < a[0]+a[2] && a[1] < r[1]+r[3] && r[1] < a[1]+a[2] {
			t.Fatalf("cell %d covers the preview", i)
		}
	}
}

func TestInventoryToolsAndLocks(t *testing.T) {
	if InventoryTool(20, 670) != InventoryToolSort || InventoryTool(60, 670) != InventoryToolTrash || InventoryTool(120, 670) != InventoryToolNone {
		t.Fatal("tool buttons")
	}
	for bag := range 5 {
		x, y, size := inventoryLockRect(bag)
		if InventoryLock(x+size/2, y+size/2) != bag {
			t.Fatalf("lock %d", bag)
		}
	}
	if InventoryLock(30, 400) != -1 {
		t.Fatal("tab body is not a lock")
	}
}
