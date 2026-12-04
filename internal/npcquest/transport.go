package npcquest

import (
	"fmt"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/teleportrunes"
)

// ExtractTransportRunes removes the five synthetic tail rows added by the
// former GX transport catalog. Native row and text identities are preserved.
func ExtractTransportRunes(doc *Document) ([]byte, []teleportrunes.Rune, error) {
	const group, first, count = int64(2), int64(62), 5
	cat := doc.Catalog
	retired := func(row Row) bool { return row[0] == group && row[1].(int64) >= first }
	start := slices.IndexFunc(cat[NPCs], retired)
	if start < 0 || len(cat[NPCs]) < start+count {
		return nil, nil, fmt.Errorf("the five legacy transport gatekeepers are missing")
	}
	runes := make([]teleportrunes.Rune, count)
	for i, row := range cat[NPCs][start : start+count] {
		index, id := int16(i+1), first+int64(i)
		if row[0] != group || row[1] != id || row[2] != group || row[3] != id ||
			row[8] != fmt.Sprintf("Teleport Rune %d", index) {
			return nil, nil, fmt.Errorf("unexpected gatekeeper at row %d", id)
		}
		runes[i].Index = index
	}
	if start+count < len(cat[NPCs]) && cat[NPCs][start+count][0] == group {
		return nil, nil, fmt.Errorf("retired transport gatekeepers must be at the end of group 2")
	}
	if slices.ContainsFunc(cat[NPCLinks], retired) {
		return nil, nil, fmt.Errorf("a legacy transport gatekeeper has quest links")
	}
	for _, row := range cat[Quests] {
		for col, field := range Tables[Quests].Fields {
			if (field.Name == "StartNPCType" || field.Name == "EndNPCType") && row[col] == group {
				id := row[col+1].(int64)
				if id >= first && id < first+count {
					return nil, nil, fmt.Errorf("quest %v references legacy transport gatekeeper %d", row[0], id)
				}
			}
		}
	}
	for _, gate := range cat[Gates] {
		if !retired(gate) {
			continue
		}
		rune := &runes[gate[1].(int64)-first]
		dest := teleportrunes.Destination{MapID: uint16(gate[3].(int64)), X: gate[4].(float64),
			Y: gate[5].(float64), Z: gate[6].(float64)}
		switch gate[2].(int64) {
		case 1:
			rune.Light = dest
		case 2:
			rune.Fury = dest
		}
	}
	if err := teleportrunes.Validate(runes); err != nil {
		return nil, nil, err
	}
	startGate := slices.IndexFunc(cat[Gates], retired)
	if startGate < 0 || len(cat[Gates])-startGate != count*3 {
		return nil, nil, fmt.Errorf("legacy transport gatekeepers have unexpected destination slots")
	}
	cat[NPCs] = slices.Delete(slices.Clone(cat[NPCs]), start, start+count)
	cat[Gates] = cat[Gates][:startGate]
	texts := make(map[TextKey]nativeText, len(doc.texts))
	for key, value := range doc.texts {
		switch key.Table {
		case NPCs:
			if key.Row >= start && key.Row < start+count {
				continue
			}
			if key.Row >= start+count {
				key.Row -= count
			}
		case Gates:
			if key.Row >= startGate {
				continue
			}
		}
		texts[key] = value
	}
	encoded, err := Encode(cat, &Document{texts: texts}, nil)
	return encoded, runes, err
}
