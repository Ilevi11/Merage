package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Cosmetic item types worn in equipment slots 14-16 (EP6 layout).
const (
	petItemType     = 120
	costumeItemType = 150
	wingItemType    = 121
)

// cosmeticAppearance maps the pet, costume and wings items to their models.
// The item Model is 1-based: costume N is MLX record N-1, wings N is Wing.MON
// row N-1 and pet N is Monster/monster.MON row N-1. Zero means none.
func (a *App) cosmeticAppearance(ap *scene.Appearance, worn [3][2]uint8) {
	model := func(i int, want uint8) uint8 {
		if worn[i][0] != want {
			return 0
		}
		v, _ := a.itemModel(worn[i][0], worn[i][1])
		return v
	}
	ap.Pet, ap.Costume, ap.Wings = model(0, petItemType), model(1, costumeItemType), model(2, wingItemType)
}

// cosmeticActors are the wings and pet shown with one player.
type cosmeticActors struct {
	wings     *scene.Wings
	wingModel uint8
	pet       *scene.Pet
	petModel  uint8
}

// sync rebuilds the wings and pet when the worn models change.
func (c *cosmeticActors) sync(a *App, ap scene.Appearance) {
	if a.assets == nil {
		return
	}
	if ap.Wings != c.wingModel {
		c.wings, c.wingModel = nil, ap.Wings
		if ap.Wings != 0 {
			w, err := a.assets.BuildWings(ap.Wings)
			if err != nil {
				clientlog.Warnf("wings %d: %v", ap.Wings, err)
			}
			c.wings = w
		}
	}
	if ap.Pet != c.petModel {
		c.pet, c.petModel = nil, ap.Pet
		if ap.Pet != 0 {
			p, err := a.assets.BuildPet(ap.Pet)
			if err != nil {
				clientlog.Warnf("pet %d: %v", ap.Pet, err)
			}
			c.pet = p
		}
	}
}

// follow poses the wings and pet after the owner's world matrix is final.
func (c *cosmeticActors) follow(owner *scene.Character, moving, mounted, dead bool, dt float32) {
	if owner == nil {
		return
	}
	if c.wings != nil {
		c.wings.Follow(owner, moving && !mounted, dt)
	}
	if c.pet != nil {
		c.pet.Follow(owner, dt)
		if dead {
			c.pet.Hidden = true
		}
	}
}

// draw draws the wings and pet; the caller flushes any pending crowd batch.
func (c *cosmeticActors) draw(a *App) {
	if c.wings != nil && !c.wings.Hidden {
		c.wings.Draw(a.skinner, a.scene3d)
	}
	if c.pet != nil && !c.pet.Hidden {
		c.pet.Draw(a.skinner, a.scene3d)
	}
}

func (c *cosmeticActors) any() bool { return c.wings != nil || c.pet != nil }
