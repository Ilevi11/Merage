//go:build integration

package scene

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

func TestDX11FieldTerrain(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if data == "" {
		t.Skip("set SHAIYA_DATA to a loose GX data directory")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()

	raw, err := arc.ReadFile("World/1.wld")
	if err != nil {
		t.Fatal(err)
	}
	field, err := world.ParseWLD(raw)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{WLD: field}
	if !w.heightsOnly() || w.side < 65 {
		t.Fatal("map 1 has no usable terrain")
	}
	decoder := NewAssets(arc)
	var tile decodedTexture
	var tileSize float32
	for _, layer := range field.Layers {
		if layer.Texture != "" {
			tile = decoder.readTexture("Terrain/Detail/" + DDSName(path.Base(layer.Texture)))
			if tile.err == nil {
				tileSize = layer.TileSize
				break
			}
		}
	}
	if tile.texture.RGBA == nil && tile.texture.DDS == nil {
		t.Fatalf("load map 1 terrain texture: %v", tile.err)
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Title: "GX DX11 terrain", Width: 320, Height: 240, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	width, height := win.GetFramebufferSize()
	device, err := dx11.Open(unsafe.Pointer(win.GetWin32Window()), width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()

	assets := NewDX11Assets(arc, device, "")
	texture := assets.uploadTexture(tile.texture, true)
	if !texture.Valid() {
		t.Fatalf("upload terrain texture: %v", assets.RenderError())
	}
	defer texture.Delete()
	const cells = 64
	start := (w.side - 1 - cells) / 8 * 4
	vertices, indices := outTerrain(w, start, start, cells, cells, 0, 0)
	mesh := assets.uploadMesh(vertices, indices, true)
	if err := assets.RenderError(); err != nil {
		t.Fatal(err)
	}
	defer mesh.Delete()

	center := float32(start+cells/2) * w.step
	ground := w.Height(center, center)
	view := render.LookAtLH(render.V3{center, ground + 150, center}, render.V3{center, ground, center}, render.V3{0, 0, 1})
	projection := render.OrthoOffCenterLH(-32, 32, -24, 24, 0.1, 512)
	scene := render.NewDX11Scene3D(device)
	scene.View, scene.Proj = view, projection
	mask := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}}, false)
	if !mask.Valid() {
		t.Fatalf("upload terrain mask: %v", assets.RenderError())
	}
	defer mask.Delete()
	reference := assets.newMesh(vertices, indices)
	defer reference.Delete()
	if err := assets.RenderError(); err != nil {
		t.Fatal(err)
	}
	drawTerrain := func(mesh *render.Mesh, ranges []render.TerrainRange, wantCalls int) *image.RGBA {
		t.Helper()
		if err := device.Clear([4]float32{1, 0, 1, 1}); err != nil {
			t.Fatal(err)
		}
		before := render.DrawCalls()
		scene.Begin()
		scene.SetTerrainRanges(ranges)
		scene.DrawTerrainSplats(mesh, []render.TerrainSplat{{Tile: texture, Mask: mask, TileSize: tileSize}}, nil, nil, len(ranges))
		scene.End()
		if err := scene.DX11Error(); err != nil {
			t.Fatal(err)
		}
		if calls := render.DrawCalls() - before; calls != wantCalls {
			t.Fatalf("terrain used %d draws, want %d", calls, wantCalls)
		}
		frame, err := device.Capture()
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
	split := uint32(len(indices) / 6 * 3)
	for _, gap := range []uint32{6, 192} {
		ranges := []render.TerrainRange{{Count: split}, {First: split + gap, Count: uint32(len(indices)) - split - gap}}
		want := drawTerrain(reference, ranges, 2)
		for range 2 {
			got := drawTerrain(mesh, ranges, 1)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("compact terrain changed frame pixels for a gap of %d indices", gap)
			}
		}
	}
	clear := color.RGBA{R: 255, B: 255, A: 255}
	scene.ClipPlane = [4]float32{1, 0, 0, -center}
	clipped := drawTerrain(mesh, nil, 1)
	left := clipped.RGBAAt(width/4, height/2) == clear
	right := clipped.RGBAAt(width*3/4, height/2) == clear
	if left == right {
		t.Fatalf("terrain clip plane should clear one side, got left=%t right=%t", left, right)
	}
	scene.ClipPlane = [4]float32{}
	drawTerrain(mesh, nil, 1)
	green := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{0, 255, 0, 255}}}, false)
	if !green.Valid() {
		t.Fatalf("upload UI texture: %v", assets.RenderError())
	}
	defer green.Delete()
	blue := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{0, 0, 255, 255}}}, false)
	if !blue.Valid() {
		t.Fatalf("upload second sprite texture: %v", assets.RenderError())
	}
	defer blue.Delete()
	overlayMask := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{
		W: 1, H: 1, Pix: []byte{255, 255, 255, 128},
	}}, false)
	if !overlayMask.Valid() {
		t.Fatalf("upload overlay mask: %v", assets.RenderError())
	}
	defer overlayMask.Delete()
	layers := []render.TerrainSplat{
		{Tile: texture, Mask: mask, TileSize: tileSize},
		{Tile: green, Mask: overlayMask, TileSize: 4},
		{Tile: blue, Mask: overlayMask, TileSize: 8},
	}
	drawLayers := func(grouped bool, wantCalls int) *image.RGBA {
		t.Helper()
		if err := device.Clear([4]float32{1, 0, 1, 1}); err != nil {
			t.Fatal(err)
		}
		before := render.DrawCalls()
		scene.Begin()
		if grouped {
			scene.DrawTerrainSplats(mesh, layers, nil, nil, 0)
		} else {
			for i, layer := range layers {
				scene.DrawTerrainLayer(mesh, layer, nil, nil, i == 0)
			}
		}
		scene.End()
		if err := scene.DX11Error(); err != nil {
			t.Fatal(err)
		}
		if calls := render.DrawCalls() - before; calls != wantCalls {
			t.Fatalf("terrain layers used %d draws, want %d", calls, wantCalls)
		}
		frame, err := device.Capture()
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
	serial, grouped := drawLayers(false, 3), drawLayers(true, 2)
	if !bytes.Equal(serial.Pix, grouped.Pix) {
		t.Fatal("grouped terrain changed the pixels from ordered layer draws")
	}
	sprites := render.NewDX11Sprites(16, device)
	defer sprites.Delete()
	sprites.Begin(width, height)
	before := render.DrawCalls()
	sprites.Draw(green, 4, 4, 32, 32, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	sprites.Draw(blue, 16, 16, 32, 32, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	sprites.End()
	if calls := render.DrawCalls() - before; calls != 1 {
		t.Fatalf("the two sprite textures used %d draws, want one", calls)
	}
	if err := sprites.DX11Error(); err != nil {
		t.Fatal(err)
	}
	frame, err := device.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(8, 8); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("DX11 sprite pixel = %v, want opaque green", got)
	}
	if got := frame.RGBAAt(20, 20); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("DX11 overlapping sprite pixel = %v, want opaque blue", got)
	}
	centerPixel := frame.RGBAAt(width/2, height/2)
	if centerPixel.R == 255 && centerPixel.G == 0 && centerPixel.B == 255 {
		t.Fatal("the terrain did not cover the center of the view")
	}
	t.Logf("DX11 map 1 drew %d triangles on %s", len(indices)/3, device.AdapterName())
}

func TestDX11RapidMap1TeleportsConverge(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if data == "" {
		t.Skip("set SHAIYA_DATA to a loose GX data directory")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Title: "GX DX11 rapid teleport", Width: 640, Height: 360, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	width, height := win.GetFramebufferSize()
	device, err := dx11.Open(unsafe.Pointer(win.GetWin32Window()), width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()

	assets := NewDX11Assets(arc, device, "")
	w, err := loadStreamedField(assets, "1")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	w.EnableAsyncStreaming()

	scene3d := render.NewDX11Scene3D(device)
	scene3d.Proj = render.PerspectiveFovLH(0.785398, float32(width)/float32(height), 0.1, 1000)

	stepAt := func(x, z float32) int {
		t.Helper()
		y := w.Height(x, z)
		eye := render.V3{x, y + 3, z - 5}
		target := render.V3{x, y + 1, z}
		scene3d.SetCameraView(eye, target, render.V3{0, 1, 0})
		w.UpdateVisibleCamera(eye, 500)
		w.PrepareTerrainOcclusion(scene3d, eye)
		if err := device.Clear([4]float32{0, 0, 0, 1}); err != nil {
			t.Fatal(err)
		}
		scene3d.Begin()
		terrainDraws := w.DrawOpaque(scene3d)
		scene3d.End()
		if err := scene3d.DX11Error(); err != nil {
			t.Fatalf("DX11 scene error: %v", err)
		}
		if err := assets.RenderError(); err != nil {
			t.Fatalf("DX11 asset error: %v", err)
		}
		return terrainDraws
	}

	jumps := [][2]float32{
		{932, 824},
		{616, 1540},
		{1412, 1542},
		{1676, 1468},
		{1748, 1808},
		{1504, 928},
		{1568, 412},
		{960, 792},
		{808, 1016},
	}
	for _, pos := range jumps {
		stepAt(pos[0], pos[1])
		time.Sleep(5 * time.Millisecond)
		stepAt(pos[0], pos[1])
	}

	last := jumps[len(jumps)-1]
	lastY := w.Height(last[0], last[1])
	lastEye := render.V3{last[0], lastY + 3, last[1] - 5}
	convergeStart := time.Now()
	lastProgress := convergeStart
	prevPending := len(w.stream.pending)
	prevTextures := len(w.stream.assets.textures)
	prevModels := len(w.stream.assets.models)
	prevBatches := len(w.stream.terrainBatches)
	frames := 0
	for !w.Ready() {
		if frames%32 == 0 {
			stepAt(last[0], last[1])
		} else {
			w.UpdateVisibleCamera(lastEye, 500)
			if err := assets.RenderError(); err != nil {
				t.Fatalf("DX11 asset error: %v", err)
			}
		}
		frames++
		curPending := len(w.stream.pending)
		curTextures := len(w.stream.assets.textures)
		curModels := len(w.stream.assets.models)
		curBatches := len(w.stream.terrainBatches)
		if curPending != prevPending || curTextures != prevTextures || curModels != prevModels || curBatches != prevBatches {
			lastProgress = time.Now()
		}
		if curPending == prevPending {
			time.Sleep(1 * time.Millisecond)
		}
		prevPending, prevTextures, prevModels, prevBatches = curPending, curTextures, curModels, curBatches
		if time.Since(lastProgress) > 5*time.Second {
			var front any
			if len(w.stream.pending) > 0 {
				front = w.stream.pending[0]
			}
			keys := make([]fieldAssetKey, 0, len(w.stream.loader.states))
			for k := range w.stream.loader.states {
				keys = append(keys, k)
			}
			t.Fatalf("rapid teleports stalled for 5s: pending=%d/%d front=%v decodedModels=%d outstanding=%d loaderStates=%d keys=%v",
				len(w.stream.pending), len(w.stream.order), front, w.stream.loader.decodedModels, w.stream.loader.outstanding, len(w.stream.loader.states), keys)
		}
		if time.Since(convergeStart) > 90*time.Second {
			t.Fatalf("rapid teleports exceeded 90s cap: pending=%d/%d decodedModels=%d outstanding=%d",
				len(w.stream.pending), len(w.stream.order), w.stream.loader.decodedModels, w.stream.loader.outstanding)
		}
	}
	if !w.stream.allTerrainResident {
		t.Fatal("allTerrainResident is false after initial convergence")
	}
	if len(w.stream.materials) != 4 {
		t.Fatalf("resident materials = %d, want 4", len(w.stream.materials))
	}
	if len(w.stream.terrainBatches) == 0 || len(w.stream.terrainBatches) != len(w.stream.mapTerrainBatches) {
		t.Fatalf("resident terrain batches = %d, want %d", len(w.stream.terrainBatches), len(w.stream.mapTerrainBatches))
	}

	// Verify single-frame (Frame 0) complete ground rendering across all 4 quadrants.
	quadrants := [][2]float32{
		{1748, 1808},
		{1568, 412},
		{616, 1540},
		{932, 824},
		{808, 1016},
	}
	for _, pos := range quadrants {
		draws := stepAt(pos[0], pos[1])
		if len(w.stream.terrainPending) != 0 {
			t.Fatalf("teleport to %v left terrainPending=%d on Frame 0", pos, len(w.stream.terrainPending))
		}
		for _, key := range w.stream.order {
			if key.x < 0 || key.z < 0 || key.x*terrainCellSamples >= w.side-1 || key.z*terrainCellSamples >= w.side-1 {
				continue
			}
			cell := w.stream.cells[key]
			if cell == nil || len(cell.parts) == 0 {
				t.Fatalf("teleport to %v missing terrain cell %v on Frame 0", pos, key)
			}
			for _, part := range cell.parts {
				if w.stream.terrainBatches[part.batch] == nil || part.rangeInBatch.Count == 0 {
					t.Fatalf("teleport to %v cell %v has invalid batch %v (%+v) on Frame 0", pos, key, part.batch, part.rangeInBatch)
				}
			}
		}
		if draws <= 0 {
			t.Fatalf("teleport to %v drew %d terrain batches on Frame 0, want > 0", pos, draws)
		}
	}

	for deadline := time.Now().Add(60 * time.Second); !w.Ready(); {
		if time.Now().After(deadline) {
			t.Fatalf("post-quadrant objects did not converge within 60s: pending=%d/%d decodedModels=%d outstanding=%d",
				len(w.stream.pending), len(w.stream.order), w.stream.loader.decodedModels, w.stream.loader.outstanding)
		}
		w.UpdateVisibleCamera(lastEye, 500)
		if err := assets.RenderError(); err != nil {
			t.Fatalf("DX11 asset error: %v", err)
		}
		time.Sleep(1 * time.Millisecond)
	}
	terrainDraws := stepAt(last[0], last[1])
	if len(w.stream.cells) == 0 || len(w.stream.cells) != len(w.stream.order) {
		t.Fatalf("resident cells mismatch: cells=%d order=%d", len(w.stream.cells), len(w.stream.order))
	}
	for _, key := range w.stream.order {
		cell := w.stream.cells[key]
		if cell == nil {
			t.Fatalf("missing resident cell %v", key)
		}
		for _, part := range cell.parts {
			if w.stream.terrainBatches[part.batch] == nil || part.rangeInBatch.Count == 0 {
				t.Fatalf("cell %v has invalid terrain batch %v (%+v)", key, part.batch, part.rangeInBatch)
			}
		}
	}
	if terrainDraws <= 0 {
		t.Fatalf("final frame drew %d terrain batches, want > 0", terrainDraws)
	}
	t.Logf("rapid teleports converged in %v (%d frames, %d cells, %d terrain batches, %d terrain draws)",
		time.Since(convergeStart), frames, len(w.stream.cells), len(w.stream.terrainBatches), terrainDraws)
}
