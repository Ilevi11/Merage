//go:build integration

package app

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
)

// The fixture supplies skills 348–350, a potion in bag 1/23 and an
// equipable weapon in bag 1/22. It runs on a disposable DB with both factions.
func TestEP5DistortionAndLureAgainstGX(t *testing.T) {
	if os.Getenv("GX_TEST_EP5") != "1" || os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires the disposable EP5 fixture and Vulkan")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("GX_CONFIG_DIR", t.TempDir())
	arc, err := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	device, err := vulkan.Open(false)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	const w, h = 960, 720
	frame, err := device.NewFrame(w, h, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()

	caster, casterWorld, send, _ := testworld.EnterAs(t, os.Getenv("GX_TEST_EP5_CASTER"), os.Getenv("GX_TEST_EP5_PASSWORD"))
	go func() {
		for range casterWorld.Packets {
		}
	}()
	victim, victimWorld, victimSend, _ := testworld.Enter(t)
	a, err := New(Config{VulkanFrame: frame, ParityCapture: true}, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.state, a.world, a.screen = victim, victimWorld, screenWorld
	a.enterWorld()
	a.loadSkills()

	const dt = 1.0 / 60
	wait := func(message string, input platform.Input, condition func() bool) {
		t.Helper()
		deadline := time.Now().Add(12 * time.Second)
		for !condition() && time.Now().Before(deadline) {
			a.Update(&input, w, h, dt)
			time.Sleep(time.Second / 60)
		}
		if !condition() {
			t.Fatal(message)
		}
	}
	hasBuff := func(id uint16) bool {
		for _, b := range victim.Buffs {
			if b.Skill == id {
				return true
			}
		}
		return false
	}
	cast := func(id uint16) {
		t.Helper()
		for slot, k := range caster.Skills {
			if k.ID == id {
				send(proto.UseSkillPacket(slot, victim.SelfID, true))
				return
			}
		}
		t.Fatalf("caster has no learned skill %d", id)
	}
	wait("victim cannot see the caster", platform.Input{}, func() bool { return victim.Entities[caster.SelfID] != nil })
	a.frameDT = 0
	for deadline := time.Now().Add(12 * time.Second); !a.SceneReady(); {
		if time.Now().After(deadline) {
			t.Fatal("world scene did not finish loading")
		}
		a.Draw(w, h)
		if err := frame.Render([4]float32{}); err != nil {
			t.Fatal(err)
		}
	}
	a.wv.orbitCamera(0, -.18)
	a.wv.snapRenderedCamera()
	cast(350)
	wait("Distortion did not arrive through BuffAdd", platform.Input{}, func() bool { return hasBuff(350) })

	capture := func(label string, strength float32) *image.NRGBA {
		t.Helper()
		a.frameDT, a.wv.distortionStrength, a.wv.distortionPhase = 0, strength, .4
		a.wv.distortionSeed = 42
		a.Draw(w, h)
		im, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if out := os.Getenv("SHAIYA_TEST_ARTIFACTS"); out != "" {
			f, err := os.Create(filepath.Join(out, label+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, im)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
		return im
	}
	plain, warped := capture("ep5-distortion-before", 0), capture("ep5-distortion-active", 1)
	if bytes.Equal(plain.Pix, warped.Pix) {
		t.Fatal("active Distortion did not warp the game scene")
	}
	for y := 51; y < 113; y++ {
		for x := 805; x < 876; x++ {
			if plain.NRGBAAt(x, y) != warped.NRGBAAt(x, y) {
				t.Fatalf("Distortion changed a pixel in the opaque minimap at %d,%d", x, y)
			}
		}
	}

	wait("Distortion did not expire", platform.Input{}, func() bool { return !hasBuff(350) })
	a.frameDT = .5
	for i := 0; i < 8; i++ {
		a.worldDistortion()
	}
	if strength, _, _ := a.worldDistortion(); strength != 0 {
		t.Fatal("Distortion did not fade out")
	}

	cast(348)
	wait("Lure did not arrive through the forced movement packet", platform.Input{}, func() bool { return victim.CompulsionSource == caster.SelfID })
	start := a.wv.pos
	source := victim.Entities[caster.SelfID]
	target := render.V3{source.X, start[1], source.Z}
	wait("victim did not run toward the caster against backward input", platform.Input{Down: "S"},
		func() bool { return a.wv.pos.Sub(target).Len() < start.Sub(target).Len()-.25 })
	stock := victim.Inventory[[2]uint8{1, 23}].Count
	if stock == 0 {
		t.Fatal("fixture has no potion")
	}
	hp := victim.Pools.HP
	victimSend(proto.UseItemPacket(1, 23))
	victimSend(proto.ItemMovePacket(1, 22, 0, 5))
	wait("Lure rejected a potion or an equipment change", platform.Input{}, func() bool {
		return victim.Inventory[[2]uint8{1, 23}].Count < stock &&
			victim.Pools.HP > hp && victim.Inventory[[2]uint8{0, 5}].Type != 0
	})
	if victim.CompulsionSource == 0 {
		t.Fatal("inventory changes did not finish while affected")
	}

	wait("Lure did not unlock controls on expiry", platform.Input{}, func() bool { return victim.CompulsionSource == 0 })
	cast(349)
	wait("Confusion did not activate", platform.Input{}, func() bool {
		return victim.CompulsionDetail == proto.SkillDetailConfusion && victim.CompulsionSource != 0
	})
	start = a.wv.pos
	dir := victim.CompulsionHeading
	wait("Confusion did not move along the assigned heading", platform.Input{Down: "A"}, func() bool {
		delta := a.wv.pos.Sub(start)
		return delta[0]*dir[0]+delta[2]*dir[1] > .15
	})
	t.Log("Distortion warped the real scene without moving the HUD; Lure and Confusion drove movement, and item and equipment requests succeeded during Lure")
}
