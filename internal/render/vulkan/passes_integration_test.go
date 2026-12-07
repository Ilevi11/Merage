//go:build integration

package vulkan

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"os"
	"testing"
	"unsafe"
)

func testPassDevice(t *testing.T) *Device {
	t.Helper()
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return d
}

func testPassFrame(t *testing.T, d *Device) *Frame {
	t.Helper()
	frame, err := d.NewFrame(32, 32, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(frame.Close)
	return frame
}

func TestQueuedTexturePasses(t *testing.T) {
	d := testPassDevice(t)
	parent, reflection, shadow := testPassFrame(t, d), testPassFrame(t, d), testPassFrame(t, d)
	vertices := []SpriteVertex{
		{Position: [2]float32{0, 0}, UV: [2]float32{0, 0}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{32, 0}, UV: [2]float32{1, 0}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{32, 32}, UV: [2]float32{1, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{0, 32}, UV: [2]float32{0, 1}, Color: [4]float32{1, 1, 1, 1}},
	}
	quad := []SpriteVertex{vertices[0], vertices[1], vertices[2], vertices[0], vertices[2], vertices[3]}
	draw := func(frame *Frame, texture *SpriteTexture) {
		frame.Add(quad, texture, nil, SpriteOptions{Size: [2]float32{32, 32}, PixelScale: 1})
	}
	queue := func(clear [4]float32) {
		t.Helper()
		silhouette, err := reflection.QueueTexture(shadow, clear)
		if err != nil {
			t.Fatal(err)
		}
		draw(reflection, silhouette)
		reflected, err := parent.QueueTexture(reflection, [4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		draw(parent, reflected)
	}
	queue([4]float32{1, 0, 0, 1})
	parent.Reset() // The window may skip an acquired frame before submission.
	if reflection.TextureReady() || shadow.TextureReady() {
		t.Fatal("discarded child rendered before its parent")
	}
	reflection.Reset()
	shadow.Reset()
	queue([4]float32{0, 1, 0, 1})
	pixels, err := parent.Capture([4]float32{1, 0, 0, 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := pixels.NRGBAAt(16, 16); got != (color.NRGBA{G: 255, A: 255}) {
		t.Fatalf("nested passes returned %v", got)
	}
	if !reflection.TextureReady() || !shadow.TextureReady() {
		t.Fatal("submitted child textures were not marked ready")
	}
}

func TestSkinInstancesMatchIndependentPalettes(t *testing.T) {
	d := testPassDevice(t)
	var frame *Frame
	type skinTestVertex struct {
		Position, Normal [3]float32
		UV               [2]float32
		Weights          [3]float32
		Bones            [4]uint8
	}
	vertices := []skinTestVertex{
		{[3]float32{-.3, -.55, .5}, [3]float32{0, 1, 0}, [2]float32{0, 0}, [3]float32{.3, .7, 0}, [4]uint8{0, 1}},
		{[3]float32{.3, -.55, .5}, [3]float32{0, 1, 0}, [2]float32{1, 0}, [3]float32{.3, .7, 0}, [4]uint8{0, 1}},
		{[3]float32{.3, .55, .5}, [3]float32{0, 1, 0}, [2]float32{1, 1}, [3]float32{.7, .2, .1}, [4]uint8{0, 1, 2}},
		{[3]float32{-.3, .55, .5}, [3]float32{0, 1, 0}, [2]float32{0, 1}, [3]float32{.7, .2, .1}, [4]uint8{0, 1, 2}},
	}
	mesh, err := d.NewSkinMesh(unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*skinStride), []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	palettes := [][16]float32{identity, identity, identity, identity, identity, identity, identity, identity, identity}
	palettes[1][13], palettes[2][13], palettes[5][12] = .25, -.25, .125
	instances := make([]SkinInstance, 3)
	for i, x := range []float32{-.6, 0, .6} {
		matrix := identity
		matrix[12] = x
		instances[i] = SkinInstance{World: matrix, View: matrix, Projection: matrix, Palette: [4]int32{int32(3 * i), 3}}
	}
	instances[1].Palette[2] = int32(math.Float32bits(.45))
	uniforms := SceneUniforms{
		ClipPlane: [4]float32{0, 1, 0, .3}, LightAmbient: [4]float32{0, -1, 0, .25},
		Tint: [4]float32{1, 1, 1, 1}, FogTileAlpha: [4]float32{0, 0, 0, -1}, MaterialFlags: [4]uint32{10},
	}
	raster := MeshRaster{DepthTest: true, DepthWrite: true}
	capture := func(batch bool) *image.NRGBA {
		t.Helper()
		frame.Reset()
		if batch {
			frame.AppendSkinPalettes(palettes[:1])
			base := frame.AppendSkinPalettes(palettes)
			frame.AddSkinInstances(mesh, uniforms, MeshMaterial{}, raster, instances[:1], base)
			frame.AddSkinInstances(mesh, uniforms, MeshMaterial{}, raster, instances[1:], base)
		} else {
			for _, instance := range instances {
				uniforms.Model, uniforms.ModelView, uniforms.ModelViewProjection = instance.World, instance.View, instance.Projection
				uniforms.UVTimeFade[3] = math.Float32frombits(uint32(instance.Palette[2]))
				start := instance.Palette[0]
				palette := frame.AddSkinPalette(palettes[start : start+3])
				frame.AddSkinned(mesh, uniforms, MeshMaterial{}, raster, palette)
			}
			uniforms.UVTimeFade[3] = 0
		}
		result, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	// Exercise both native clip distance and the fragment-clip fallback.
	native := d.clip
	for _, clip := range []bool{native, false} {
		d.clip = clip
		// Clip capability is invariant on production devices. Use a fresh
		// target to ensure the second case builds its own pipelines.
		frame = testPassFrame(t, d)
		serial, batched := capture(false), capture(true)
		if serial.NRGBAAt(7, 14).R == 0 || !bytes.Equal(serial.Pix, batched.Pix) {
			t.Fatalf("skin instances differ from independent draws with native clip=%v", clip)
		}
		if !native {
			break
		}
	}
}

func TestTerrainOverlaysMatchOrderedLayers(t *testing.T) {
	d := testPassDevice(t)
	if d.MapBatchLimit() == 0 {
		t.Skip("adapter does not support indexed texture arrays")
	}
	d.maxIndirect = 2
	frame := testPassFrame(t, d)
	vertices := [][10]float32{
		{-1, -1, .5, 0, 1, 0, 0, 0, 0, 0}, {1, -1, .5, 0, 1, 0, 1, 0, 8, 0},
		{1, 1, .5, 0, 1, 0, 1, 1, 8, 8}, {-1, 1, .5, 0, 1, 0, 0, 1, 0, 8},
	}
	mesh, err := d.NewMesh(unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride), []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	rgba := func(pixels []byte) *SpriteTexture {
		t.Helper()
		texture, err := d.uploadRGBA(uint32(len(pixels)/4), 1, pixels)
		if err != nil {
			t.Fatal(err)
		}
		sprite := &SpriteTexture{device: d, image: texture}
		t.Cleanup(sprite.Close)
		return sprite
	}
	mask := rgba([]byte{0, 0, 0, 100})
	red := rgba([]byte{230, 0, 0, 255, 140, 0, 0, 255})
	green := rgba([]byte{0, 230, 0, 255, 0, 140, 0, 255})
	light := rgba([]byte{255, 180, 255, 255})
	blocks, err := d.NewTerrainBitsTexture(1, []byte{2})
	if err != nil {
		t.Fatal(err)
	}
	defer blocks.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		Fog: [4]float32{.2, .3, .4}, ClipPlane: [4]float32{1, 0, 0, .5},
		FogTileAlpha: [4]float32{0, 3, 3, 7.5 / 255}, MaterialFlags: [4]uint32{1, 0, 1},
	}
	raster := MeshRaster{Blend: MeshAlpha, DepthTest: true, DepthWrite: true}
	material := MeshMaterial{Textures: [8]*SpriteTexture{nil, nil, light, nil, nil, nil, nil, blocks}}
	ranges := []MeshRange{{0, 3}, {3, 3}}
	for i, tex := range []*SpriteTexture{red, green} {
		serial := material
		serial.Textures[0], serial.Textures[1], serial.Repeat[1] = mask, tex, true
		layer := uniforms
		layer.FogTileAlpha[2], layer.MaterialFlags[3] = float32(3+2*i), uint32(2*i)
		frame.AddMeshRanges(mesh, layer, serial, raster, ranges)
	}
	clear := [4]float32{0, 0, 0, 1}
	serial, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	frame.Reset()
	uniforms.Projector[0], uniforms.Projector[1], uniforms.Projector[9] = 3, 5, 2
	textures := []MapBatchTexture{{Image: mask}, {Image: red, Repeat: true}, {Image: mask}, {Image: green, Repeat: true}}
	if calls := frame.AddTerrainOverlays(mesh, uniforms, material, raster, textures, ranges); calls != 2 {
		t.Fatalf("4 indirect draws with adapter limit 2 used %d calls", calls)
	}
	batch, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	if serial.NRGBAAt(16, 16).G == 0 || !bytes.Equal(serial.Pix, batch.Pix) {
		t.Fatal("terrain overlay batch changed layer color, lighting, clipping or blend order")
	}
}

func TestPackedEffectsKeepTextureAndBlendOrder(t *testing.T) {
	d := testPassDevice(t)
	if !d.SupportsEffectBatches() {
		t.Skip("adapter does not support effect texture arrays and tint")
	}
	frame := testPassFrame(t, d)
	vertices := [][10]float32{
		{-.75, -.75, .5, 0, 1, 0, 0, 0}, {.75, -.75, .5, 0, 1, 0, 1, 0},
		{.75, .75, .5, 0, 1, 0, 1, 1}, {-.75, .75, .5, 0, 1, 0, 0, 1},
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	var geometry MapGeometry
	defer geometry.Close()
	meshes := make([]*Mesh, 3)
	draws := make([]MapBatchDraw, 3)
	instances := make([]MeshInstance, 3)
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	for i, rgba := range [][]byte{{240, 10, 0, 200}, {0, 200, 25, 160}, {18, 0, 250, 220}} {
		texture, err := d.uploadRGBA(1, 1, rgba)
		if err != nil {
			t.Fatal(err)
		}
		sprite := &SpriteTexture{device: d, image: texture}
		defer sprite.Close()
		meshes[i], err = d.NewMesh(data, []uint32{0, 1, 2, 0, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		defer meshes[i].Close()
		packed, ok := geometry.Include(meshes[i], 1<<20, 1<<20)
		if !ok {
			t.Fatal("could not pack test geometry")
		}
		pose := identity
		pose[12] = float32(i-1) * .125
		draws[i] = MapBatchDraw{Range: packed, First: i, Count: 1, Texture: MapBatchTexture{Image: sprite, Repeat: i == 1}}
		instances[i] = MeshInstance{Model: pose, ModelView: pose, ModelViewProjection: pose, Color: [4]float32{1, .8, .6, .3 + .1*float32(i)}}
	}
	uniforms := SceneUniforms{MaterialFlags: [4]uint32{3}, ClipPlane: [4]float32{1, 0, 0, .5}}
	raster := MeshRaster{Blend: MeshAlpha, InstanceColor: true, DepthTest: true}
	for i, draw := range draws {
		material := MeshMaterial{Textures: [8]*SpriteTexture{draw.Texture.Image}, Repeat: [8]bool{draw.Texture.Repeat}}
		frame.AddMeshInstances(meshes[i], uniforms, material, raster, instances[i:i+1])
	}
	clear := [4]float32{0, 0, 0, 1}
	serial, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	frame.Reset()
	frame.AddMapBatch(&geometry, draws, instances, uniforms, raster)
	packed, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	center := serial.NRGBAAt(16, 16)
	if center.R == 0 || center.G == 0 || center.B == 0 || !bytes.Equal(serial.Pix, packed.Pix) {
		t.Fatalf("packing overlays changed the submitted colors or blend order: %v vs %v", center, packed.NRGBAAt(16, 16))
	}
}

func TestTextureUploadsShareStagingAndRetireSafely(t *testing.T) {
	d := testPassDevice(t)
	frame := testPassFrame(t, d)
	d.EnableTextureBatches()
	first, err := d.uploadRGBA(1, 1, []byte{255, 0, 0, 255})
	if err != nil {
		t.Fatal(err)
	}
	second, err := d.uploadRGBA(1, 1, []byte{0, 255, 0, 255})
	if err != nil {
		t.Fatal(err)
	}
	keep := &SpriteTexture{device: d, image: second}
	defer keep.Close()
	staging := d.uploads.staging.buffer
	if len(d.uploads.copies) != 2 || staging == 0 || d.uploads.copies[1].regions[0].BufferOffset == 0 {
		t.Fatal("the two textures did not share staging")
	}
	first.close(d)
	quad := []SpriteVertex{
		{Position: [2]float32{0, 0}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{32, 0}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{32, 32}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{0, 0}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{32, 32}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [2]float32{0, 32}, Color: [4]float32{1, 1, 1, 1}},
	}
	frame.Add(quad, keep, nil, SpriteOptions{Size: [2]float32{32, 32}, PixelScale: 1})
	pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := pixels.NRGBAAt(16, 16); got != (color.NRGBA{G: 255, A: 255}) {
		t.Fatalf("the sampled upload produced %v", got)
	}
	third, err := d.uploadRGBA(1, 1, []byte{0, 0, 255, 255})
	if err != nil {
		t.Fatal(err)
	}
	defer third.close(d)
	if d.uploads.staging.buffer != staging {
		t.Fatal("a completed batch did not recycle its staging buffer")
	}
}

func TestEffectKeyframesMatchSampledGeometry(t *testing.T) {
	d := testPassDevice(t)
	if !d.SupportsEffectKeyframes() {
		t.Skip("adapter lacks the pose attribute")
	}
	frame := testPassFrame(t, d)
	vertices := [][10]float32{
		{-.65, -.45, .5, 0, 0, 0, 0, 0}, {.65, -.45, .5, 0, 0, 0, 1, 0},
		{.65, .45, .5, 0, 0, 0, 1, 1}, {-.65, .45, .5, 0, 0, 0, 0, 1},
	}
	indices := []uint32{0, 1, 2, 0, 2, 3}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	mesh, err := d.NewMesh(data, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	keys := make([]EffectKeyVertex, 8)
	for i, v := range vertices {
		keys[i].Position = [4]float32{v[0], v[1], v[2]}
		keys[i].UV = [4]float32{v[6], v[7]}
		keys[4+i].Position = [4]float32{v[0]*.8 + .2, v[1]*1.3 + .1, v[2]}
		keys[4+i].UV = [4]float32{v[6] * .6, v[7] * .7}
	}
	if err := mesh.SetEffectKeys(keys); err != nil {
		t.Fatal(err)
	}
	image, err := d.uploadRGBA(2, 1, []byte{230, 180, 140, 255, 0, 90, 25, 255})
	if err != nil {
		t.Fatal(err)
	}
	texture := &SpriteTexture{device: d, image: image}
	defer texture.Close()
	material := MeshMaterial{Textures: [8]*SpriteTexture{texture}}
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{MaterialFlags: [4]uint32{3}, ClipPlane: [4]float32{1, 0, 0, .5}}
	raster := MeshRaster{Blend: MeshAlpha, DepthTest: true, InstanceColor: true}
	instances := make([]MeshInstance, 2)
	for i, fraction := range []float32{.375, 1.25} {
		world := identity
		world[12] = float32(i) * .26
		instances[i] = MeshInstance{Model: world, ModelView: world, ModelViewProjection: world,
			Color: [4]float32{.9, .8, .7, .5}, EffectPose: [4]float32{0, 4, fraction}}
		for j := range vertices {
			a, b := keys[j], keys[j+4]
			for axis := range 3 {
				vertices[j][axis] = a.Position[axis] + (b.Position[axis]-a.Position[axis])*fraction
			}
			for axis := range 2 {
				vertices[j][6+axis] = a.UV[axis] + (b.UV[axis]-a.UV[axis])*fraction
			}
		}
		frame.AddStreamedMeshInstances(data, indices, uniforms, material, raster, instances[i:i+1])
	}
	clear := [4]float32{0, 0, 0, 1}
	cpu, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	frame.Reset()
	raster.EffectKeyframes = true
	frame.AddMeshInstances(mesh, uniforms, material, raster, instances)
	gpu, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	if cpu.NRGBAAt(16, 16).G == 0 || !bytes.Equal(cpu.Pix, gpu.Pix) {
		t.Fatal("GPU interpolation changed animated vertex or texture coordinates")
	}
}

func TestScaledScenePreservesColorAndDepth(t *testing.T) {
	device := testPassDevice(t)
	frame := testPassFrame(t, device)
	if err := frame.SetSceneSize(16, 16); err != nil {
		t.Fatal(err)
	}
	if w, h := frame.SceneSize(); w != 16 || h != 16 {
		t.Skip("adapter lacks depth blitting")
	}
	vertices := [][10]float32{{-1, -1, .625}, {1, -1, .625}, {1, 1, .625}, {-1, 1, .625}}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	mesh, err := device.NewMesh(data, []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		Tint: [4]float32{1, 0, 0, 1}, MaterialFlags: [4]uint32{5},
	}
	for _, samples := range append([]int{1}, frame.SupportedMSAASamples()...) {
		frame.Reset()
		if err := frame.SetMSAA(samples); err != nil {
			t.Fatal(err)
		}
		frame.AddMesh(mesh, uniforms, MeshMaterial{}, MeshRaster{DepthTest: true, DepthWrite: true})
		if _, ok := frame.RequestNameDepth(32, 32); !ok {
			t.Fatal("failed to capture full-resolution depth")
		}
		pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if pixel := pixels.NRGBAAt(29, 29); pixel != (color.NRGBA{R: 255, A: 255}) {
			t.Fatalf("%dx: upscaled color = %v", samples, pixel)
		}
		if depth, ok := frame.DepthAt(29, 29, 32, 32); !ok || math.Abs(float64(depth-.625)) > 1e-6 {
			t.Fatalf("%dx: upscaled depth = %g (valid = %t)", samples, depth, ok)
		}
	}
}

func TestHoverDepthNeighborhood(t *testing.T) {
	device := testPassDevice(t)
	frame := testPassFrame(t, device)
	for _, clearDepth := range []float32{0, 1} {
		frame.Reset()
		frame.SetDepthClear(clearDepth)
		if _, ok := frame.RequestNameDepth(32, 32); !ok {
			t.Fatal("annotation depth unavailable")
		}
		frame.RequestHoverDepth(0, 31)
		if _, ok := frame.HoverDepthAt(0, 31, 32, 32); ok {
			t.Fatal("hover returned data before submission")
		}
		if err := frame.Render([4]float32{0, 0, 0, 1}); err != nil {
			t.Fatal(err)
		}
		for _, point := range [][2]int{{0, 31}, {4, 27}} {
			if depth, ok := frame.HoverDepthAt(point[0], point[1], 32, 32); !ok || depth != 1 {
				t.Fatalf("hover at %v = (%g, %t)", point, depth, ok)
			}
			if depth, ok := frame.SettledHoverDepthAt(point[0], point[1], 32, 32); !ok || depth != 1 {
				t.Fatalf("settled hover at %v = (%g, %t)", point, depth, ok)
			}
		}
		if _, ok := frame.HoverDepthAt(5, 31, 32, 32); ok {
			t.Fatal("hover returned a value outside the captured neighborhood")
		}
	}
}

func TestSpriteTextureBatchPreservesOrderAndViewportBoundaries(t *testing.T) {
	d := testPassDevice(t)
	frame := testPassFrame(t, d)
	var textures [spriteColorSlots + 1]*SpriteTexture
	for i := range textures {
		image, err := d.uploadRGBA(1, 1, []byte{byte(31 * i), byte(255 - 24*i), 140, 128})
		if err != nil {
			t.Fatal(err)
		}
		textures[i] = &SpriteTexture{device: d, image: image}
		defer textures[i].Close()
	}
	options := SpriteOptions{Size: [2]float32{32, 32}, PixelScale: 1}
	quad := []SpriteVertex{
		{Position: [2]float32{0, 0}, Color: [4]float32{1, 1, 1, 1}, Label: [2]float32{-1, 0}},
		{Position: [2]float32{32, 0}, Color: [4]float32{1, 1, 1, 1}, Label: [2]float32{-1, 0}},
		{Position: [2]float32{32, 32}, Color: [4]float32{1, 1, 1, 1}, Label: [2]float32{-1, 0}},
		{Position: [2]float32{0, 0}, Color: [4]float32{1, 1, 1, 1}, Label: [2]float32{-1, 0}},
		{Position: [2]float32{32, 32}, Color: [4]float32{1, 1, 1, 1}, Label: [2]float32{-1, 0}},
		{Position: [2]float32{0, 32}, Color: [4]float32{1, 1, 1, 1}, Label: [2]float32{-1, 0}},
	}
	var reference []byte
	for _, batch := range []bool{false, true} {
		frame.Reset()
		calls := 0
		add := func(texture *SpriteTexture, options SpriteOptions) {
			if !batch {
				frame.spriteFence = len(frame.batches)
			}
			if frame.Add(quad, texture, nil, options) {
				calls++
			}
		}
		for i, texture := range textures {
			add(texture, options)
			if i == 4 {
				add(textures[0], options)
			}
		}
		frame.InViewport(2, 2, 18, 18, func() {})
		add(textures[8], options)
		add(textures[1], options)
		options.Blend = SpriteAddAlpha
		add(textures[2], options)
		options.Blend = SpriteAlpha
		want := 13
		if batch {
			want = 4
		}
		if calls != want || len(frame.batches) != want {
			t.Fatalf("batched=%v: got %d calls and %d batches, want %d", batch, calls, len(frame.batches), want)
		}
		if overlay := frame.overlays[0]; overlay.sprites != want-2 && batch {
			t.Fatalf("viewport split sprites at %d, want %d", overlay.sprites, want-2)
		}
		pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if !batch {
			reference = pixels.Pix
			if p := pixels.NRGBAAt(15, 15); p.R == 0 || p.G == 0 {
				t.Fatalf("reference drew no sprites at sample: %v", p)
			}
		} else if !bytes.Equal(reference, pixels.Pix) {
			t.Fatal("texture batching changed the blended sprite image")
		}
	}
}

func TestSceneDescriptorsReuseSetsAndReplaceTextures(t *testing.T) {
	d := testPassDevice(t)
	f := testPassFrame(t, d)
	vertices := [][10]float32{{-1, -1, .5, 0, 1}, {1, -1, .5, 0, 1}, {1, 1, .5, 0, 1}, {-1, 1, .5, 0, 1}}
	mesh, err := d.NewMesh(unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride), []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	texture := func(r, g byte) *SpriteTexture {
		t.Helper()
		img, err := d.uploadRGBA(1, 1, []byte{r, g, 0, 255})
		if err != nil {
			t.Fatal(err)
		}
		return &SpriteTexture{device: d, image: img}
	}
	red, green := texture(255, 0), texture(0, 255)
	defer red.Close()
	defer green.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	u := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		LightAmbient: [4]float32{0, -1, 0, 1}, FogTileAlpha: [4]float32{0, 0, 0, -1},
	}
	capture := func(texture *SpriteTexture, want color.NRGBA) {
		t.Helper()
		f.Reset()
		f.AddMesh(mesh, u, MeshMaterial{Textures: [sceneTextureCount]*SpriteTexture{texture}}, MeshRaster{MapMaterial: true})
		pixels, err := f.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if got := pixels.NRGBAAt(16, 16); got != want {
			t.Fatalf("center pixel = %v, want %v", got, want)
		}
	}
	capture(red, color.NRGBA{R: 255, A: 255})
	set := f.scene.sets[0]
	capture(red, color.NRGBA{R: 255, A: 255})
	red.Close()
	capture(green, color.NRGBA{G: 255, A: 255})
	if f.scene.sets[0] != set {
		t.Fatal("changing a scene material allocated a new descriptor set")
	}
}

func TestDistortionWarpsWorldBeforeUI(t *testing.T) {
	device := testPassDevice(t)
	frame, err := device.NewFrame(128, 128, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	whiteImage, err := device.uploadRGBA(1, 1, []byte{255, 255, 255, 255})
	if err != nil {
		t.Fatal(err)
	}
	white := &SpriteTexture{device: device, image: whiteImage}
	defer white.Close()
	vertices := [][10]float32{{-1, -1, .5}, {0, -1, .5}, {0, 1, .5}, {-1, 1, .5}}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	mesh, err := device.NewMesh(data, []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{Model: identity, ModelView: identity, ModelViewProjection: identity,
		Tint: [4]float32{1, 0, 0, 1}, MaterialFlags: [4]uint32{5}}
	capture := func(strength float32) *image.NRGBA {
		t.Helper()
		frame.Reset()
		frame.SetDistortion(strength, .4, 42)
		frame.AddMesh(mesh, uniforms, MeshMaterial{}, MeshRaster{})
		green := [4]float32{0, 1, 0, 1}
		vertex := func(x, y float32) SpriteVertex {
			return SpriteVertex{Position: [2]float32{x, y}, Color: green, Label: [2]float32{-1, 0}}
		}
		a, b, c, d := vertex(60, 8), vertex(68, 8), vertex(68, 16), vertex(60, 16)
		frame.Add([]SpriteVertex{a, b, c, a, c, d}, white, nil, SpriteOptions{Size: [2]float32{128, 128}, PixelScale: 1})
		im, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		return im
	}
	plain, warped := capture(0), capture(1)
	if bytes.Equal(plain.Pix, warped.Pix) {
		t.Fatal("distortion did not warp the scene")
	}
	for y := 8; y < 16; y++ {
		for x := 60; x < 68; x++ {
			if want := (color.NRGBA{G: 255, A: 255}); plain.NRGBAAt(x, y) != want || warped.NRGBAAt(x, y) != want {
				t.Fatalf("the overlay changed at %d, %d", x, y)
			}
		}
	}
}
