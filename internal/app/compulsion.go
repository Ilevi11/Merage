package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"math"
)

func (a *App) beginCompulsion() {
	a.skills.queuedSkill = nil
	v := a.wv
	if v == nil {
		return
	}
	v.travel, v.autoRun, v.evading = false, false, false
	v.attackSent, v.engagedID, v.sitAttack = false, 0, 0
	v.approachTarget, v.approachSkill = 0, nil
	v.landingAction = landingAction{}
	v.requestedSkill, v.requestedSkills = nil, nil
	v.combatHeading = render.V3{}
	v.attackMoveUntil = 0
	v.sitPending, v.jumpPending = false, false
	v.forwardReleased, v.backReleased, v.sideReleased = false, false, [2]bool{}
	if v.self != nil {
		v.self.CancelCast()
		if !v.jumpActive {
			v.self.ReleaseAction()
		}
	}
	a.revolver.cast = revolverCast{}
	a.stopCastEffects(a.state.SelfID)
}

func (a *App) compulsionDirection() (render.V3, float32) {
	if a.state.CompulsionDetail == proto.SkillDetailConfusion || a.state.CompulsionDetail == proto.SkillDetailFear {
		d := a.state.CompulsionHeading
		return render.V3{d[0], 0, d[1]}, math.MaxFloat32
	}
	source := a.state.Entities[a.state.CompulsionSource]
	kind := game.KindUser
	if a.state.CompulsionSourceIsMob {
		kind = game.KindMob
	}
	if source == nil || source.Dead || source.Kind != kind {
		return render.V3{}, 0
	}
	pos := render.V3{source.X, source.Y, source.Z}
	if source.Kind == game.KindMob {
		pos = a.visualEntityPosition(source)
	}
	dir := pos.Sub(a.wv.pos)
	dir[1] = 0
	remaining := dir.Len() - proto.CompulsionStopRange
	if remaining <= .005 {
		return render.V3{}, 0
	}
	return dir, remaining
}
