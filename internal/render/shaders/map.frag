#version 450 core
#include "scene_uniforms.glsl"
#include "relief.glsl"

#ifdef GX_MAP_BATCH
layout(set=1,binding=0) uniform sampler2D mapTextures[16];
layout(location=5) flat in uint vMapTexture;
layout(location=6) flat in float vMapAlpha;
#else
layout(binding=0) uniform sampler2D tex0;
layout(binding=1) uniform sampler2D tex1;
#endif
layout(location=0) in vec2 vUV;
layout(location=1) in vec2 vUV2;
layout(location=2) in float vDepth;
layout(location=3) in float vDiffuse;
#ifdef GX_FRAGMENT_CLIP
layout(location=4) in float vClipDistance;
#endif
layout(location=0) out vec4 frag;

void main() {
#ifdef GX_FRAGMENT_CLIP
    if (vClipDistance < 0.0) discard;
#endif
#ifdef GX_MAP_BATCH
    vec4 c = texture(mapTextures[vMapTexture & 15u], vUV);
    if (c.a <= vMapAlpha) discard;
    if (c.a > 0.95) c.rgb *= gxRelief(mapTextures[vMapTexture & 15u], vUV, gx.fog.w, vDepth);
    if ((vMapTexture & 16u) != 0u) c.rgb *= vDiffuse;
#else
    vec4 c = texture(tex0, vUV);
    if (c.a <= alphaRef) discard;
    if (c.a > 0.95) c.rgb *= gxRelief(tex0, vUV, gx.fog.w, vDepth);
    if (mode == 4) c.rgb *= texture(tex1, vUV2).rgb;
    else if (lit != 0) c.rgb *= vDiffuse;
#endif
    if (fogRange.y > fogRange.x) {
        float f = clamp((fogRange.y - vDepth) / (fogRange.y - fogRange.x), 0.0, 1.0);
        c.rgb = mix(fogColor, c.rgb, f);
    }
    frag = c;
}
