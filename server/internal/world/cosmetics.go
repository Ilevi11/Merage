package world

import "github.com/Spelunkern/Shaiya-GX/server/internal/db"

// Cosmetic equipment slots follow the EP6 layout: a pet, a costume and wings
// are worn in equipment slots 14-16 and accept only their own item types.
const (
	petSlot     uint8 = 14
	costumeSlot uint8 = 15
	wingSlot    uint8 = 16

	petItemType     = 120
	wingItemType    = 121
	costumeItemType = 150
)

// cosmeticSlots lists the cosmetic equipment slots in wire order.
var cosmeticSlots = [...]uint8{petSlot, costumeSlot, wingSlot}

// cosmeticSlotType is the only item type each cosmetic slot accepts.
func cosmeticSlotType(slot uint8) (uint8, bool) {
	switch slot {
	case petSlot:
		return petItemType, true
	case costumeSlot:
		return costumeItemType, true
	case wingSlot:
		return wingItemType, true
	}
	return 0, false
}

func isCosmeticSlot(slot uint8) bool {
	_, ok := cosmeticSlotType(slot)
	return ok
}

// visibleEquipmentSlot reports slots whose item changes how others see the
// character: the eight native shape slots and the cosmetic slots.
func visibleEquipmentSlot(slot uint8) bool { return slot < 8 || isCosmeticSlot(slot) }

// appendCosmetics writes type, type id and enchant for each cosmetic slot.
func appendCosmetics(out []byte, items []db.Item) []byte {
	for _, slot := range cosmeticSlots {
		if it := equippedItem(items, slot); it != nil {
			out = append(out, it.Type, it.TypeID, enchantLevel(it))
		} else {
			out = append(out, 0, 0, 0)
		}
	}
	return out
}
