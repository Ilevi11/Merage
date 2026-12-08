package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// drawRareDrops marks rare monster drops on the ground with a pulsing gold
// light beam, so they are seen from afar (GX rare drop news).
func (a *App) drawRareDrops(vp render.M4, w, h int) {
	if a.wv == nil || a.state == nil {
		return
	}
	for _, it := range a.state.GroundItems {
		def := a.itemsItem(it.Type, it.TypeID)
		if def == nil || !gxprog.RareDrop(def.Name) {
			continue
		}
		pos := groundItemPosition(a.wv.world, it)
		x, y, depth, ok := projectLabel(pos, vp, w, h)
		if !ok {
			continue
		}
		scale := float32(math.Max(.35, math.Min(1.2, float64(1-depth)*40)))
		pulse := float32(.6 + .4*math.Sin(a.clock*3+float64(it.X)))
		beamH := int(140 * scale)
		bw := max(4, int(10*scale))
		a.kVGrad(x-bw/2, y-beamH, bw, beamH, withAlpha(kGold, .55*pulse), false)
		a.kGlow(x, y, int(46*scale), withAlpha(kGold, .45*pulse))
		a.kGlow(x, y-beamH/2, int(30*scale), withAlpha([4]float32{1, .95, .7, 1}, .18*pulse))
	}
}
