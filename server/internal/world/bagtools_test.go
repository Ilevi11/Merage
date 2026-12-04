package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestSortedBagsMergesOrdersAndKeepsLockedBags(t *testing.T) {
	items := []db.Item{
		{UID: 1, Bag: 1, Slot: 5, Type: 100, TypeID: 1, Count: 3},
		{UID: 2, Bag: 1, Slot: 9, Type: 16, TypeID: 7, Count: 1},
		{UID: 3, Bag: 2, Slot: 0, Type: 100, TypeID: 1, Count: 4},
		{UID: 4, Bag: 3, Slot: 7, Type: 1, TypeID: 2, Count: 1},   // locked bag 3
		{UID: 5, Bag: 0, Slot: 5, Type: 1, TypeID: 9, Count: 1},   // equipped
		{UID: 6, Bag: 4, Slot: 23, Type: 25, TypeID: 1, Count: 1}, // unlocked bag 4
	}
	stack := func(t, id uint8) uint16 {
		if t == 100 {
			return 255
		}
		return 1
	}
	out := sortedBags(items, 1<<2, stack)
	byUID := map[int64]db.Item{}
	for _, it := range out {
		byUID[it.UID] = it
	}
	if len(out) != 5 {
		t.Fatalf("stacks were not merged: %d items", len(out))
	}
	if it := byUID[1]; it.Count != 7 {
		t.Fatalf("merged potion %+v", it)
	}
	if it := byUID[4]; it.Bag != 3 || it.Slot != 7 {
		t.Fatalf("locked bag moved: %+v", it)
	}
	if it := byUID[5]; it.Bag != 0 || it.Slot != 5 {
		t.Fatalf("equipment moved: %+v", it)
	}
	// unlocked bags are filled in order 1, 2, 4, 5 by type: 16, 25, 100
	want := map[int64][2]uint8{2: {1, 0}, 6: {1, 1}, 1: {1, 2}}
	for uid, pos := range want {
		if it := byUID[uid]; it.Bag != pos[0] || it.Slot != pos[1] {
			t.Fatalf("uid %d at %d/%d, want %v", uid, it.Bag, it.Slot, pos)
		}
	}
}
