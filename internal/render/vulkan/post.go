package vulkan

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

type colorAccess struct {
	layout vk.ImageLayout
	stage  vk.PipelineStageFlags2
	access vk.AccessFlags2
}

var (
	colorUndefined = colorAccess{layout: vk.IMAGE_LAYOUT_UNDEFINED}
	colorTarget    = colorAccess{vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL, vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT,
		vk.ACCESS_2_COLOR_ATTACHMENT_READ_BIT | vk.ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT}
	colorSample  = colorAccess{vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL, vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT, vk.ACCESS_2_SHADER_SAMPLED_READ_BIT}
	colorCopySrc = colorAccess{vk.IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_READ_BIT}
	colorCopyDst = colorAccess{vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_WRITE_BIT}
	colorBlitSrc = colorAccess{vk.IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL, vk.PIPELINE_STAGE_2_BLIT_BIT, vk.ACCESS_2_TRANSFER_READ_BIT}
	colorBlitDst = colorAccess{vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, vk.PIPELINE_STAGE_2_BLIT_BIT, vk.ACCESS_2_TRANSFER_WRITE_BIT}
)

func transitionColor(cmd vk.CommandBuffer, image vk.Image, from, to colorAccess) {
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: []vk.ImageMemoryBarrier2{{
		SrcStageMask: from.stage, SrcAccessMask: from.access,
		DstStageMask: to.stage, DstAccessMask: to.access, OldLayout: from.layout, NewLayout: to.layout,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Image: image, SubresourceRange: subresources(vk.IMAGE_ASPECT_COLOR_BIT),
	}}})
}

type screenPass struct {
	device    *Device
	layout    vk.PipelineLayout
	setLayout vk.DescriptorSetLayout
	pool      vk.DescriptorPool
	sampler   vk.Sampler
}

func (d *Device) newScreenPass(inputs uint32) (*screenPass, error) {
	p := &screenPass{device: d}
	const kind = vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER
	var err error
	p.setLayout, err = vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{
		PBindings: []vk.DescriptorSetLayoutBinding{{
			DescriptorType: kind, DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT,
		}},
	}, nil)
	if err == nil {
		p.layout, err = vk.CreatePipelineLayout(d.logical, &vk.PipelineLayoutCreateInfo{
			PSetLayouts: []vk.DescriptorSetLayout{p.setLayout}, PPushConstantRanges: []vk.PushConstantRange{{
				StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT, Size: 128, // Vulkan's guaranteed minimum
			}},
		}, nil)
	}
	if err == nil {
		p.pool, err = vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
			Flags:   vk.DESCRIPTOR_POOL_CREATE_FREE_DESCRIPTOR_SET_BIT,
			MaxSets: inputs, PPoolSizes: []vk.DescriptorPoolSize{{Typ: kind, DescriptorCount: inputs}},
		}, nil)
	}
	if err == nil {
		p.sampler, err = vk.CreateSampler(d.logical, &vk.SamplerCreateInfo{
			MagFilter: vk.FILTER_LINEAR, MinFilter: vk.FILTER_LINEAR,
			AddressModeU: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeV: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeW: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		}, nil)
	}
	if err != nil {
		p.close()
		return nil, fmt.Errorf("create Vulkan fullscreen resources: %w", err)
	}
	return p, nil
}

func (p *screenPass) close() {
	d := p.device.logical
	if p.pool != 0 {
		vk.DestroyDescriptorPool(d, p.pool, nil)
	}
	if p.sampler != 0 {
		vk.DestroySampler(d, p.sampler, nil)
	}
	if p.layout != 0 {
		vk.DestroyPipelineLayout(d, p.layout, nil)
	}
	if p.setLayout != 0 {
		vk.DestroyDescriptorSetLayout(d, p.setLayout, nil)
	}
}

func (p *screenPass) pipeline(fragment []byte, color, depth vk.Format, composite bool) (vk.Pipeline, error) {
	blend := vk.PipelineColorBlendAttachmentState{
		ColorWriteMask: vk.COLOR_COMPONENT_R_BIT | vk.COLOR_COMPONENT_G_BIT | vk.COLOR_COMPONENT_B_BIT | vk.COLOR_COMPONENT_A_BIT,
	}
	if composite {
		blend.ColorWriteMask &^= vk.COLOR_COMPONENT_A_BIT
		blend.BlendEnable = true
		blend.SrcColorBlendFactor, blend.DstColorBlendFactor = vk.BLEND_FACTOR_SRC_COLOR, vk.BLEND_FACTOR_ONE
	}
	return p.device.newGraphicsPipeline(graphicsPipeline{
		vertex: shaders.FullscreenVertexSPIRV, fragment: fragment,
		assembly: vk.PipelineInputAssemblyStateCreateInfo{Topology: vk.PRIMITIVE_TOPOLOGY_TRIANGLE_LIST},
		raster:   vk.PipelineRasterizationStateCreateInfo{LineWidth: 1},
		blend:    []vk.PipelineColorBlendAttachmentState{blend}, colorFormats: []vk.Format{color}, depthFormat: depth,
		samples: vk.SAMPLE_COUNT_1_BIT, layout: p.layout,
	})
}

func (p *screenPass) newInput(view vk.ImageView) (vk.DescriptorSet, error) {
	sets, err := vk.AllocateDescriptorSets(p.device.logical, &vk.DescriptorSetAllocateInfo{
		DescriptorPool: p.pool, PSetLayouts: []vk.DescriptorSetLayout{p.setLayout},
	})
	if err != nil {
		return 0, fmt.Errorf("allocate Vulkan fullscreen descriptor: %w", err)
	}
	p.updateInput(sets[0], view)
	return sets[0], nil
}

func (p *screenPass) updateInput(set vk.DescriptorSet, view vk.ImageView) {
	vk.UpdateDescriptorSets(p.device.logical, []vk.WriteDescriptorSet{{
		DstSet: set, DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
		PImageInfo: []vk.DescriptorImageInfo{{
			Sampler: p.sampler, ImageView: view, ImageLayout: vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
		}},
	}}, nil)
}

func (p *screenPass) draw(cmd vk.CommandBuffer, pipeline vk.Pipeline, input vk.DescriptorSet, width, height uint32, args [3]uint32) {
	p.drawWords(cmd, pipeline, input, width, height, args[:])
}

// drawWords pushes up to 12 32-bit words (the 48-byte push constant range).
func (p *screenPass) drawWords(cmd vk.CommandBuffer, pipeline vk.Pipeline, input vk.DescriptorSet, width, height uint32, args []uint32) {
	viewport(cmd, width, height)
	vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, pipeline)
	vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.layout, 0, []vk.DescriptorSet{input}, nil)
	data := make([]byte, 4*len(args))
	for i, value := range args {
		binary.NativeEndian.PutUint32(data[i*4:], value)
	}
	vk.CmdPushConstants(cmd, p.layout, vk.SHADER_STAGE_FRAGMENT_BIT, 0, data)
	vk.CmdDraw(cmd, 3, 1, 0, 0)
}

type postEffects struct {
	atmos                              vk.Pipeline
	atmosInput                         vk.DescriptorSet
	ao                                 vk.Pipeline
	aoInput                            vk.DescriptorSet
	enhColor                           attachment
	enhance                            vk.Pipeline
	enhInput                           vk.DescriptorSet
	aaColor                            attachment
	distortionColor                    attachment
	distortionFilter                   vk.Pipeline
	distortionInput                    vk.DescriptorSet
	fxaa                               vk.Pipeline
	fxaaInput                          vk.DescriptorSet
	target                             *offscreen
	screen                             *screenPass
	downsample, filtered, toned        attachment
	filter, blend, tone                vk.Pipeline
	filterInput, blendInput, toneInput vk.DescriptorSet
}

func newPostEffects(target *offscreen) (*postEffects, error) {
	screen, err := target.device.newScreenPass(10)
	if err != nil {
		return nil, err
	}
	return &postEffects{target: target, screen: screen}, nil
}

func (p *postEffects) initFXAA() (err error) {
	t := p.target
	p.aaColor, err = t.device.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		p.fxaa, err = p.screen.pipeline(shaders.FXAAFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	if err == nil {
		p.fxaaInput, err = p.screen.newInput(t.color.view)
	}
	return err
}

func (p *postEffects) initEnhance() (err error) {
	t := p.target
	p.enhColor, err = t.device.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		p.enhance, err = p.screen.pipeline(shaders.EnhanceFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	if err == nil {
		p.enhInput, err = p.screen.newInput(t.color.view)
	}
	return err
}

func (p *postEffects) initDistortion() (err error) {
	t := p.target
	p.distortionColor, err = t.device.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		p.distortionFilter, err = p.screen.pipeline(shaders.DistortionFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	if err == nil {
		p.distortionInput, err = p.screen.newInput(t.color.view)
	}
	return err
}

// enhanceScene sharpens and grades the 3D scene in place, before the
// interface is drawn (same round trip as FXAA).
func (p *postEffects) enhanceScene(cmd vk.CommandBuffer, sharpen, grade, bloom int) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionColor(cmd, p.enhColor.image, colorUndefined, colorTarget)
	beginColor(cmd, p.enhColor.view, t.width, t.height)
	p.screen.draw(cmd, p.enhance, p.enhInput, t.width, t.height, [3]uint32{uint32(sharpen), uint32(grade), uint32(bloom)})
	vk.CmdEndRendering(cmd)
	copyPostColor(cmd, t, p.enhColor)
	t.resume(cmd)
}

var depthSample = colorAccess{vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL, vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT,
	vk.ACCESS_2_SHADER_SAMPLED_READ_BIT}

// initAO builds the GX ambient-occlusion pass: it samples the resolved scene
// depth and multiplies its shading onto the scene colour.
func (p *postEffects) initAO() (err error) {
	p.ao, err = p.screen.device.newGraphicsPipeline(graphicsPipeline{
		vertex: shaders.FullscreenVertexSPIRV, fragment: shaders.SSAOFragmentSPIRV,
		assembly: vk.PipelineInputAssemblyStateCreateInfo{Topology: vk.PRIMITIVE_TOPOLOGY_TRIANGLE_LIST},
		raster:   vk.PipelineRasterizationStateCreateInfo{LineWidth: 1},
		blend: []vk.PipelineColorBlendAttachmentState{{
			BlendEnable:         true,
			SrcColorBlendFactor: vk.BLEND_FACTOR_ZERO, DstColorBlendFactor: vk.BLEND_FACTOR_SRC_COLOR,
			ColorWriteMask: vk.COLOR_COMPONENT_R_BIT | vk.COLOR_COMPONENT_G_BIT | vk.COLOR_COMPONENT_B_BIT,
		}},
		colorFormats: []vk.Format{colorFormat}, depthFormat: vk.FORMAT_UNDEFINED,
		samples: vk.SAMPLE_COUNT_1_BIT, layout: p.screen.layout,
	})
	if err == nil {
		p.aoInput, err = p.screen.newInput(p.target.depth.view)
	}
	return err
}

// occlude darkens creases and contact points of the opaque scene. The depth
// attachment is sampled outside rendering and returned to its attachment
// layout before the scene pass resumes.
func (p *postEffects) occlude(cmd vk.CommandBuffer, level int, near, far float32, sun int, ray [5]float32) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionDepth(cmd, t.depth.image, depthTarget, depthSample)
	transitionColor(cmd, t.color.image, colorTarget, colorTarget)
	vk.CmdBeginRendering(cmd, &vk.RenderingInfo{
		RenderArea: vk.Rect2D{Extent: vk.Extent2D{Width: t.width, Height: t.height}}, LayerCount: 1,
		PColorAttachments: []vk.RenderingAttachmentInfo{{
			ImageView: t.color.view, ImageLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL,
			LoadOp: vk.ATTACHMENT_LOAD_OP_LOAD, StoreOp: vk.ATTACHMENT_STORE_OP_STORE,
		}},
	})
	f := math.Float32bits
	p.screen.drawWords(cmd, p.ao, p.aoInput, t.width, t.height, []uint32{
		uint32(level), f(near), f(far), uint32(sun),
		f(ray[0]), f(ray[1]), 0, 0,
		f(ray[2]), f(ray[3]), f(ray[4]), 0})
	vk.CmdEndRendering(cmd)
	transitionDepth(cmd, t.depth.image, depthSample, depthTarget)
	t.resume(cmd)
}

// initAtmos builds the GX atmosphere pass: haze, sun shafts and clouds from
// the scene depth, composited with premultiplied alpha.
func (p *postEffects) initAtmos() (err error) {
	p.atmos, err = p.screen.device.newGraphicsPipeline(graphicsPipeline{
		vertex: shaders.FullscreenVertexSPIRV, fragment: shaders.AtmosFragmentSPIRV,
		assembly: vk.PipelineInputAssemblyStateCreateInfo{Topology: vk.PRIMITIVE_TOPOLOGY_TRIANGLE_LIST},
		raster:   vk.PipelineRasterizationStateCreateInfo{LineWidth: 1},
		blend: []vk.PipelineColorBlendAttachmentState{{
			BlendEnable:         true,
			SrcColorBlendFactor: vk.BLEND_FACTOR_ONE, DstColorBlendFactor: vk.BLEND_FACTOR_ONE_MINUS_SRC_ALPHA,
			ColorWriteMask: vk.COLOR_COMPONENT_R_BIT | vk.COLOR_COMPONENT_G_BIT | vk.COLOR_COMPONENT_B_BIT,
		}},
		colorFormats: []vk.Format{colorFormat}, depthFormat: vk.FORMAT_UNDEFINED,
		samples: vk.SAMPLE_COUNT_1_BIT, layout: p.screen.layout,
	})
	if err == nil {
		p.atmosInput, err = p.screen.newInput(p.target.depth.view)
	}
	return err
}

// atmosphere draws the GX haze, sun shafts and clouds over the scene colour.
func (p *postEffects) atmosphere(cmd vk.CommandBuffer, a Atmosphere) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionDepth(cmd, t.depth.image, depthTarget, depthSample)
	transitionColor(cmd, t.color.image, colorTarget, colorTarget)
	vk.CmdBeginRendering(cmd, &vk.RenderingInfo{
		RenderArea: vk.Rect2D{Extent: vk.Extent2D{Width: t.width, Height: t.height}}, LayerCount: 1,
		PColorAttachments: []vk.RenderingAttachmentInfo{{
			ImageView: t.color.view, ImageLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL,
			LoadOp: vk.ATTACHMENT_LOAD_OP_LOAD, StoreOp: vk.ATTACHMENT_STORE_OP_STORE,
		}},
	})
	f := math.Float32bits
	p.screen.drawWords(cmd, p.atmos, p.atmosInput, t.width, t.height, []uint32{
		uint32(a.Fog), uint32(a.Rays), uint32(a.Clouds), f(a.Time),
		f(a.Near), f(a.Far), f(a.NDCToView[0]), f(a.NDCToView[1]),
		f(a.ToSun[0]), f(a.ToSun[1]), f(a.ToSun[2]), f(a.CameraY),
		f(a.Up[0]), f(a.Up[1]), f(a.Up[2]), 0,
		f(a.AxisX[0]), f(a.AxisX[1]), f(a.AxisX[2]), 0,
		f(a.FogColor[0]), f(a.FogColor[1]), f(a.FogColor[2]), 0})
	vk.CmdEndRendering(cmd)
	transitionDepth(cmd, t.depth.image, depthSample, depthTarget)
	t.resume(cmd)
}

func (p *postEffects) distort(cmd vk.CommandBuffer, strength, phase float32, seed uint32) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionColor(cmd, p.distortionColor.image, colorUndefined, colorTarget)
	beginColor(cmd, p.distortionColor.view, t.width, t.height)
	p.screen.draw(cmd, p.distortionFilter, p.distortionInput, t.width, t.height,
		[3]uint32{math.Float32bits(strength), math.Float32bits(phase), seed})
	vk.CmdEndRendering(cmd)
	copyPostColor(cmd, t, p.distortionColor)
	t.resume(cmd)
}

func (p *postEffects) initGlow() (err error) {
	d, t := p.target.device, p.target
	half := vk.Extent3D{Width: max(1, t.width/2), Height: max(1, t.height/2), Depth: 1}
	p.downsample, err = d.newAttachment(half, colorFormat,
		vk.IMAGE_USAGE_TRANSFER_DST_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		p.filtered, err = d.newAttachment(half, colorFormat,
			vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	}
	if err == nil {
		p.filter, err = p.screen.pipeline(shaders.GlowFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	if err == nil {
		p.blend, err = p.screen.pipeline(shaders.GlowFragmentSPIRV, colorFormat, t.depthFormat, true)
	}
	if err == nil {
		p.filterInput, err = p.screen.newInput(p.downsample.view)
	}
	if err == nil {
		p.blendInput, err = p.screen.newInput(p.filtered.view)
	}
	return err
}

func (p *postEffects) initTone() (err error) {
	t := p.target
	p.toned, err = t.device.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		p.tone, err = p.screen.pipeline(shaders.ToneFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	if err == nil {
		p.toneInput, err = p.screen.newInput(t.color.view)
	}
	return err
}

func (p *postEffects) close() {
	d := p.target.device
	for _, pipeline := range []vk.Pipeline{p.filter, p.blend, p.tone, p.fxaa, p.enhance, p.ao, p.atmos, p.distortionFilter} {
		if pipeline != 0 {
			vk.DestroyPipeline(d.logical, pipeline, nil)
		}
	}
	p.screen.close()
	p.enhColor.close(d)
	p.aaColor.close(d)
	p.distortionColor.close(d)
	p.toned.close(d)
	p.filtered.close(d)
	p.downsample.close(d)
}

func (p *postEffects) antialias(cmd vk.CommandBuffer) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionColor(cmd, p.aaColor.image, colorUndefined, colorTarget)
	beginColor(cmd, p.aaColor.view, t.width, t.height)
	p.screen.draw(cmd, p.fxaa, p.fxaaInput, t.width, t.height, [3]uint32{})
	vk.CmdEndRendering(cmd)
	copyPostColor(cmd, t, p.aaColor)
	t.resume(cmd)
}

func copyPostColor(cmd vk.CommandBuffer, t *offscreen, source attachment) {
	transitionColor(cmd, source.image, colorTarget, colorCopySrc)
	transitionColor(cmd, t.color.image, colorSample, colorCopyDst)
	layers := vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_COLOR_BIT, LayerCount: 1}
	vk.CmdCopyImage(cmd, source.image, colorCopySrc.layout, t.color.image, colorCopyDst.layout, []vk.ImageCopy{{
		SrcSubresource: layers, DstSubresource: layers,
		Extent: vk.Extent3D{Width: t.width, Height: t.height, Depth: 1},
	}})
	transitionColor(cmd, t.color.image, colorCopyDst, colorTarget)
}

func beginColor(cmd vk.CommandBuffer, target vk.ImageView, w, h uint32) {
	vk.CmdBeginRendering(cmd, &vk.RenderingInfo{
		RenderArea: vk.Rect2D{Extent: vk.Extent2D{Width: w, Height: h}}, LayerCount: 1,
		PColorAttachments: []vk.RenderingAttachmentInfo{{
			ImageView: target, ImageLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL,
			LoadOp: vk.ATTACHMENT_LOAD_OP_DONT_CARE, StoreOp: vk.ATTACHMENT_STORE_OP_STORE,
		}},
	})
}

// glow replaces the active scene rendering with a LOAD pass after the filter.
// This keeps the original depth buffer available to the remaining UI draws.
func (p *postEffects) glow(cmd vk.CommandBuffer, level int) {
	t := p.target
	w, h := max(1, t.width/2), max(1, t.height/2)
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorBlitSrc)
	transitionColor(cmd, p.downsample.image, colorUndefined, colorBlitDst)
	layers := vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_COLOR_BIT, LayerCount: 1}
	vk.CmdBlitImage(cmd, t.color.image, colorBlitSrc.layout, p.downsample.image, colorBlitDst.layout, []vk.ImageBlit{{
		SrcSubresource: layers, SrcOffsets: [2]vk.Offset3D{{}, {X: int32(t.width), Y: int32(t.height), Z: 1}},
		DstSubresource: layers, DstOffsets: [2]vk.Offset3D{{}, {X: int32(w), Y: int32(h), Z: 1}},
	}}, vk.FILTER_LINEAR)
	transitionColor(cmd, p.downsample.image, colorBlitDst, colorSample)
	transitionColor(cmd, p.filtered.image, colorUndefined, colorTarget)
	beginColor(cmd, p.filtered.view, w, h)
	p.screen.draw(cmd, p.filter, p.filterInput, w, h, [3]uint32{0, uint32(level), 0})
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, p.filtered.image, colorTarget, colorSample)
	transitionColor(cmd, t.color.image, colorBlitSrc, colorTarget)
	t.resume(cmd)
	p.screen.draw(cmd, p.blend, p.blendInput, t.width, t.height, [3]uint32{1, uint32(level), 0})
}

func (p *postEffects) brightness(cmd vk.CommandBuffer, level int) {
	t := p.target
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionColor(cmd, p.toned.image, colorUndefined, colorTarget)
	beginColor(cmd, p.toned.view, t.width, t.height)
	p.screen.draw(cmd, p.tone, p.toneInput, t.width, t.height, [3]uint32{math.Float32bits(shaders.BrightnessExponent(level)), 0, 0})
	vk.CmdEndRendering(cmd)
}
