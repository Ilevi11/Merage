package world

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// Initial appearances and later equipment changes must expose the same raw
// craft level, including armor encoding; the client selects the visual tier.
func TestInitialShapeEnchantMatchesEquipmentUpdate(t *testing.T) {
	for _, craft := range []string{"", "invalid", "00000000000000000000", "00000000000000000005", "00000000000000000010", "00000000000000000020", "00000000000000000051"} {
		for slot := uint8(0); slot < 8; slot++ {
			t.Run(fmt.Sprintf("%s/slot%d", craft, slot), func(t *testing.T) {
				ch := &db.Character{ID: 7, Name: "Enchant"}
				items := []db.Item{{Bag: 0, Slot: slot, Type: 1, TypeID: 2, Count: 1, CraftName: craft}}
				shape := buildCharacterShapeGuild(ch, 0, items, 0, "Guild")
				update := buildCharacterEquipment(ch, items, slot)
				if len(shape) != 108 || len(update) != 18 { // 99 native + 9 GX cosmetic bytes
					t.Fatalf("wire lengths changed: %d/%d", len(shape), len(update))
				}
				start := 23 + int(slot)*3
				if !bytes.Equal(shape[start:start+3], update[9:12]) {
					t.Fatalf("initial %v differs from update %v", shape[start:start+3], update[9:12])
				}
				for other := 0; other < 8; other++ {
					if other != int(slot) && !bytes.Equal(shape[23+other*3:26+other*3], []byte{0, 0, 0}) {
						t.Fatal("empty slot gained equipment")
					}
				}
			})
		}
	}
}

// Cosmetic slots (pet, costume, wings) trail the native shape in slot order
// and are announced with the same equipment update as native slots.
func TestShapeCarriesCosmetics(t *testing.T) {
	ch := &db.Character{ID: 7, Name: "Wings"}
	items := []db.Item{{Bag: 0, Slot: wingSlot, Type: wingItemType, TypeID: 3, Count: 1}, {Bag: 0, Slot: petSlot, Type: petItemType, TypeID: 9, Count: 1}}
	shape := buildCharacterShapeGuild(ch, 0, items, 0, "")
	tail := shape[len(shape)-9:]
	if !bytes.Equal(tail, []byte{petItemType, 9, 0, 0, 0, 0, wingItemType, 3, 0}) {
		t.Fatalf("cosmetic tail = %v", tail)
	}
	if !visibleEquipmentSlot(wingSlot) || visibleEquipmentSlot(13) {
		t.Fatal("visible slot set changed")
	}
}

// Hits above 65535 keep their low word in place and carry the high word after
// the packet, with the frame length updated.
func TestDamageHighWordExtension(t *testing.T) {
	small := buildCharacterMobAttack(1, 2, 0, 65535)
	big := buildCharacterMobAttack(1, 2, 0, 70000)
	if len(big) != len(small)+2 || int(binary.LittleEndian.Uint16(big[0:2])) != len(big) {
		t.Fatalf("frame lengths %d/%d header %d", len(small), len(big), binary.LittleEndian.Uint16(big[0:2]))
	}
	lo := binary.LittleEndian.Uint16(big[13:15])
	hi := binary.LittleEndian.Uint16(big[len(big)-2:])
	if uint32(hi)<<16|uint32(lo) != 70000 {
		t.Fatalf("damage = %d", uint32(hi)<<16|uint32(lo))
	}
}
