package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestCompulsionKeepsItemActionsAndTracksCaster(t *testing.T) {
	a := &App{state: game.New(), wv: &worldView{}, skillDefs: map[sdata.SkillKey]sdata.Skill{
		{ID: 348, Level: 3}: {Effect: 3, Detail: proto.SkillDetailCompulsion, Target: 4},
	}}
	a.state.SelfID, a.state.Target = 1, 2
	a.state.Entities[2] = &game.Entity{ID: 2, Kind: game.KindUser, X: 5}
	a.state.Skills[7] = proto.LearnedSkill{ID: 348, Level: 3, Number: 7}
	a.state.Inventory[[2]uint8{3, 8}] = proto.InventoryItem{Bag: 3, Slot: 8, Type: 25, TypeID: 4, Count: 1}
	a.state.QuickSlots = []proto.QuickSlot{{Slot: 9, Bag: 100, Number: 7}, {Slot: 2, Bag: 3, Number: 8}}
	p := a.actionPacket(9)
	r := proto.NewReader(p)
	if proto.Op(p) != proto.SkillUseNoTarget || r.U8() != 7 || r.U32() != 2 {
		t.Fatalf("Lure rank 3 should target the hostile player, packet %x", p)
	}
	a.state.CompulsionSource = 2
	if a.actionPacket(9) != nil || proto.Op(a.actionPacket(2)) != proto.UseItem {
		t.Fatal("compulsion should block learned spells and allow item shortcuts")
	}
	if dir, remaining := a.compulsionDirection(); dir[0] <= 0 || remaining != 3.5 {
		t.Fatalf("wrong pursuit vector %v, remaining=%g", dir, remaining)
	}
	a.state.Entities[2].X = -1
	if dir, _ := a.compulsionDirection(); dir.Len() != 0 {
		t.Fatal("movement should stop within reach")
	}
	a.state.Entities[2].X = -5
	if dir, _ := a.compulsionDirection(); dir[0] >= 0 {
		t.Fatal("forced movement should track the caster's new position")
	}
}
