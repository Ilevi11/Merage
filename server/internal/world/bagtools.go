package world

import (
	"cmp"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// GX inventory tools: the inventory's trash window (GXItemDestroy) and its
// sort button (GXBagSort). Only carried bags 1-5 are touched; equipment,
// warehouse and guild bank are never part of either request.

func carriedBag(bag uint8) bool { return bag >= InventoryFirstBag && bag <= InventoryLastBag }

// handleItemDestroy deletes the listed carried items in one transaction and
// empties their slots with 0x0206.
func (s *Session) handleItemDestroy(p []byte) {
	if len(p) < 3 || s.char == nil {
		return
	}
	n, body := int(p[2]), p[3:]
	if n == 0 || len(body) < 2*n {
		return
	}
	after := slices.Clone(s.items)
	var removed []db.Item
	seen := map[[2]uint8]bool{}
	for k := range n {
		key := [2]uint8{body[2*k], body[2*k+1]}
		if seen[key] || !carriedBag(key[0]) || !isValidItemPosition(key[0], key[1]) {
			continue
		}
		seen[key] = true
		if i := findItem(after, key[0], key[1]); i >= 0 {
			removed = append(removed, after[i])
			after = slices.Delete(after, i, i+1)
		}
	}
	if len(removed) == 0 {
		return
	}
	if err := db.CommitItems(s.char.ID, s.items, after); err != nil {
		s.logErr("destroy transaction", err)
		return
	}
	s.items = after
	for i := range removed {
		it := &removed[i]
		s.log.Printf("GX Server World destroyed item uid=%d type=%d/%d count=%d bag=%d slot=%d", it.UID, it.Type, it.TypeID, it.Count, it.Bag, it.Slot)
		s.send(buildRemoveItem(it, true), "0x0206 destroy item")
	}
}

// sortedBags merges stacks and lays the unlocked bags out by item type. Items
// of locked bags and every other position keep their place.
func sortedBags(items []db.Item, locked uint8, maxStack func(t, id uint8) uint16) []db.Item {
	unlocked := func(bag uint8) bool { return carriedBag(bag) && locked&(1<<(bag-1)) == 0 }
	var keep, movable []db.Item
	for _, it := range items {
		if unlocked(it.Bag) {
			movable = append(movable, it)
		} else {
			keep = append(keep, it)
		}
	}
	slices.SortStableFunc(movable, func(a, b db.Item) int {
		return cmp.Or(cmp.Compare(a.Bag, b.Bag), cmp.Compare(a.Slot, b.Slot))
	})
	var merged []db.Item
	for _, it := range movable {
		if ms := maxStack(it.Type, it.TypeID); ms > 1 {
			for j := range merged {
				if it.Count == 0 {
					break
				}
				if itemsMatch(&merged[j], &it) && merged[j].Count < ms {
					moved := min(it.Count, ms-merged[j].Count)
					merged[j].Count += moved
					it.Count -= moved
				}
			}
		}
		if it.Count > 0 {
			merged = append(merged, it)
		}
	}
	slices.SortStableFunc(merged, func(a, b db.Item) int {
		return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(a.TypeID, b.TypeID),
			cmp.Compare(b.Quality, a.Quality), cmp.Compare(b.Count, a.Count))
	})
	next := 0
	for bag := uint8(InventoryFirstBag); bag <= InventoryLastBag && next < len(merged); bag++ {
		if !unlocked(bag) {
			continue
		}
		for slot := uint8(0); slot < InventorySlotCount && next < len(merged); slot++ {
			merged[next].Bag, merged[next].Slot = bag, slot
			next++
		}
	}
	return append(keep, merged...)
}

// handleBagSort sorts the unlocked bags and sends 0x0204 frames for every
// slot whose content changed, two slots per frame.
func (s *Session) handleBagSort(p []byte) {
	if len(p) < 3 || s.char == nil {
		return
	}
	after := sortedBags(s.items, p[2], maxStackOf)
	if err := db.CommitItems(s.char.ID, s.items, after); err != nil {
		s.logErr("sort transaction", err)
		return
	}
	before := s.items
	s.items = after
	var changed [][2]uint8
	for bag := uint8(InventoryFirstBag); bag <= InventoryLastBag; bag++ {
		for slot := uint8(0); slot < InventorySlotCount; slot++ {
			a, b := findItem(before, bag, slot), findItem(after, bag, slot)
			switch {
			case a < 0 && b < 0:
			case a >= 0 && b >= 0 && before[a] == after[b]:
			default:
				changed = append(changed, [2]uint8{bag, slot})
			}
		}
	}
	at := func(key [2]uint8) *db.Item {
		if i := findItem(after, key[0], key[1]); i >= 0 {
			return &after[i]
		}
		return nil
	}
	for i := 0; i < len(changed); i += 2 {
		x, y := changed[i], changed[i]
		if i+1 < len(changed) {
			y = changed[i+1]
		}
		s.send(buildBagToBag(x[0], x[1], at(x), y[0], y[1], at(y)), "0x0204 bag sort")
	}
	s.log.Printf("GX Server World sorted bags locked=%#x changed=%d", p[2], len(changed))
}
