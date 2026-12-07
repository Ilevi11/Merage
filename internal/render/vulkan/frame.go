package vulkan

import (
	"fmt"
	"image"
	"time"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	vk "github.com/bbredesen/go-vk"
)

// SpriteTexture owns a sampled RGBA texture. Close it after the last frame
// that references it and before its Device is closed.
type SpriteTexture struct {
	device *Device
	image  attachment
	users  int
	closed bool
}

func (d *Device) NewSpriteTexture(source img.Texture) (*SpriteTexture, error) {
	var image attachment
	var err error
	switch {
	case source.DDS != nil:
		image, err = d.uploadDDS(source.DDS)
	case source.RGBA != nil:
		image, err = d.uploadRGBA(uint32(source.RGBA.W), uint32(source.RGBA.H), source.RGBA.Pix)
	default:
		err = fmt.Errorf("empty Vulkan texture")
	}
	if err != nil {
		return nil, err
	}
	return &SpriteTexture{device: d, image: image}, nil
}

// Valid reports whether the texture is still available for new draws.
func (t *SpriteTexture) Valid() bool {
	return t != nil && !t.closed && t.device != nil
}

func (t *SpriteTexture) Close() {
	if t == nil || t.closed {
		return
	}
	t.closed = true
	t.destroyIfUnused()
}

func (t *SpriteTexture) destroyIfUnused() {
	if t.closed && t.users == 0 && t.device != nil {
		t.image.close(t.device)
		t.device = nil
	}
}

// SpriteOptions selects the shader state for a batch of GX UI vertices.
type SpriteOptions struct {
	Blend                   SpriteBlend
	Size                    [2]float32
	PixelScale              float32
	MaskMode                int32
	Circle                  [3]float32
	Grayscale               bool
	Repeat                  bool
	NameDepth, ReverseDepth bool
}

// Frame records GX scene and UI draws for a fixed-size target. Reset it
// before recording a new frame.
type Frame struct {
	distortion, distortionPhase float32
	distortionSeed              uint32

	background                 *[4]float32
	writeAlpha                 bool
	colorCopies                []colorCopy
	annotation                 *nameDepth
	hoverArea                  vk.Rect2D
	depthRequested, depthReady bool
	textureTarget              *SpriteTexture
	pending                    *frameSubmission
	textureReady               bool
	texturePasses              []texturePass
	queuedBy                   *Frame
	sceneScissor               vk.Rect2D
	overlays                   []sceneOverlay
	paletteMatrices            [][16]float32
	palettes                   []skinPalette
	device                     *Device
	target                     *offscreen
	scaled                     *offscreen
	pass                       *spritePass
	fallback                   *SpriteTexture
	sampler, repeatSampler     vk.Sampler
	vertices                   []SpriteVertex
	batches                    []spriteBatch
	spriteFence                int
	retained                   []*SpriteTexture
	meshes                     []sceneDraw
	indirect                   []vk.DrawIndexedIndirectCommand
	streamedMapRanges          []*streamedMapRange
	mapPackBytes               int
	mapPackTime                time.Duration
	effectUploads              uint8
	instances                  []MeshInstance
	clothPositions             [][4]float32
	skinInstances              []SkinInstance
	skinPalettes               [][16]float32
	mapTextures                []MapBatchTexture
	meshVertices               []byte
	meshIndices                []uint32
	streamedTopologies         map[streamedTopologyKey]streamedTopology
	scene                      *scenePass
	depth                      float32
	post                       *postEffects
	fxaa                       bool
	sharpen, grade, bloom      int        // GX scene enhancement levels (0 = off)
	aoLevel                    int        // GX ambient occlusion (0 = off)
	aoNear, aoFar              float32    // world camera depth range for AO
	sunShadow                  int        // GX screen-space sun shadows (0 = off)
	sunRay                     [5]float32 // view-space x/z, y/z scales and direction to the sun
	atmos                      Atmosphere // GX haze, sun shafts and clouds
	temporal                   *temporalAA
	temporalInput              *temporalFrame
	temporalSequence           uint64
	glow, brightness           int
	err                        error
	timing                     frameTiming
}

func (d *Device) NewFrame(width, height uint32, writeAlpha bool) (*Frame, error) {
	return d.newFrame(width, height, writeAlpha, vk.SAMPLE_COUNT_1_BIT, false)
}

func (d *Device) NewPortraitFrame(width, height uint32) (*Frame, error) {
	return d.newFrame(width, height, false, vk.SAMPLE_COUNT_4_BIT, true)
}

func (d *Device) NewShadowFrame(side uint32) (*Frame, error) {
	return d.newFrame(side, side, true, vk.SAMPLE_COUNT_1_BIT, true)
}

func (d *Device) newFrame(width, height uint32, writeAlpha bool, samples vk.SampleCountFlagBits, preferD24 bool) (*Frame, error) {
	frame := &Frame{device: d, depth: 1, brightness: -1, writeAlpha: writeAlpha}
	var err error
	frame.target, err = d.newOffscreenSamples(width, height, samples, preferD24)
	if err == nil {
		frame.pass, err = d.newSpritePass(colorFormat, frame.target.depthFormat, writeAlpha)
	}
	if err == nil {
		frame.fallback, err = d.NewSpriteTexture(img.Texture{
			RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}},
		})
	}
	if err == nil {
		sampler := vk.SamplerCreateInfo{
			MagFilter: vk.FILTER_LINEAR, MinFilter: vk.FILTER_LINEAR,
			MipmapMode: vk.SAMPLER_MIPMAP_MODE_LINEAR, MaxLod: vk.LOD_CLAMP_NONE,
			AddressModeU: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeV: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeW: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		}
		frame.sampler, err = vk.CreateSampler(d.logical, &sampler, nil)
		if err == nil {
			sampler.AddressModeU, sampler.AddressModeV = vk.SAMPLER_ADDRESS_MODE_REPEAT, vk.SAMPLER_ADDRESS_MODE_REPEAT
			frame.repeatSampler, err = vk.CreateSampler(d.logical, &sampler, nil)
		}
		if err != nil {
			err = fmt.Errorf("create Vulkan sprite sampler: %w", err)
		}
	}
	if err != nil {
		frame.Close()
		return nil, err
	}
	return frame, nil
}

func (f *Frame) Close() {
	if f.device == nil {
		return
	}
	f.Reset()
	if f.timing.pool != 0 {
		vk.DestroyQueryPool(f.device.logical, f.timing.pool, nil)
	}
	if f.annotation != nil {
		f.annotation.close()
	}
	if f.textureTarget != nil {
		// The texture may be retained by a parent frame that has yet to
		// submit. Transfer ownership before tearing down the other targets.
		f.target.color = attachment{}
		f.textureTarget.Close()
	}
	if f.pass != nil {
		f.pass.close()
	}
	if f.scene != nil {
		f.scene.close()
	}
	if f.post != nil {
		f.post.close()
	}
	if f.temporal != nil {
		f.temporal.close()
	}
	if f.sampler != 0 {
		vk.DestroySampler(f.device.logical, f.sampler, nil)
	}
	if f.repeatSampler != 0 {
		vk.DestroySampler(f.device.logical, f.repeatSampler, nil)
	}
	f.fallback.Close()
	if f.scaled != nil {
		f.scaled.close()
	}
	if f.target != nil {
		f.target.close()
	}
	*f = Frame{}
}

func (f *Frame) Reset() {
	if f.pending != nil {
		if err := f.pending.wait(); err != nil {
			f.RecordError(err)
			return
		}
	}
	f.releaseTexturePasses(false)
	if f.queuedBy != nil {
		f.queuedBy.RecordError(fmt.Errorf("Vulkan texture pass was reset before submission"))
		f.queuedBy = nil
	}
	for _, texture := range f.retained {
		texture.users--
		texture.destroyIfUnused()
	}
	clear(f.retained)
	f.retained = f.retained[:0]
	clear(f.batches)
	f.vertices = f.vertices[:0]
	f.batches = f.batches[:0]
	f.spriteFence = 0
	for i := range f.meshes {
		mesh := f.meshes[i].mesh
		if mesh != nil {
			mesh.references--
			mesh.destroyIfUnused()
		}
	}
	clear(f.meshes)
	f.meshes = f.meshes[:0]
	f.indirect = f.indirect[:0]
	for _, r := range f.streamedMapRanges {
		r.references--
		r.recycle()
	}
	clear(f.streamedMapRanges)
	f.streamedMapRanges = f.streamedMapRanges[:0]
	f.mapPackBytes, f.mapPackTime, f.effectUploads = 0, 0, 0
	f.instances = f.instances[:0]
	f.clothPositions = f.clothPositions[:0]
	f.skinInstances = f.skinInstances[:0]
	f.skinPalettes = f.skinPalettes[:0]
	clear(f.mapTextures)
	f.mapTextures = f.mapTextures[:0]
	f.meshVertices = f.meshVertices[:0]
	f.meshIndices = f.meshIndices[:0]
	clear(f.streamedTopologies)
	clear(f.colorCopies)
	f.colorCopies = f.colorCopies[:0]
	f.paletteMatrices = f.paletteMatrices[:0]
	f.palettes = f.palettes[:0]
	f.overlays = f.overlays[:0]
	f.depth = 1
	f.background = nil
	f.depthRequested, f.depthReady = false, false
	f.hoverArea = vk.Rect2D{}
	f.temporalInput = nil
	f.sceneScissor = vk.Rect2D{}
	f.SetDistortion(0, 0, 0)
	f.err = nil
}

func (f *Frame) SetDepthClear(depth float32) {
	f.depth = depth
}

// AdmitEffectUpload limits first-use geometry allocations during a bot burst.
// Existing geometry is drawn as usual, and new effects can use streamed vertices.
func (f *Frame) AdmitEffectUpload() bool {
	if f.effectUploads >= 2 {
		return false
	}
	f.effectUploads++
	return true
}

func (f *Frame) SetBackground(color [4]float32) {
	f.background = &color
}

// SetSceneScissor limits geometry draws in framebuffer coordinates.
func (f *Frame) SetSceneScissor(x, y, width, height int32) {
	f.sceneScissor = vk.Rect2D{
		Offset: vk.Offset2D{X: x, Y: y},
		Extent: vk.Extent2D{Width: uint32(width), Height: uint32(height)},
	}
}

// RequestNameDepth copies the scene depth before drawing the labels.
func (f *Frame) RequestNameDepth(width, height int) (reverse, ok bool) {
	if f.target.width != uint32(width) || f.target.height != uint32(height) {
		return false, false
	}
	if f.annotation == nil {
		var err error
		f.annotation, err = newNameDepth(f.target)
		if err != nil {
			f.RecordError(err)
			return false, false
		}
	}
	f.depthRequested = true
	return f.depth == 0, true
}

// RequestHoverDepth includes a small pointer neighborhood in the current GPU submission.
func (f *Frame) RequestHoverDepth(x, y int) {
	w, h := f.Size()
	if !f.depthRequested || x < 0 || y < 0 || x >= w || y >= h {
		return
	}
	const radius = 4
	left, top := max(0, x-radius), max(0, y-radius)
	right, bottom := min(w, x+radius+1), min(h, y+radius+1)
	if err := f.annotation.initHover(); err != nil {
		f.RecordError(err)
		return
	}
	f.hoverArea = vk.Rect2D{Offset: vk.Offset2D{X: int32(left), Y: int32(h - bottom)},
		Extent: vk.Extent2D{Width: uint32(right - left), Height: uint32(bottom - top)}}
}

// HoverDepthAt only reads a sample after its fence has signaled.
func (f *Frame) HoverDepthAt(x, y, width, height int) (float32, bool) {
	w, h := f.Size()
	if width != w || height != h {
		return 0, false
	}
	area := f.hoverArea
	column, row := x-int(area.Offset.X), h-1-y-int(area.Offset.Y)
	if column < 0 || row < 0 || column >= int(area.Extent.Width) || row >= int(area.Extent.Height) {
		return 0, false
	}
	if pending := f.pending; pending != nil {
		if vk.GetFenceStatus(f.device.logical, pending.commands.fence) != nil || pending.wait() != nil {
			return 0, false
		}
	}
	if !f.depthReady {
		return 0, false
	}
	value, err := f.annotation.hostDepth(f.annotation.hover, f.target.depthFormat, (row*int(area.Extent.Width)+column)*4)
	if f.depth == 0 {
		value = 1 - value
	}
	return value, err == nil
}

// SettledHoverDepthAt waits for the frame's submission before reading its
// hover sample. The client only uses it on the frame whose slot it waits for
// next anyway, so the wait moves earlier instead of adding one.
func (f *Frame) SettledHoverDepthAt(x, y, width, height int) (float32, bool) {
	if pending := f.pending; pending != nil && pending.wait() != nil {
		return 0, false
	}
	return f.HoverDepthAt(x, y, width, height)
}

// DepthAt samples the completed frame in top-left window coordinates.
func (f *Frame) DepthAt(x, y, width, height int) (float32, bool) {
	if width != int(f.target.width) || height != int(f.target.height) || x < 0 || y < 0 || x >= width || y >= height {
		return 0, false
	}
	if f.pending != nil && (!f.depthRequested || f.pending.wait() != nil) {
		return 0, false
	}
	if !f.depthReady {
		return 0, false
	}
	value, err := f.annotation.readPoint(f.target, x, y)
	return value, err == nil
}

func (f *Frame) Device() *Device { return f.device }

func (f *Frame) Size() (int, int) { return int(f.target.width), int(f.target.height) }

// SetSceneSize keeps UI at full resolution while rendering the 3D scene
// into a smaller attachment when the Details setting requests it.
func (f *Frame) SetSceneSize(w, h int) error {
	if f.pending != nil {
		if err := f.pending.wait(); err != nil {
			return err
		}
	}
	if width, height := f.Size(); w == width && h == height {
		if f.scaled != nil {
			f.scaled.close()
			f.scaled = nil
		}
		return nil
	}
	if f.scaled != nil && f.scaled.width == uint32(w) && f.scaled.height == uint32(h) {
		return nil
	}
	const blit = vk.FORMAT_FEATURE_BLIT_SRC_BIT | vk.FORMAT_FEATURE_BLIT_DST_BIT
	features := vk.GetPhysicalDeviceFormatProperties(f.device.physical, f.target.depthFormat).OptimalTilingFeatures
	if features&blit != blit {
		return nil
	} // this adapter renders the scene at full resolution
	next, err := f.device.newOffscreenSamples(uint32(w), uint32(h), vk.SAMPLE_COUNT_1_BIT, f.target.depthFormat == vk.FORMAT_X8_D24_UNORM_PACK32)
	if err != nil {
		return err
	}
	if f.scaled != nil {
		f.scaled.close()
	}
	f.scaled = next
	return nil
}

func (f *Frame) sceneTarget() *offscreen {
	if f.scaled != nil {
		return f.scaled
	}
	return f.target
}

func (f *Frame) SceneSize() (int, int) {
	target := f.sceneTarget()
	return int(target.width), int(target.height)
}

func (f *Frame) SupportedMSAASamples() []int {
	counts := f.device.sampleCounts(f.target.depthFormat)
	var supported []int
	for _, samples := range []int{2, 4, 8, 16} {
		if counts&vk.SampleCountFlags(samples) != 0 {
			supported = append(supported, samples)
		}
	}
	return supported
}

func (f *Frame) SetMSAA(samples int) error {
	samples = max(1, samples)
	return f.sceneTarget().setSamples(vk.SampleCountFlagBits(samples))
}

func (f *Frame) SetDistortion(strength, phase float32, seed uint32) {
	f.distortion, f.distortionPhase, f.distortionSeed = strength, phase, seed
}

func (f *Frame) SetFXAA(enabled bool) { f.fxaa = enabled }

// SetEnhance sets the GX sharpening and colour grade levels (0-3, 0 = off)
// applied to the 3D scene before the interface.
func (f *Frame) SetEnhance(sharpen, grade, bloom int) {
	f.sharpen, f.grade, f.bloom = min(max(sharpen, 0), 3), min(max(grade, 0), 3), min(max(bloom, 0), 3)
}

func (f *Frame) enhancing() bool { return f.sharpen > 0 || f.grade > 0 || f.bloom > 0 }

// SetAO enables GX ambient occlusion for this frame's 3D scene; near and far
// are the world camera's depth range (reverse-Z perspective).
func (f *Frame) SetAO(level int, near, far float32) {
	f.aoLevel, f.aoNear, f.aoFar = level, near, far
	if near <= 0 || far <= near {
		f.aoLevel, f.aoNear, f.sunShadow = 0, 0, 0
	}
}

// SetSunShadow enables GX screen-space sun shadows for this frame. scaleX and
// scaleY turn NDC into view-space x/z and y/z; sun is the view-space
// direction towards the sun. It needs the camera range from SetAO.
func (f *Frame) SetSunShadow(level int, scaleX, scaleY float32, sun [3]float32) {
	f.sunShadow = min(max(level, 0), 3)
	f.sunRay = [5]float32{scaleX, scaleY, sun[0], sun[1], sun[2]}
	if scaleX == 0 || scaleY == 0 {
		f.sunShadow = 0
	}
}

// Atmosphere is one frame of the GX atmosphere pass. Vectors are in view
// space; Near and Far are the world camera's reverse-Z depth range.
type Atmosphere struct {
	Fog, Rays, Clouds int // 0-3, 0 = off
	Time              float32
	Near, Far         float32
	NDCToView         [2]float32
	ToSun, Up, AxisX  [3]float32
	CameraY           float32
	FogColor          [3]float32
}

// SetAtmosphere enables the GX atmosphere pass for this frame.
func (f *Frame) SetAtmosphere(a Atmosphere) {
	a.Fog, a.Rays, a.Clouds = min(max(a.Fog, 0), 3), min(max(a.Rays, 0), 3), min(max(a.Clouds, 0), 3)
	f.atmos = a
}

func (f *Frame) atmospheric() bool {
	a := &f.atmos
	return a.Near > 0 && a.Far > a.Near && a.NDCToView[0] != 0 && a.NDCToView[1] != 0 && (a.Fog > 0 || a.Rays > 0 || a.Clouds > 0)
}

func (f *Frame) occluding() bool { return f.aoNear > 0 && (f.aoLevel > 0 || f.sunShadow > 0) }

func (f *Frame) ResetTemporal() {
	if f.temporal != nil {
		f.temporal.valid = false
	}
	f.temporalInput = nil
	f.temporalSequence = 0
}

func (f *Frame) NextTemporalFrame() uint64 {
	index := f.temporalSequence
	f.temporalSequence++
	return index
}

func (f *Frame) TemporalHistory() (view, projection [16]float32, valid bool) {
	if f.temporal == nil || !f.temporal.valid {
		return view, projection, false
	}
	return f.temporal.last.view, f.temporal.last.projection, true
}

func (f *Frame) SetTemporal(view, projection, reprojection [16]float32, jitter [2]float32, infinity float32, valid bool) {
	f.temporalInput = &temporalFrame{
		view: view, projection: projection,
		params: temporalParams{reprojection: reprojection, jitter: jitter, infinity: infinity},
	}
	if valid {
		f.temporalInput.params.historyValid = 1
	}
}

// Resize rebuilds size-dependent attachments and preserves the frame address
// shared by the scene and UI.
func (f *Frame) Resize(width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid Vulkan frame size %dx%d", width, height)
	}
	if w, h := f.Size(); width == w && height == h {
		return nil
	}
	next, err := f.device.NewFrame(uint32(width), uint32(height), f.writeAlpha)
	if err != nil {
		return err
	}
	next.timing, f.timing = f.timing, frameTiming{}
	f.Close()
	*f = *next
	return nil
}

// SetPostProcess configures pre-UI glow and the final native brightness
// curve. A negative brightness copies the frame without the curve.
func (f *Frame) SetPostProcess(glow, brightness int) {
	f.glow, f.brightness = glow, brightness
}

// RecordError retains the first resource or draw error in the frame.
func (f *Frame) RecordError(err error) {
	if f.err == nil {
		f.err = err
	}
}

// AddMesh queues one model draw before the UI pass. The frame retains the
// buffers and texture views until Reset.
func (f *Frame) AddMesh(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster) {
	f.addMesh(mesh, uniforms, material, raster, 0, 0, 0)
}

func (f *Frame) AddMeshRange(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, first, count uint32) {
	f.addMesh(mesh, uniforms, material, raster, 0, first, count)
}

// MeshRange selects indices from a shared mesh.
type MeshRange struct{ First, Count uint32 }

// AddMeshRanges queues ordered draws with identical geometry and state. Its
// return value counts the submissions, including the direct-draw fallback.
func (f *Frame) AddMeshRanges(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, ranges []MeshRange) int {
	if len(ranges) == 0 || f.err != nil {
		return 0
	}
	if f.device.maxIndirect < 2 || len(ranges) == 1 {
		before := len(f.meshes)
		for _, r := range ranges {
			f.AddMeshRange(mesh, uniforms, material, raster, r.First, r.Count)
		}
		return len(f.meshes) - before
	}

	first := ranges[0]
	f.AddMeshRange(mesh, uniforms, material, raster, first.First, first.Count)
	if f.err != nil {
		return 0
	}
	draw := &f.meshes[len(f.meshes)-1]
	draw.indirectFirst, draw.indirectCount = len(f.indirect), len(ranges)
	for _, r := range ranges {
		count := r.Count
		if count == 0 {
			count = mesh.indexCount
		}
		if r.First > mesh.indexCount || count > mesh.indexCount-r.First {
			f.err = fmt.Errorf("draw range %d+%d exceeds the Vulkan index buffer", r.First, count)
			return 0
		}
		f.indirect = append(f.indirect, vk.DrawIndexedIndirectCommand{
			IndexCount: count, InstanceCount: 1, FirstIndex: r.First,
		})
	}
	return 1 + (len(ranges)-1)/int(f.device.maxIndirect)
}

// MeshInstance holds the canonical CPU-computed transforms for one placement.
type MeshInstance struct {
	Model, ModelView, ModelViewProjection [16]float32
	TextureIndex, ClothOffset             uint32
	Color                                 [4]float32
	EffectPose                            [4]float32
}

const MapBatchTextures = 16

type MapBatchTexture struct {
	Image              *SpriteTexture
	Repeat, NearestMip bool
}

type MapBatchDraw struct {
	Range        MapMeshRange
	First, Count int
	Texture      MapBatchTexture
	EffectKeys   bool
	EquipmentCut bool
	MapAlpha     float32
	MapLit       bool
}

// AddMapBatch queues different meshes in the original order with one shared
// pipeline and a texture slot for each draw in the indirect command list.
func (f *Frame) AddMapBatch(geometry *MapGeometry, draws []MapBatchDraw, instances []MeshInstance, uniforms SceneUniforms, raster MeshRaster) {
	f.addMapBatch(geometry, draws, instances, uniforms, raster, false)
}

// AddMapAssetBatch preserves per-command lighting and alpha, and shares
// descriptor slots between commands that sample the same texture.
func (f *Frame) AddMapAssetBatch(geometry *MapGeometry, draws []MapBatchDraw, instances []MeshInstance, uniforms SceneUniforms, raster MeshRaster) {
	f.addMapBatch(geometry, draws, instances, uniforms, raster, true)
}

func (f *Frame) addMapBatch(geometry *MapGeometry, draws []MapBatchDraw, instances []MeshInstance, uniforms SceneUniforms, raster MeshRaster, mapAssets bool) {
	if f.err != nil || len(draws) == 0 {
		return
	}
	limit := f.device.MapBatchLimit()
	if mapAssets {
		limit = f.device.MapAssetBatchLimit()
	}
	if geometry.packed == nil || geometry.packed.skinned || len(draws) > limit || (raster.InstanceColor && !f.device.SupportsEffectBatches()) {
		f.err = fmt.Errorf("invalid Vulkan map batch")
		return
	}
	if raster.EffectPackedKeys && (!raster.InstanceColor || geometry.packed.effectSet == 0) {
		f.err = fmt.Errorf("Vulkan effect batch is missing packed keys")
		return
	}
	f.AddMesh(geometry.packed, uniforms, MeshMaterial{}, raster)
	if f.err != nil {
		return
	}
	draw := &f.meshes[len(f.meshes)-1]
	draw.indirectFirst, draw.indirectCount = len(f.indirect), len(draws)
	draw.mapTextureFirst = len(f.mapTextures)
	mapShader := !raster.ClothInstanced && !raster.InstanceColor && !raster.EquipmentBatch
	for _, entry := range draws {
		r := entry.Range
		if r.indexCount == 0 || r.firstIndex > geometry.packed.indexCount || r.indexCount > geometry.packed.indexCount-r.firstIndex ||
			entry.First < 0 || entry.Count <= 0 || entry.First > len(instances) || entry.Count > len(instances)-entry.First ||
			uint64(len(f.instances))+uint64(entry.Count) > uint64(^uint32(0)) {
			f.err = fmt.Errorf("invalid Vulkan map mesh or placement range")
			return
		}
		if !f.retainStreamedRange(geometry, r) {
			return
		}
		slot := draw.mapTextureCount
		if mapAssets {
			for i, texture := range f.mapTextures[draw.mapTextureFirst:] {
				if texture == entry.Texture {
					slot = i
					break
				}
			}
		}
		if slot == draw.mapTextureCount {
			if slot >= MapBatchTextures {
				f.RecordError(fmt.Errorf("too many Vulkan map textures in one draw"))
				return
			}
			if !f.retainMapTexture(entry.Texture) {
				return
			}
			draw.mapTextureCount++
		}
		start := len(f.instances)
		f.instances = append(f.instances, instances[entry.First:entry.First+entry.Count]...)
		// The sampled image index is dynamically uniform within this subdraw.
		for i := start; i < start+entry.Count; i++ {
			f.instances[i].TextureIndex = uint32(slot)
			if mapShader {
				alpha, lit := uniforms.FogTileAlpha[3], uniforms.MaterialFlags[1] != 0
				if mapAssets {
					alpha, lit = entry.MapAlpha, entry.MapLit
				}
				f.instances[i].EffectPose[0] = alpha
				if lit {
					f.instances[i].TextureIndex |= MapBatchTextures
				}
			}
			if raster.EquipmentBatch && entry.EquipmentCut {
				// Equipment shaders use the bit above the 16 sampler slots
				// for the alpha-test threshold.
				f.instances[i].TextureIndex |= MapBatchTextures
			}
			if raster.ClothInstanced {
				lastOffset := len(f.clothPositions) - r.vertexCount
				if lastOffset < 0 || f.instances[i].ClothOffset > uint32(lastOffset) {
					f.err = fmt.Errorf("Vulkan cloth pose exceeds the position buffer")
					return
				}
				// gl_VertexIndex includes the packed mesh's base vertex.
				f.instances[i].ClothOffset -= uint32(r.baseVertex)
			}
			if raster.EffectPackedKeys && entry.EffectKeys {
				pose := &f.instances[i].EffectPose
				for axis := range 2 {
					if !(pose[axis] >= 0 && pose[axis] <= float32(r.effectKeyCount-r.vertexCount)) {
						f.err = fmt.Errorf("Vulkan effect pose exceeds its key table")
						return
					}
					// The shader adds gl_VertexIndex, including the packed
					// geometry's base vertex, to this signed offset.
					pose[axis] += float32(r.effectKeyBase - int(r.baseVertex))
				}
				pose[3] = 1
			}
		}
		f.indirect = append(f.indirect, vk.DrawIndexedIndirectCommand{
			IndexCount: r.indexCount, InstanceCount: uint32(entry.Count), FirstIndex: r.firstIndex,
			VertexOffset: r.baseVertex, FirstInstance: uint32(start),
		})
	}
}

func (f *Frame) retainStreamedRange(geometry *MapGeometry, at MapMeshRange) bool {
	if r := at.streamed; r != nil {
		if &r.page.geometry != geometry || r.dead {
			f.RecordError(fmt.Errorf("invalid streamed Vulkan mesh range"))
			return false
		}
		r.references++
		f.streamedMapRanges = append(f.streamedMapRanges, r)
	}
	return true
}

func (f *Frame) retainMapTexture(texture MapBatchTexture) bool {
	if image := texture.Image; image != nil {
		if image.closed || image.device != f.device {
			f.RecordError(fmt.Errorf("invalid Vulkan map texture"))
			return false
		}
		image.users++
		f.retained = append(f.retained, image)
	}
	f.mapTextures = append(f.mapTextures, texture)
	return true
}

// AddTerrainOverlays keeps the layer-major draw order of individual splats.
func (f *Frame) AddTerrainOverlays(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, textures []MapBatchTexture, ranges []MeshRange) int {
	if f.err != nil {
		return 0
	}
	if mesh == nil || mesh.skinned || len(textures) < 4 || len(textures)%2 != 0 || len(textures) > 14 || f.device.MapBatchLimit() == 0 {
		f.RecordError(fmt.Errorf("invalid Vulkan terrain overlay"))
		return 0
	}
	if len(ranges) == 0 {
		ranges = []MeshRange{{Count: mesh.indexCount}}
	}
	f.AddMesh(mesh, uniforms, material, raster)
	if f.err != nil {
		return 0
	}
	draw := &f.meshes[len(f.meshes)-1]
	draw.terrainOverlay = true
	draw.mapTextureFirst, draw.mapTextureCount = len(f.mapTextures), len(textures)
	draw.indirectFirst, draw.indirectCount = len(f.indirect), len(ranges)*(len(textures)/2)
	for _, texture := range textures {
		if !f.retainMapTexture(texture) {
			return 0
		}
	}
	for layer := range len(textures) / 2 {
		// FirstInstance selects the texture pair and material parameters for
		// this layer, even when the driver limits the number of commands.
		for _, r := range ranges {
			if r.First > mesh.indexCount || r.Count == 0 || r.Count > mesh.indexCount-r.First {
				f.RecordError(fmt.Errorf("invalid Vulkan terrain overlay range"))
				return 0
			}
			f.indirect = append(f.indirect, vk.DrawIndexedIndirectCommand{
				IndexCount: r.Count, InstanceCount: 1, FirstIndex: r.First, FirstInstance: uint32(layer),
			})
		}
	}
	return 1 + (draw.indirectCount-1)/int(f.device.maxIndirect)
}

// AddMeshInstances snapshots the transforms for an ordered draw of one rigid mesh.
func (f *Frame) AddMeshInstances(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, instances []MeshInstance) {
	if len(instances) == 0 || f.err != nil {
		return
	}
	if (mesh != nil && mesh.skinned) || uint64(len(f.instances))+uint64(len(instances)) > uint64(^uint32(0)) {
		f.err = fmt.Errorf("invalid Vulkan rigid instance draw")
		return
	}
	f.AddMesh(mesh, uniforms, material, raster)
	if f.err != nil {
		return
	}
	f.setMeshInstances(instances)
}

func (f *Frame) setMeshInstances(instances []MeshInstance) {
	draw := &f.meshes[len(f.meshes)-1]
	draw.instanceFirst, draw.instanceCount = len(f.instances), uint32(len(instances))
	f.instances = append(f.instances, instances...)
}

// AddStreamedMeshInstances draws one transient pose with independent transforms and tints.
func (f *Frame) AddStreamedMeshInstances(vertices []byte, indices []uint32, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, instances []MeshInstance) {
	if len(instances) == 0 || f.err != nil {
		return
	}
	if uint64(len(f.instances))+uint64(len(instances)) > uint64(^uint32(0)) {
		f.err = fmt.Errorf("invalid Vulkan streamed instance draw")
		return
	}
	before := len(f.meshes)
	f.AddStreamedMesh(vertices, indices, uniforms, material, raster)
	if len(f.meshes) != before {
		f.setMeshInstances(instances)
	}
}

type streamedTopologyKey struct {
	indices *uint32
	count   int
}
type streamedTopology struct {
	first    uint32
	maxIndex uint32
}

// AddStreamedMesh copies one transient triangle list into the frame's shared buffers.
func (f *Frame) AddStreamedMesh(vertices []byte, indices []uint32, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster) {
	f.addStreamedMesh(vertices, indices, uniforms, material, raster, false)
}

// AddStreamedPose reuses an immutable index slice across transient poses in one frame.
func (f *Frame) AddStreamedPose(vertices []byte, indices []uint32, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster) {
	f.addStreamedMesh(vertices, indices, uniforms, material, raster, true)
}

func (f *Frame) addStreamedMesh(vertices []byte, indices []uint32, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, shared bool) {
	if f.err != nil || len(vertices) == 0 || len(indices) == 0 {
		return
	}
	const maxVertex = 1<<31 - 1
	const maxIndex = 1<<32 - 1
	base, count := len(f.meshVertices)/meshStride, len(vertices)/meshStride
	if verticesInvalid := len(vertices)%meshStride != 0 || uint64(base)+uint64(count) > maxVertex; verticesInvalid {
		f.err = fmt.Errorf("invalid Vulkan streamed vertex count")
		return
	}
	topology := streamedTopology{first: uint32(len(f.meshIndices))}
	key := streamedTopologyKey{&indices[0], len(indices)}
	found := false
	if shared {
		if f.streamedTopologies == nil {
			f.streamedTopologies = make(map[streamedTopologyKey]streamedTopology)
		}
		if cached, ok := f.streamedTopologies[key]; ok {
			topology, found = cached, true
		}
	}
	if !found {
		if uint64(len(f.meshIndices))+uint64(len(indices)) > maxIndex {
			f.err = fmt.Errorf("invalid Vulkan streamed index count")
			return
		}
		for _, index := range indices {
			topology.maxIndex = max(topology.maxIndex, index)
		}
	}
	if uint64(topology.maxIndex) >= uint64(count) {
		f.err = fmt.Errorf("Vulkan streamed mesh index %d is outside its vertex range", topology.maxIndex)
		return
	}
	if !f.retainMeshMaterial(material) {
		return
	}
	f.meshes = append(f.meshes, sceneDraw{
		uniforms: uniforms, material: material, raster: raster,
		first: topology.first, count: uint32(len(indices)), baseVertex: int32(base),
	})
	f.meshVertices = append(f.meshVertices, vertices...)
	if !found {
		f.meshIndices = append(f.meshIndices, indices...)
		if shared {
			f.streamedTopologies[key] = topology
		}
	}
}

type skinPalette struct {
	first, count int
}

// AddSkinPalette snapshots one pose for subsequent parts of the same actor.
// A zero reference selects unskinned vertex positions.
func (f *Frame) AddSkinPalette(matrices [][16]float32) int {
	if len(matrices) == 0 {
		return 0
	}
	count := min(len(matrices), maxSkinBones)
	f.palettes = append(f.palettes, skinPalette{len(f.paletteMatrices), count})
	f.paletteMatrices = append(f.paletteMatrices, matrices[:count]...)
	return len(f.palettes)
}

func (f *Frame) AddSkinned(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, palette int) {
	if palette < 0 || palette > len(f.palettes) {
		f.RecordError(fmt.Errorf("invalid Vulkan skin palette"))
		return
	}
	if palette != 0 {
		uniforms.WaterFlags[3] = int32(f.palettes[palette-1].count)
	}
	f.addMesh(mesh, uniforms, material, raster, palette, 0, 0)
}

func (f *Frame) addMesh(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, palette int, first, count uint32) {
	if f.err != nil {
		return
	}
	if mesh == nil || mesh.closed || mesh.device != f.device {
		f.err = fmt.Errorf("mesh is missing, closed or belongs to another Vulkan device")
		return
	}
	if count == 0 {
		count = mesh.indexCount
	}
	if first > mesh.indexCount || count > mesh.indexCount-first {
		f.err = fmt.Errorf("draw range %d+%d exceeds the Vulkan index buffer", first, count)
		return
	}
	if !f.retainMeshMaterial(material) {
		return
	}
	mesh.references++
	f.meshes = append(f.meshes, sceneDraw{
		mesh: mesh, uniforms: uniforms, material: material, raster: raster,
		palette: palette, first: first, count: count,
	})
}

func (f *Frame) retainMeshMaterial(material MeshMaterial) bool {
	for _, texture := range material.Textures {
		if texture != nil && (texture.closed || texture.device != f.device) {
			f.err = fmt.Errorf("mesh texture is closed or belongs to another Vulkan device")
			return false
		}
	}
	for _, texture := range material.Textures {
		if texture != nil {
			texture.users++
			f.retained = append(f.retained, texture)
		}
	}
	return true
}

// Add preserves the submitted sprite order and reports whether it opened a
// new draw. Compatible unmasked sprites can share up to eight color samplers.
func (f *Frame) Add(vertices []SpriteVertex, texture, mask *SpriteTexture, options SpriteOptions) bool {
	if len(vertices) == 0 || f.err != nil {
		return false
	}
	if texture == nil || (options.MaskMode == 1 && mask == nil) {
		f.err = fmt.Errorf("sprite batch is missing a Vulkan texture")
		return false
	}
	textures := [3]*SpriteTexture{texture, mask, f.fallback}
	var samples [3]vk.DescriptorImageInfo
	for i, sample := range textures {
		if sample == nil {
			sample = f.fallback
		}
		if sample.closed || sample.device != f.device {
			f.err = fmt.Errorf("sprite texture is closed or belongs to another Vulkan device")
			return false
		}
		textures[i] = sample
		samples[i] = vk.DescriptorImageInfo{
			Sampler: f.sampler, ImageView: sample.image.view, ImageLayout: vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
		}
	}
	if options.Repeat {
		samples[0].Sampler = f.repeatSampler
	}
	if options.NameDepth && f.depthRequested {
		samples[2] = f.annotation.descriptor()
	}
	state := spriteState{
		screen: options.Size, scale: options.PixelScale, maskMode: options.MaskMode,
		clip: [4]float32{options.Circle[0], options.Circle[1], options.Circle[2], 0},
	}
	if options.Grayscale {
		state.grayscale = 1
	}
	if options.ReverseDepth {
		state.reverseZ = 1
	}

	if len(f.batches) > f.spriteFence {
		batch := &f.batches[len(f.batches)-1]
		if batch.state == state && batch.blend == options.Blend &&
			batch.samples[spriteColorSlots] == samples[1] && batch.samples[spriteColorSlots+1] == samples[2] {
			for slot, color := range batch.samples[:batch.colors] {
				if color == samples[0] {
					f.appendSpriteVertices(batch, vertices, uint32(slot))
					return false
				}
			}
			if state.maskMode == 0 && batch.colors < spriteColorSlots {
				slot := batch.colors
				batch.colors++
				batch.samples[slot] = samples[0]
				texture.users++
				f.retained = append(f.retained, texture)
				f.appendSpriteVertices(batch, vertices, uint32(slot))
				return false
			}
		}
	}
	for _, sample := range textures {
		sample.users++
		f.retained = append(f.retained, sample)
	}
	batch := spriteBatch{first: uint32(len(f.vertices)), state: state, blend: options.Blend, colors: 1}
	for i := range spriteColorSlots {
		batch.samples[i] = samples[0]
	}
	batch.samples[spriteColorSlots], batch.samples[spriteColorSlots+1] = samples[1], samples[2]
	f.appendSpriteVertices(&batch, vertices, 0)
	f.batches = append(f.batches, batch)
	return true
}

func (f *Frame) appendSpriteVertices(batch *spriteBatch, vertices []SpriteVertex, slot uint32) {
	start := len(f.vertices)
	f.vertices = append(f.vertices, vertices...)
	for i := start; i < len(f.vertices); i++ {
		f.vertices[i].TextureSlot = slot
	}
	batch.vertices = f.vertices[batch.first:]
}

func (f *Frame) Capture(clear [4]float32) (*image.NRGBA, error) {
	if err := f.prepare(); err != nil {
		return nil, err
	}
	result, err := f.target.captureCommands(func(cmd vk.CommandBuffer) vk.Image {
		return f.record(cmd, clear).image
	})
	if err == nil {
		f.finish()
	} else {
		f.depthReady = false
	}
	return result, err
}

// Render submits an offscreen frame while keeping the resulting GPU state.
func (f *Frame) Render(clear [4]float32) error {
	if err := f.prepare(); err != nil {
		return err
	}
	err := f.device.execute(func(cmd vk.CommandBuffer) { f.record(cmd, clear) })
	if err == nil {
		f.finish()
	} else {
		f.depthReady = false
	}
	return err
}

// RenderTexture submits a standalone capture for immediate use or detachment.
func (f *Frame) RenderTexture(clear [4]float32) (*SpriteTexture, error) {
	if f.brightness >= 0 || f.queuedBy != nil {
		return nil, fmt.Errorf("a standalone Vulkan texture requires unconverted color and no parent")
	}
	if err := f.prepare(); err != nil {
		return nil, err
	}
	if err := f.device.execute(func(cmd vk.CommandBuffer) { f.recordTexture(cmd, clear) }); err != nil {
		return nil, err
	}
	f.finish()
	f.textureReady = true
	return f.sampledTarget(), nil
}

type texturePass struct {
	frame *Frame
	clear [4]float32
}

// QueueTexture records a dependency that must finish before the parent samples
// its color. The parent owns submission. The child must remain intact until
// the parent submits or resets.
func (f *Frame) QueueTexture(child *Frame, clear [4]float32) (*SpriteTexture, error) {
	if child == nil || child.device == nil || child.device != f.device || child.queuedBy != nil ||
		child.brightness >= 0 || child.target.color.image == 0 {
		return nil, fmt.Errorf("invalid Vulkan texture dependency")
	}
	for parent := f; parent != nil; parent = parent.queuedBy {
		if parent == child {
			return nil, fmt.Errorf("Vulkan texture dependency cycle")
		}
	}
	child.queuedBy, child.textureReady = f, false
	f.texturePasses = append(f.texturePasses, texturePass{child, clear})
	return child.sampledTarget(), nil
}

// TextureReady reports whether the queued color target has been submitted.
func (f *Frame) TextureReady() bool { return f.textureReady }

func (f *Frame) sampledTarget() *SpriteTexture {
	if f.textureTarget == nil {
		f.textureTarget = &SpriteTexture{device: f.device, image: f.target.color}
	}
	return f.textureTarget
}

func (f *Frame) recordTexture(cmd vk.CommandBuffer, clear [4]float32) {
	output := f.record(cmd, clear)
	transitionColor(cmd, output.image, colorTarget, colorSample)
}

func (f *Frame) markSubmitted(submission *frameSubmission) {
	f.pending = submission
	for _, pass := range f.texturePasses {
		pass.frame.markSubmitted(submission)
		pass.frame.textureReady = true
	}
}

func (f *Frame) finish() {
	f.pending = nil
	f.releaseTexturePasses(true)
	f.depthReady = f.depthRequested
	f.collectTiming()
}

func (f *Frame) releaseTexturePasses(submitted bool) {
	for _, pass := range f.texturePasses {
		if pass.frame.queuedBy != f {
			continue
		}
		pass.frame.queuedBy = nil
		if submitted {
			pass.frame.finish()
			pass.frame.textureReady = true
		} else {
			pass.frame.releaseTexturePasses(false)
		}
	}
	clear(f.texturePasses)
	f.texturePasses = f.texturePasses[:0]
}

// DetachTexture transfers ownership of the last raw capture to the caller.
func (f *Frame) DetachTexture() *SpriteTexture {
	if f.queuedBy != nil || !f.textureReady {
		return nil
	}
	texture := f.textureTarget
	if texture != nil {
		f.textureTarget = nil
		f.textureReady = false
		f.target.color = attachment{}
	}
	return texture
}

func (f *Frame) prepare() error {
	if f.pending != nil {
		if err := f.pending.wait(); err != nil {
			return err
		}
	}
	if f.err != nil {
		return f.err
	}
	for _, pass := range f.texturePasses {
		if err := pass.frame.prepare(); err != nil {
			return err
		}
	}
	if err := f.pass.prepare(f.batches); err != nil {
		return err
	}
	if len(f.meshes) != 0 {
		sceneEnd := f.sceneEnd()
		for i := range f.meshes {
			f.meshes[i].samples = vk.SAMPLE_COUNT_1_BIT
			if i < sceneEnd {
				f.meshes[i].samples = f.sceneTarget().samples
			}
		}
		if f.scene == nil {
			var err error
			f.scene, err = f.device.newScenePass(f.target, f.writeAlpha)
			if err != nil {
				return err
			}
		}
		if err := f.scene.prepare(f); err != nil {
			return err
		}
	}
	if f.temporalInput != nil {
		if f.temporal == nil {
			var err error
			f.temporal, err = newTemporalAA(f.target)
			if err != nil {
				return err
			}
		}
		f.temporal.prepare(f.temporalInput)
	}
	return f.preparePostProcess()
}

func (f *Frame) sceneEnd() int {
	if len(f.overlays) != 0 {
		return f.overlays[0].firstMesh
	}
	return len(f.meshes)
}

func (f *Frame) preparePostProcess() (err error) {
	if f.glow <= 0 && f.brightness < 0 && !f.fxaa && !f.enhancing() && !f.occluding() && !f.atmospheric() && f.distortion == 0 {
		return nil
	}
	if f.post == nil {
		f.post, err = newPostEffects(f.target)
		if err != nil {
			return err
		}
	}
	if f.glow > 0 && f.post.filter == 0 {
		err = f.post.initGlow()
	}
	if err == nil && f.brightness >= 0 && f.post.tone == 0 {
		err = f.post.initTone()
	}
	if err == nil && f.fxaa && f.post.fxaa == 0 {
		err = f.post.initFXAA()
	}
	if err == nil && f.enhancing() && f.post.enhance == 0 {
		err = f.post.initEnhance()
	}
	if err == nil && f.occluding() && f.post.ao == 0 {
		err = f.post.initAO()
	}
	if err == nil && f.atmospheric() && f.post.atmos == 0 {
		err = f.post.initAtmos()
	}
	if err == nil && f.distortion > 0 && f.post.distortionFilter == 0 {
		err = f.post.initDistortion()
	}
	if err != nil {
		f.post.close()
		f.post = nil
	}
	return err
}

func (f *Frame) record(cmd vk.CommandBuffer, clear [4]float32) attachment {
	for _, pass := range f.texturePasses {
		pass.frame.recordTexture(cmd, pass.clear)
	}
	if f.timing.pool != 0 {
		vk.CmdResetQueryPool(cmd, f.timing.pool, 0, 2)
		vk.CmdWriteTimestamp2(cmd, vk.PIPELINE_STAGE_2_TOP_OF_PIPE_BIT, f.timing.pool, 0)
	}
	if f.background != nil {
		clear = *f.background
	}
	sceneTarget := f.sceneTarget()
	sceneTarget.beginWithColor(cmd, clear, f.depth, f.textureTarget != nil)
	viewport(cmd, sceneTarget.width, sceneTarget.height)
	if len(f.meshes) != 0 {
		if f.sceneScissor.Extent.Width != 0 && f.sceneScissor.Extent.Height != 0 {
			vk.CmdSetScissor(cmd, 0, []vk.Rect2D{f.sceneScissor})
		}
	}
	first := 0
	for _, copy := range f.colorCopies {
		if copy.before > first {
			f.scene.draw(cmd, f.meshes[first:copy.before], first)
		}
		copy.record(cmd, sceneTarget)
		first = copy.before
	}
	end := f.sceneEnd()
	if end > first {
		f.scene.draw(cmd, f.meshes[first:end], first)
	}
	if sceneTarget.samples != vk.SAMPLE_COUNT_1_BIT {
		sceneTarget.endMultisample(cmd)
	}
	if sceneTarget != f.target {
		vk.CmdEndRendering(cmd)
		f.target.upscale(cmd, sceneTarget)
	}
	if f.occluding() {
		f.post.occlude(cmd, f.aoLevel, f.aoNear, f.aoFar, f.sunShadow, f.sunRay)
	}
	if f.atmospheric() {
		f.post.atmosphere(cmd, f.atmos)
	}
	if f.fxaa {
		f.post.antialias(cmd)
	}
	if f.temporalInput != nil {
		f.temporal.resolve(cmd, *f.temporalInput)
	}
	if f.enhancing() {
		f.post.enhanceScene(cmd, f.sharpen, f.grade, f.bloom)
	}
	if f.depthRequested {
		f.annotation.capture(cmd, f.target, f.hoverArea)
	}
	if f.glow > 0 {
		f.post.glow(cmd, f.glow)
	}
	if f.distortion > 0 {
		f.post.distort(cmd, f.distortion, f.distortionPhase, f.distortionSeed)
	}
	viewport(cmd, f.target.width, f.target.height)
	f.drawOverlays(cmd)
	vk.CmdEndRendering(cmd)
	if f.timing.pool != 0 {
		vk.CmdWriteTimestamp2(cmd, vk.PIPELINE_STAGE_2_ALL_GRAPHICS_BIT, f.timing.pool, 1)
	}
	if f.brightness >= 0 {
		f.post.brightness(cmd, f.brightness)
	}
	return f.output()
}

func (f *Frame) output() attachment {
	if f.brightness >= 0 {
		return f.post.toned
	}
	return f.target.color
}
