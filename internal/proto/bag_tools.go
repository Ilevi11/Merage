package proto

// GX inventory tools (client requests, GX extension):
//   - GXItemDestroy: count u8, then count x (bag u8, slot u8). The world
//     deletes those carried items and answers each with 0x0206 (emptied).
//   - GXBagSort: locked-bag mask u8 (bit 0 = bag 1 ... bit 4 = bag 5). The
//     world merges stacks and orders the unlocked bags by item type, then
//     answers with 0x0204 frames that set every changed slot.
const (
	GXItemDestroy Opcode = 0x7F30
	GXBagSort     Opcode = 0x7F31
)

// ItemDestroyPacket asks the world to delete the given bag items.
func ItemDestroyPacket(items [][2]uint8) []byte {
	n := min(len(items), 120)
	b := make([]byte, 0, 3+2*n)
	b = append(b, byte(GXItemDestroy), byte(GXItemDestroy>>8), byte(n))
	for _, it := range items[:n] {
		b = append(b, it[0], it[1])
	}
	return b
}

// BagSortPacket asks the world to sort every bag whose bit is clear.
func BagSortPacket(locked uint8) []byte {
	return []byte{byte(GXBagSort), byte(GXBagSort >> 8), locked}
}
