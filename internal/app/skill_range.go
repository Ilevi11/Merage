package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/skillrange"
)

func (a *App) skillLaunchReach(d sdata.Skill, e *game.Entity) float32 {
	size := float32(0)
	if e != nil && e.Kind == game.KindMob && a.assets != nil {
		if def, err := a.assets.MonsterDefinition(e.TypeID); err == nil {
			size = float32(def.Size)
		}
	}
	return skillrange.Reach(float32(d.AttackRange), size)
}
func (a *App) skillRequestReach(d sdata.Skill, target uint32) bool {
	if a.wv == nil || target == 0 || target == a.state.SelfID || d.Target == 6 {
		return true
	}
	e := a.state.Entities[target]
	// A party member outside the local view is validated by the server.
	if e == nil {
		return true
	}
	goal := a.skillTargetPosition(e)
	if !a.wv.world.SpellLineOfSight(a.wv.pos, goal) {
		a.systemMessage(1, 458, nil)
		return false
	}
	if !skillrange.Within(skillrange.Position(a.wv.pos), skillrange.Position(goal), a.skillLaunchReach(d, e)) {
		a.systemMessage(1, 312, nil)
		return false
	}
	return true
}

// skillApproachReach is where the original chase stops to cast a queued
// skill (0x43fc76, 0x440753): the larger of the basic attack reach and the
// skill's AttackRange (record +0x38). The target's Size and the server's body
// allowance are not added, so the caster walks in as close as for a swing.
// Reach is horizontal (skillrange.Within).
func (a *App) skillApproachReach(d sdata.Skill, e *game.Entity) float32 {
	return max(a.weaponReachTo(e), float32(d.AttackRange))
}

func (a *App) skillTargetPosition(e *game.Entity) render.V3 {
	if e.Kind == game.KindMob {
		if m := a.trackMob(e); m != nil {
			return m.pos
		}
	}
	return render.V3{e.X, e.Y, e.Z}
}
