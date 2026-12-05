package app

import (
	"log"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

const equipmentPreviewFOV = 34 * math.Pi / 180

// The full-body opening is ui.InventoryPreviewRect; the actor fills all of it.
// Fit height, not the wider bind-pose arm span, to preserve the reference size.
// A separate actor owns its idle time, sharing only cached geometry/assets.
func (a *App) drawInventoryPreview(w, h int) {
	slot, ok := a.selfSlot()
	if !ok {
		return
	}
	v := &a.inventory
	ap := a.appearance(&slot)
	if !v.previewLoaded || ap != v.previewAppearance {
		v.previewLoaded, v.previewAppearance = true, ap
		var err error
		v.preview, err = a.buildWorldCharacter(ap, "000_normal")
		if err != nil {
			log.Printf("inventory preview: %v", err)
		}
	}
	if v.preview == nil {
		return
	}
	x, y := a.inventoryUI.Origin(w, h)
	if v.previewFrameDistance <= 0 || ap != v.previewFrameAppearance {
		v.previewFrameCenter, v.previewFrameDistance = v.preview.InventoryFrame(equipmentPreviewFOV, ap.HeightScale())
		v.previewFrameAppearance = ap
	}
	r := ui.InventoryPreviewRect
	a.drawFramedActor(v.preview, ap, x+r[0], y+r[1], r[2], r[3], w, h, 0, v.previewFrameCenter, v.previewFrameDistance)
}

func (a *App) drawEquipmentActor(actor *scene.Character, ap scene.Appearance, x, y, width, height, w, h int) {
	a.drawTurnedActor(actor, ap, x, y, width, height, w, h, 0, 1)
}

// drawTurnedActor is drawEquipmentActor turned by yaw radians, with the
// camera pulled back by pull (1 keeps the inventory framing).
func (a *App) drawTurnedActor(actor *scene.Character, ap scene.Appearance, x, y, width, height, w, h int, yaw, pull float32) {
	centerY, distance := actor.InventoryFrame(equipmentPreviewFOV, ap.HeightScale())
	a.drawFramedActor(actor, ap, x, y, width, height, w, h, yaw, centerY, distance*pull)
}

func (a *App) drawFramedActor(actor *scene.Character, ap scene.Appearance, x, y, width, height, w, h int, yaw, centerY, distance float32) {
	a.sprites.Flush()
	s := a.actorPreviewScene()
	mx, my, mw, mh := a.sprites.MapRect(x, y, width, height) // GX per-window size
	s.InViewport(mx, my, mw, mh, h, func() {
		s.SetCameraView(render.V3{0, centerY, distance}, render.V3{0, centerY, 0}, render.V3{0, 1, 0})
		s.Proj = render.PerspectiveFovLH(equipmentPreviewFOV, float32(width)/float32(height), .1, 100)
		s.FogStart, s.FogEnd = 10000, 20000
		// Match the world character's frontal fill instead of lighting its back.
		s.LightDir = render.V3{-1, -1, -1}
		s.CharacterAmbient = 1
		s.Begin()
		scale := ap.ScaleMatrix()
		actor.DetachCloth()
		actor.World = scale.Mul(render.Basis(render.V3{}, render.V3{float32(math.Sin(float64(yaw))), 0, -float32(math.Cos(float64(yaw)))}, render.V3{0, 1, 0}))
		actor.Update(float32(a.frameDT))
		actor.Draw(a.skinner, &s)
		s.End()
	})
	a.sprites.Begin(w, h)
}

// UI actors share material/pose rendering but own camera state. World clipping,
// shadow silhouettes and water state must never leak into a cached portrait.
func (a *App) actorPreviewScene() render.Scene3D {
	s := *a.scene3d
	s.Shadow = false
	s.Occlusion = nil
	s.ClipPlane = [4]float32{}
	s.ReverseDepth = false
	s.WaterReflection = nil
	s.WaterNormals = [2]*render.Texture{}
	s.WaterBelow = false
	s.FogStart, s.FogEnd = 0, 0
	return s
}
