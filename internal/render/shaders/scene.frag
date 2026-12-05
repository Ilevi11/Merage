#version 450 core
#ifdef GX_VULKAN
#include "scene_uniforms.glsl"
#include "relief.glsl"
#define reliefStrength gx.fog.w
#define VARYING(slot) layout(location = slot)
#else
#define VARYING(slot)
#endif
#ifdef SKIN_BOUND
layout(binding=16) uniform sampler2D skinTextures[8];
#endif
#if defined(GX_EFFECT_BATCH) || defined(GX_CLOTH_BATCH) || defined(GX_EQUIPMENT_BATCH)
layout(set=1,binding=0) uniform sampler2D effectTextures[16];
layout(location=8) flat in uint vEffectTexture;
#endif
#ifdef GX_EQUIPMENT_BATCH
layout(location=7) flat in float vEquipmentAlpha;
#endif
#ifdef GX_TERRAIN_OVERLAY
layout(set=1,binding=0) uniform sampler2D overlayTextures[16];
layout(location=7) flat in int vTerrainOverlay;
#endif
#ifdef GX_SKIN_BATCH
layout(set=2,binding=0) uniform sampler2D skinBatchTextures[16];
layout(location=7) flat in int vSkinSlot;
layout(location=8) flat in float vSkinAlphaRef;
#endif
layout(binding=0) uniform sampler2D tex0;
layout(binding=1) uniform sampler2D tex1;
layout(binding=2) uniform sampler2D terrainLight;
layout(binding=3) uniform sampler2D waterReflection;
layout(binding=4) uniform sampler2D waterBackground;
layout(binding=5) uniform sampler2D waterNormalA;
layout(binding=6) uniform sampler2D waterNormalB;
#ifndef GX_VULKAN
uniform int hasTerrainLight;
uniform uint terrainLayerBit;
uniform int mode;
uniform float alphaRef;
uniform float corpseFade; // zero for all ordinary scene draws
uniform vec3 fogColor;
uniform vec2 fogRange; // start, end; end <= start disables
uniform float tileSize; // terrain layer tiling (world units per repeat)
uniform vec4 tint;      // mode 3 colour (sky, clouds)
uniform vec2 uvOffset;
uniform int hasWaterReflection;
uniform vec4 waterViewport;
uniform int hasWaterNormals;
uniform int waterBelow;
uniform float waterTime;
#endif
VARYING(0) in vec2 vUV;
VARYING(1) in vec2 vUV2;
VARYING(2) in float vDiffuse;
VARYING(3) in float vDepth;
VARYING(4) in vec4 vEffectColor;
#ifdef GX_INSTANCE_COLOR
layout(location=7) flat in vec4 vInstanceColor;
#define effectTint vInstanceColor
#else
#define effectTint tint
#endif
#ifdef GX_VULKAN
VARYING(5) in vec4 vProjection;
#endif
#ifdef GX_FRAGMENT_CLIP
VARYING(6) in float vClipDistance;
#endif
#ifdef SKIN_INDIRECT
flat in uvec2 vSkinTexture;
flat in float vSkinAlphaRef;
#endif
VARYING(0) out vec4 frag;
#include "terrain_layer_blocks.glsl"
void main() {
#ifdef GX_FRAGMENT_CLIP
 if (vClipDistance < 0.0) discard;
#endif
#ifdef GX_VULKAN
 if (mode == 13) {
  frag = vEffectColor;
  return;
 }
 if (mode == 11) {
  if (alphaRef >= 0.0 && texture(tex1, vUV).a <= alphaRef) discard;
  vec2 uv = vProjection.xy / vProjection.w * .5 + .5;
  if (any(lessThan(uv,vec2(0))) || any(greaterThan(uv,vec2(1)))) discard;
  float a = texture(tex0, uv).a * tint.a;
  if (fogRange.y > fogRange.x)
   a *= clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x),0,1);
  frag = vec4(0,0,0,a);
  return;
 }
 if (mode == 12) {
  if (any(greaterThan(abs(vUV2-tint.xy),tint.zw)) || vProjection.w <= 0.0) discard;
  vec2 uv = vProjection.xy / vProjection.w * vec2(9.8,-9.8) + .5;
  if (any(lessThan(uv,vec2(0))) || any(greaterThan(uv,vec2(1)))) discard;
  frag = texture(tex0,uv);
  if (fogRange.y > fogRange.x)
   frag.a *= clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x),0,1);
  return;
 }
#endif
 float fade = mode == 10 ? max(corpseFade, vEffectColor.r) : corpseFade;
 if (fade > 0.0) {
  const int bayer[16]=int[16](0,8,2,10,12,4,14,6,3,11,1,9,15,7,13,5);
  ivec2 pixel=ivec2(gl_FragCoord.xy)&3;
  float threshold=(float(bayer[pixel.y*4+pixel.x])+0.5)/16.0;
  if (1.0-fade <= threshold) discard;
 }
	vec4 c;
	if (mode == 7) {
		#ifdef GX_SKIN_BATCH
		float a = vSkinAlphaRef < 0.0 ? 1.0 : texture(skinBatchTextures[vSkinSlot], vUV).a;
		if (a <= vSkinAlphaRef) discard;
		#else
		float a = alphaRef < 0.0 ? 1.0 : texture(tex0, vUV).a;
		if (a <= alphaRef) discard;
		#endif
		frag = vec4(0, 0, 0, a);
		return;
	} else if (mode == 8) {
		c = texture(tex0, vUV) * vEffectColor * effectTint;
	} else if (mode == 6) {
		c = texture(tex0, vUV2 / tileSize) * tint;
		if (hasWaterReflection != 0) {
			vec2 uv = (gl_FragCoord.xy - waterViewport.xy) / waterViewport.zw;
			if (hasWaterNormals != 0) {
				vec2 base = vUV2 * (2000.0 / 4096.0);
				vec2 n = texture(waterNormalA, base*.15 + vec2(0, waterTime*.045)).xy*.65;
				n += texture(waterNormalA, base*.17 + vec2(0, waterTime*.015)).xy*.45;
				n += texture(waterNormalB, base*.50 + vec2(0, waterTime*.090)).xy*.16;
				n += texture(waterNormalB, base*.55 + vec2(0, waterTime*.030)).xy*.14;
				n -= vec2(.7);
				float divisor = max(vDepth, .1);
				vec2 reflectedUV = uv + (n + vec2(0,-.25)) * (-.128 / divisor);
				vec2 refractedUV = uv + n * (.07 / divisor);
				vec3 water;
				if (waterBelow != 0) {
					water = texture(waterReflection, refractedUV).rgb;
				} else {
					vec3 refraction = texture(waterBackground, refractedUV).rgb;
					vec3 reflection = texture(waterReflection, reflectedUV).rgb;
#ifdef GX_VULKAN
					// Keep the reference tint blend's single rounding after subtraction.
					vec3 combined = mix(refraction, reflection, .5);
					water = fma(vec3(.25,.62,.40) - combined, vec3(.05), combined);
#else
					water = mix(mix(refraction, reflection, .5), vec3(.25,.62,.40), .05);
#endif
				}
				c.rgb = mix(c.rgb, water, .5);
#ifdef GX_VULKAN
				if (reliefStrength > 0.0 && waterBelow == 0) {
					vec3 wn = normalize(vec3(n.x, 1.6, n.y));
					float spec = pow(max(dot(wn, normalize(vec3(-.35, 1.0, .55))), 0.0), 90.0);
					c.rgb += vec3(1.0, .93, .78) * spec * .55 * clamp(reliefStrength, 0.0, 1.5);
				}
#endif
			} else {
				c.rgb = mix(c.rgb, texture(waterReflection, uv).rgb, waterBelow != 0 ? .5 : .1);
			}
		}
	} else if (mode == 5) {
		c = tint;
	} else if (mode == 1) {
		#ifdef GX_TERRAIN_OVERLAY
		int layer = vTerrainOverlay;
		float size = gx.projector[layer / 4][layer % 4];
		uint bit = uint(gx.projector[2 + layer / 4][layer % 4]);
		c = vec4(texture(overlayTextures[2 * layer + 1], vUV2 / size).rgb, texture(overlayTextures[2 * layer], vUV).a);
		#else
		uint bit = terrainLayerBit;
		c = vec4(texture(tex1, vUV2 / tileSize).rgb, texture(tex0, vUV).a);
		#endif
		#ifdef GX_VULKAN
		#ifdef GX_TERRAIN_OVERLAY
		c.rgb *= gxRelief(overlayTextures[2 * layer + 1], vUV2 / size, reliefStrength, vDepth);
		#else
		c.rgb *= gxRelief(tex1, vUV2 / tileSize, reliefStrength, vDepth);
		#endif
		#endif
		if (hasTerrainLight != 0) c.rgb *= texture(terrainLight, vUV).rgb;
		if (!terrainLayerEnabled(vUV2, bit)) discard;
	} else if (mode == 4) {
		c = texture(tex0, vUV);
		c.rgb *= texture(tex1, vUV2).rgb;
	} else if (mode == 3) {
		#ifdef GX_EFFECT_BATCH
		frag = texture(effectTextures[vEffectTexture], vUV + uvOffset) * effectTint * vEffectColor;
		#else
		frag = texture(tex0, vUV + uvOffset) * effectTint * vEffectColor;
		#endif
		return;
	} else if (mode == 2) {
		frag = vec4(texture(tex0, vUV).rgb, 1.0);
		return;
	} else {
		#ifdef GX_SKIN_BATCH
		c = texture(skinBatchTextures[vSkinSlot], vUV);
		#elif defined(GX_CLOTH_BATCH) || defined(GX_EQUIPMENT_BATCH)
		c = texture(effectTextures[vEffectTexture], vUV);
		#elif defined(SKIN_INDIRECT)
		#ifdef SKIN_BOUND
		c = texture(skinTextures[vSkinTexture.x], vUV);
		#else
		c = texture(sampler2D(vSkinTexture), vUV);
		#endif
		#else
		c = texture(tex0, vUV);
		#endif
		c.rgb *= vDiffuse;
	}
	#if defined(SKIN_INDIRECT) || defined(GX_SKIN_BATCH)
	if (c.a <= vSkinAlphaRef) discard;
	#elif defined(GX_EQUIPMENT_BATCH)
	if (c.a <= vEquipmentAlpha) discard;
	#else
	if (c.a <= alphaRef) discard;
	#endif
 if (mode == 0) c *= vEffectColor;
 if (mode == 9 || mode == 10) {
  c.a = mode == 9 ? tint.a : vEffectColor.a;
 }
	if (fogRange.y > fogRange.x) {
		float f = clamp((fogRange.y - vDepth) / (fogRange.y - fogRange.x), 0.0, 1.0);
		c.rgb = mix(fogColor, c.rgb, f);
	}
	frag = c;
}
