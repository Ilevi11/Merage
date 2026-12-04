package app

import (
	"math"
	"math/rand/v2"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// EP5.4 0x54fba0 fades the warped scene in and out at 0.3 per second.
// Its 27-by-20 UV mesh advances the cosine phase by 0.04 for each visible frame.
func (a *App) worldDistortion() (strength, phase float32, seed uint32) {
	v := a.wv
	if v == nil || a.state == nil || a.screen != screenWorld || a.loading.active {
		return 0, 0, 0
	}
	active := false
	for _, b := range a.state.Buffs {
		d := a.skillDefs[sdata.SkillKey{ID: b.Skill, Level: b.Level}]
		if d.Effect == 3 && d.Detail == proto.SkillDetailDistortion {
			active = true
			break
		}
	}
	step := .3 * float32(a.frameDT)
	if active {
		v.distortionStrength = min(1, v.distortionStrength+step)
	} else {
		v.distortionStrength = max(0, v.distortionStrength-step)
	}
	if v.distortionStrength < .005 {
		return 0, 0, 0
	}
	if v.distortionSeed == 0 {
		v.distortionSeed = max(1, rand.Uint32())
	}
	// D3D used the truncated 8-bit texture-factor alpha.
	alpha := float32(uint8(v.distortionStrength*255)) / 255
	phase = v.distortionPhase
	v.distortionPhase = float32(math.Mod(float64(phase+.04), 2*math.Pi))
	return alpha, phase, v.distortionSeed
}
