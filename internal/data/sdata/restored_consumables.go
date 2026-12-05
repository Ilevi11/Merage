package sdata

import "github.com/Spelunkern/Shaiya-GX/internal/itemtype"

// RetiredConsumable identifies the removed resurrection and drop-protection items.
func RetiredConsumable(id uint32) bool {
	switch id {
	case 100044, 100052, 100053, 100055, 100056, 100057, 100067, 100081, 100087, 100110, 100112, 100127, 100129, 100130, 100163, 100164, 100165, 100173:
		return true
	}
	return false
}

// InertItemBox identifies old boxes without reward tables in the GX catalog.
func InertItemBox(id uint32) bool {
	switch id {
	case 44119, 44123, 44135, 44142, 44143, 44144, 44145, 44148, 44149, 44183, 44184, 44187, 44188, 44190, 44226, 44236, 100079, 100080, 100142, 100143, 100176, 100203:
		return true
	}
	return false
}

// NormalizeRestoredConsumables adapts native definitions when loading either
// an older data pack or one already cleaned with itempatch.
func NormalizeRestoredConsumables(items map[ItemKey]*Item) {
	for key, item := range items {
		id := uint32(key.Type)*1000 + uint32(key.TypeID)
		if RetiredConsumable(id) {
			delete(items, key)
			continue
		}
		item.Range = itemtype.ConsumableSkill(id, item.Range, item.AttackTime, item.Special)
		if InertItemBox(id) && (item.Special == 42 || item.Special == 0) {
			item.Special, item.ReqVG, item.Range, item.AttackTime = 0, 0, 0, 0
			item.Description = "This item has no effect."
		}
	}
}
