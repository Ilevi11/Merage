//go:build integration

package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestMallOriginalAssetsGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL and original assets")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Title: "mall", Width: 1024, Height: 768, Hidden: true, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	if err := render.Init(true); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.Open(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	a, err := New(Config{}, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.state = game.New()
	a.state.SelfID = 1
	a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Interloper", Level: 60}
	a.state.Mall.Points, a.state.Mall.PointsReady = 1000, true

	if a.itemsItem(25, 1).Count != 255 || a.itemsItem(1, 1).Count != 1 {
		t.Fatal("client stack definitions differ from server")
	}
	if err := a.prepareMall(); err != nil {
		t.Fatal(err)
	}
	if len(a.mall.products[0]) == 0 || len(a.mall.products[3]) == 0 {
		t.Fatal("original product categories empty")
	}
	testingIcons := 0
	for _, products := range a.mall.products {
		for _, p := range products {
			if strings.HasPrefix(p.Code, "T_") || strings.HasPrefix(p.Code, "GX_Recreate_") {
				testingIcons++
				if p.Icon == nil {
					t.Fatalf("testing product has no native item icon: %s", p.Code)
				}
			}
		}
	}
	t.Logf("%d supply and recreation rune icons resolved", testingIcons)
	gl.Viewport(0, 0, 1024, 768)
	gl.ClearColor(.06, .06, .06, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
	a.sprites.Begin(1024, 768)
	a.drawMall(1024, 768)
	a.sprites.End()
	if dir := os.Getenv("SHAIYA_TEST_ARTIFACTS"); dir != "" {
		if err := render.SavePNG(filepath.Join(dir, "mall-preview.png"), 1024, 768); err != nil {
			t.Fatal(err)
		}
	}
	if dir := os.Getenv("SHAIYA_TEST_ARTIFACTS"); dir != "" {
		for _, category := range []int{1, 2} {
			a.mallUI.Category = category
			gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
			a.sprites.Begin(1024, 768)
			a.drawMall(1024, 768)
			a.sprites.End()
			if err := render.SavePNG(filepath.Join(dir, fmt.Sprintf("mall-section-%d.png", category+1)), 1024, 768); err != nil {
				t.Fatal(err)
			}
		}
		a.mallUI.Category = 0
	}
	if dir := os.Getenv("SHAIYA_TEST_ARTIFACTS"); dir != "" {
		for category, products := range a.mall.products {
			for index, product := range products {
				if product.Code != "GX_Recreate_28" {
					continue
				}
				a.mallUI.Category = category
				a.mallUI.Scroll = max(0, index/2-2)
				gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
				a.sprites.Begin(1024, 768)
				a.drawMall(1024, 768)
				a.sprites.End()
				if err := render.SavePNG(filepath.Join(dir, "mall-removal-runes.png"), 1024, 768); err != nil {
					t.Fatal(err)
				}
			}
		}
		a.mallUI.Category, a.mallUI.Scroll = 0, 0
	}
	// The preview wears the selected equipment, or shows the mount alone.
	// The original catalog sells no mount; add one to exercise the vehicle.
	for id := uint8(1); id < 255; id++ {
		if def := a.itemsItem(mountItemType, id); def != nil && def.Range > 0 {
			a.mall.products[3] = append(a.mall.products[3], ui.MallProduct{Name: def.Name, ItemIDs: []uint32{mountItemType*1000 + uint32(id)}})
			break
		}
	}
	for _, want := range []struct {
		name  string
		match func(typ uint8) bool
	}{{"mall-preview-mount.png", func(typ uint8) bool { return typ == mountItemType }}, {"mall-preview-equipment.png", func(typ uint8) bool {
		s := inventoryEquipSlots(typ)
		return len(s) > 0 && s[0] <= 7
	}}} {
		found := false
		for category, products := range a.mall.products {
			for index, product := range products {
				if found || len(product.ItemIDs) == 0 || !want.match(uint8(product.ItemIDs[0]/1000)) {
					continue
				}
				found = true
				a.mallUI.Category, a.mallUI.Scroll, a.mallUI.Selected = category, max(0, index/2-2), index
				gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
				a.sprites.Begin(1024, 768)
				a.drawMall(1024, 768)
				a.sprites.End()
				if (a.mall.preview.vehicle != nil) != (want.name == "mall-preview-mount.png") || a.mall.preview.actor == nil && a.mall.preview.vehicle == nil {
					t.Fatalf("%s: preview not built for %s", want.name, product.Code)
				}
				if dir := os.Getenv("SHAIYA_TEST_ARTIFACTS"); dir != "" {
					if err := render.SavePNG(filepath.Join(dir, want.name), 1024, 768); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		if !found {
			t.Logf("%s: no catalog product", want.name)
		}
	}
	a.mallUI.Category, a.mallUI.Scroll, a.mallUI.Selected = 0, 0, -1
	a.mallUI.Position, a.mallUI.GiftPosition = ui.WindowPosition{}, ui.WindowPosition{}
	x, y := a.mallUI.Origin(1024, 768)
	click := func(dx, dy int) {
		a.updateMall(&platform.Input{Pressed: true, MouseDown: true, MouseX: x + dx, MouseY: y + dy}, 1024, 768)
		a.updateMall(&platform.Input{Clicked: true, MouseX: x + dx, MouseY: y + dy}, 1024, 768)
	}
	click(250, 106)
	if a.mallUI.Selected != 0 {
		t.Fatal("product not selected")
	}
	click(ui.MallBuyX+8, 540)
	if !a.mallConfirm.Visible || a.mall.modal != ui.MallBuy {
		t.Fatal("buy confirmation missing")
	}
	a.updateMallConfirm(&platform.Input{Keys: []platform.Key{platform.KeyEscape}}, 1024, 768)
	if a.mallConfirm.Visible || a.mall.pending != 0 {
		t.Fatal("cancelled purchase sent")
	}
	px, py, pw, ph := ui.MallPreviewRect()
	drawPreview := func() []byte {
		t.Helper()
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		a.sprites.Begin(1024, 768)
		a.drawMall(1024, 768)
		a.sprites.End()
		pixels := make([]byte, pw*ph*4)
		gl.ReadPixels(int32(x+px), int32(768-y-py-ph), int32(pw), int32(ph), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
		return pixels
	}
	beforeGiftBox := drawPreview()
	if a.mall.preview.actor == nil {
		t.Fatal("character preview did not load before opening Gift Box")
	}
	click(ui.MallGiftBoxX+10, 540)
	if !a.mallUI.GiftOpen {
		t.Fatal("gift box did not open")
	}
	a.state.Mall.Stored = map[uint8]proto.MallStoredItem{0: {Slot: 0, Type: 100, TypeID: 251, Count: 1}, 44: {Slot: 44, Type: 25, TypeID: 4, Count: 3}}
	if afterGiftBox := drawPreview(); !bytes.Equal(beforeGiftBox, afterGiftBox) {
		t.Fatal("opening Gift Box changed the unobstructed character preview")
	}
	if dir := os.Getenv("SHAIYA_TEST_ARTIFACTS"); dir != "" {
		if err := render.SavePNG(filepath.Join(dir, "mall-gifts-preview.png"), 1024, 768); err != nil {
			t.Fatal(err)
		}
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("mall GL error %#x", code)
	}
}
