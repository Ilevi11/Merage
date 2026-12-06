package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"testing"
)

func TestSkillRequestUsesLaunchRangeAndHeight(t *testing.T) {
	a := inputApp()
	a.wv.pos = render.V3{}
	a.state.Entities[77] = &game.Entity{X: 12.2}
	d := sdata.Skill{AttackRange: 10, Target: 3}
	if !a.skillRequestReach(d, 77) {
		t.Fatal("valid launch rejected")
	}
	a.state.Entities[77].X = 14
	if a.skillRequestReach(d, 77) {
		t.Fatal("client used release grace for launch")
	}
	a.state.Entities[77].X = 0
	a.state.Entities[77].Y = 13
	if !a.skillRequestReach(d, 77) {
		t.Fatal("reach depended on height")
	}
}

func TestStationaryMobUnknownWireHeightUsesRenderedGround(t *testing.T) {
	a := inputApp()
	a.wv.pos = render.V3{150, 39.43, 190}
	e := &game.Entity{ID: 77, Kind: game.KindMob, X: 155, Y: 0, Z: 190}
	a.state.Entities[77] = e
	a.wv.mobs = map[uint32]*mobActor{77: {entity: e, pos: render.V3{155, 39.43, 190}, position: remotePosition{initialized: true}}}
	d := sdata.Skill{AttackRange: 10, Target: 3}
	if !a.skillRequestReach(d, 77) {
		t.Fatal("stationary altar falsely targeted underground")
	}
	if p := a.skillTargetPosition(e); p != (render.V3{155, 39.43, 190}) {
		t.Fatal(p)
	}
	move := proto.NewWriter(proto.GXMobMove)
	move.U32(77)
	move.U8(0)
	move.F32(155)
	move.F32(0)
	move.F32(190)
	move.U32(0)
	a.applyWorldPacket(move.Bytes())
	// Reach is horizontal: a reported height on another floor does not
	// change it.
	if !a.skillRequestReach(d, 77) {
		t.Fatal("reach depended on height")
	}
}

// The original stops a skill chase at max(basic reach, AttackRange), with no
// mob Size or body allowance added on top of the skill range.
func TestSkillApproachStopsAtNativeReach(t *testing.T) {
	a := inputApp()
	mob := &game.Entity{Kind: game.KindMob}
	if got := a.skillApproachReach(sdata.Skill{AttackRange: 10}, mob); got != 10 {
		t.Fatal("skill range", got)
	}
	// A short skill still casts from the basic attack reach (bare hands 1).
	if got := a.skillApproachReach(sdata.Skill{AttackRange: 0}, mob); got != 1 {
		t.Fatal("basic reach floor", got)
	}
	if got := a.skillLaunchReach(sdata.Skill{AttackRange: 10}, mob); got <= 10 {
		t.Fatal("launch check must keep the server's allowance", got)
	}
}

func TestLongWeaponDoesNotStopApproachOutsideSkillReach(t *testing.T) {
	a := inputApp()
	a.wv.pos = render.V3{}
	a.items = map[sdata.ItemKey]*sdata.Item{{Type: 1, TypeID: 1}: {Range: 18}}
	a.state.Inventory[[2]uint8{0, 5}] = proto.InventoryItem{Type: 1, TypeID: 1}
	target := &game.Entity{ID: 77, Kind: game.KindUser, X: 12}
	a.state.Target = target.ID
	a.state.Entities[target.ID] = target
	d := sdata.Skill{AttackRange: 5, Target: 3}
	a.state.Skills[3] = proto.LearnedSkill{Number: 3, ID: 7, Level: 1}
	a.skillDefs[sdata.SkillKey{ID: 7, Level: 1}] = d

	if !a.approachSkillPacket(proto.UseSkillPacket(3, target.ID, false)) || !a.wv.travel {
		t.Fatal("the attack reach prevented the short skill from approaching")
	}
	a.wv.pos = a.wv.destination
	if !a.skillRequestReach(d, target.ID) {
		t.Fatalf("approach stopped outside launch reach at %v", a.wv.pos)
	}
}
