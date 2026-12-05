package shaders

import _ "embed"

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o fullscreen.vert.spv fullscreen.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o glow.frag.spv glow.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o tone.frag.spv tone.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o fxaa.frag.spv fxaa.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o temporal.frag.spv temporal.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o enhance.frag.spv enhance.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o ssao.frag.spv ssao.frag

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -o distortion.frag.spv distortion.frag

//go:embed distortion.frag.spv
var DistortionFragmentSPIRV []byte

//go:embed fullscreen.vert
var FullscreenVertex string

//go:embed glow.frag
var GlowFragment string

//go:embed tone.frag
var ToneFragment string

//go:embed fullscreen.vert.spv
var FullscreenVertexSPIRV []byte

//go:embed glow.frag.spv
var GlowFragmentSPIRV []byte

//go:embed tone.frag.spv
var ToneFragmentSPIRV []byte

//go:embed fxaa.frag
var FXAAFragment string

//go:embed fxaa.frag.spv
var FXAAFragmentSPIRV []byte

//go:embed temporal.frag
var TemporalFragment string

//go:embed temporal.frag.spv
var TemporalFragmentSPIRV []byte

//go:embed enhance.frag.spv
var EnhanceFragmentSPIRV []byte

//go:embed ssao.frag.spv
var SSAOFragmentSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o atmos.frag.spv atmos.frag

//go:embed atmos.frag.spv
var AtmosFragmentSPIRV []byte

func BrightnessExponent(level int) float32 {
	factor := 1 + float32(min(4, max(0, level))-2)*.15
	return 1 / factor
}
