#version 450 core
// GX screen-space ambient occlusion from the reverse-Z scene depth: soft
// contact shading in creases, under trees and where models meet the ground.
// The result is multiplied onto the scene colour (blend: dst * src).
layout(binding=0) uniform sampler2D depthTexture;
layout(push_constant) uniform AOParams { int level; float zn; float zf; } params;
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;

const int SAMPLES = 12;
const float GOLDEN = 2.39996323;

float linearDepth(float reversed) {
 float d = 1.0 - reversed; // reverse-Z stores 1 - D3D depth
 return params.zn * params.zf / (params.zf - d * (params.zf - params.zn));
}

void main() {
 ivec2 size = textureSize(depthTexture, 0);
 ivec2 pixel = clamp(ivec2(vUV * vec2(size)), ivec2(0), size - 1);
 float raw = texelFetch(depthTexture, pixel, 0).r;
 frag = vec4(1.0);
 if (raw <= 1e-6) {
  return; // sky / cleared
 }
 float z = linearDepth(raw);
 if (z > 160.0) {
  return;
 }
 float level = clamp(float(params.level), 1.0, 3.0);
 float radius = 0.9;                              // world units (~metres)
 float pixels = clamp(radius * 1.2 * float(size.y) / z, 3.0, 96.0);
 // Interleaved gradient noise rotates the spiral per pixel; FXAA/TAA run
 // afterwards and smooth the pattern.
 float noise = fract(52.9829189 * fract(dot(vec2(pixel), vec2(0.06711056, 0.00583715))));
 float angle = noise * 6.2831853;
 float bias = 0.03 + z * 0.004;
 float occlusion = 0.0;
 for (int i = 0; i < SAMPLES; i++) {
  float t = (float(i) + 0.5) / float(SAMPLES);
  float a = angle + float(i) * GOLDEN;
  ivec2 at = clamp(pixel + ivec2(vec2(cos(a), sin(a)) * sqrt(t) * pixels), ivec2(0), size - 1);
  float sraw = texelFetch(depthTexture, at, 0).r;
  if (sraw <= 1e-6) {
   continue;
  }
  float diff = z - linearDepth(sraw); // > 0: the sample is in front (occluder)
  float range = 1.0 - smoothstep(radius, radius * 2.5, diff);
  occlusion += clamp((diff - bias) / radius, 0.0, 1.0) * range;
 }
 occlusion /= float(SAMPLES);
 float strength = 0.45 + 0.25 * level;
 float ao = clamp(1.0 - occlusion * strength, 0.5, 1.0);
 ao = mix(ao, 1.0, smoothstep(90.0, 160.0, z)); // fade out in the distance
 frag = vec4(vec3(ao), 1.0);
}
