package app

import (
	"log"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// mountItemType is the equipment type of mounts (vehicle slot 13); the item
// Range byte is the vehicle MON record, as the server's 0x0B01 model.
const mountItemType = 42

type mallPreview struct {
	loaded     bool
	appearance scene.Appearance
	mount      int // -1 unless previewing a mount
	race       uint8
	actor      *scene.Character
	vehicle    *scene.Vehicle
}

// mallPreviewTarget returns the appearance wearing the selected product's
// equipment, or the model selector of a standalone mount.
func (a *App) mallPreviewTarget(base scene.Appearance) (scene.Appearance, int) {
	products := a.mall.products[a.mallUI.Category]
	index := a.mallUI.Selected
	if index < 0 || index >= len(products) {
		return base, -1
	}
	ap := base
	for _, id := range products[index].ItemIDs {
		typ, typeID := uint8(id/1000), uint8(id%1000)
		def := a.itemsItem(typ, typeID)
		if def == nil {
			continue
		}
		if typ == mountItemType {
			return base, int(def.Range)
		}
		slots := inventoryEquipSlots(typ)
		if len(slots) == 0 {
			continue
		}
		model := def.Model
		switch slots[0] {
		case 0:
			ap.Helmet, ap.ShowHelmet = int(model), true
		case 1:
			ap.Upper = model
		case 2:
			ap.Lower = model
		case 3:
			ap.Hand = model
		case 4:
			ap.Foot = model
		case 5:
			ap.WeaponType, ap.WeaponModel, ap.WeaponEnchant = typ, model, 0
		case 6:
			ap.ShieldType, ap.ShieldModel, ap.OffhandEnchant = typ, model, 0
		case 7:
			ap.CloakType, ap.CloakModel = typ, model
		}
	}
	return ap, -1
}

func (a *App) drawMallPreview(w, h int) {
	slot, ok := a.selfSlot()
	if !ok || a.assets == nil || a.mallUI.GiftOpen {
		return
	}
	base := a.appearance(&slot)
	ap, mount := a.mallPreviewTarget(base)
	p := &a.mall.preview
	if !p.loaded || p.appearance != ap || p.mount != mount || p.race != slot.Race {
		*p = mallPreview{loaded: true, appearance: ap, mount: mount, race: slot.Race}
		var err error
		if mount >= 0 {
			if p.vehicle, err = a.buildWorldVehicle(slot.Race, uint8(mount)); err != nil {
				log.Printf("mall preview mount: %v", err)
			}
		} else if p.actor, err = a.buildWorldCharacter(ap, "000_normal"); err != nil {
			log.Printf("mall preview: %v", err)
			// A model missing for this race or gender keeps the current look.
			p.actor, _ = a.buildWorldCharacter(base, "000_normal")
		}
	}
	x, y := a.mallUI.Origin(w, h)
	px, py, pw, ph := ui.MallPreviewRect()
	switch {
	case p.vehicle != nil:
		if lo, hi, ok := p.vehicle.PreviewBounds(); ok {
			a.drawMallVehicle(p.vehicle, lo, hi, x+px, y+py, pw, ph, w, h)
		}
	case p.actor != nil:
		// Inventory framing pulled back a little, so equipped weapons show.
		a.drawTurnedActor(p.actor, ap, x+px, y+py, pw, ph, w, h, a.mallUI.PreviewYaw, 1.2)
	}
}

// drawMallVehicle frames a standalone mount.
func (a *App) drawMallVehicle(v *scene.Vehicle, lo, hi render.V3, x, y, width, height, w, h int) {
	const fov = 34 * math.Pi / 180
	center := lo.Add(hi).Scale(.5)
	size := hi.Sub(lo)
	// Fit height and the turned body length in their own view angles.
	tanV := math.Tan(fov / 2)
	tanH := tanV * float64(width) / float64(height)
	length := float64(max(size[0], size[2]))
	distance := float32(math.Max(float64(size[1])/2/tanV, length*.45/tanH)+length/2) * .85 // part boxes exceed the posed mesh
	a.sprites.Flush()
	s := a.actorPreviewScene()
	mx, my, mw, mh := a.sprites.MapRect(x, y, width, height) // GX per-window size
	s.InViewport(mx, my, mw, mh, h, func() {
		s.SetCameraView(render.V3{0, center[1], distance}, render.V3{0, center[1], 0}, render.V3{0, 1, 0})
		s.Proj = render.PerspectiveFovLH(fov, float32(width)/float32(height), .01, 100)
		s.FogStart, s.FogEnd = 10000, 20000
		s.LightDir = render.V3{-1, -1, -1}
		s.CharacterAmbient = 1
		s.Begin()
		yaw := float32(-35*math.Pi/180) + a.mallUI.PreviewYaw
		facing := render.V3{float32(math.Sin(float64(yaw))), 0, -float32(math.Cos(float64(yaw)))}
		v.World = render.Basis(render.V3{}, facing, render.V3{0, 1, 0})
		v.World[12] = -center[0]*v.World[0] - center[2]*v.World[8]
		v.World[14] = -center[0]*v.World[2] - center[2]*v.World[10]
		v.Update(float32(a.frameDT))
		v.Draw(a.skinner, &s)
		s.End()
	})
	a.sprites.Begin(w, h)
}
