#version 450 core
// GX screen-space ambient occlusion from the reverse-Z scene depth: soft
// contact shading in creases, under trees and where models meet the ground.
// The result is multiplied onto the scene colour (blend: dst * src).
layout(binding=0) uniform sampler2D depthTexture;
layout(push_constant) uniform AOParams {
 int level; float zn; float zf; int sun;
 vec2 ndcToView; vec2 pad;
 vec4 toSun; // view-space direction towards the sun
} params;
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;

const int SAMPLES = 12;
const float GOLDEN = 2.39996323;

float linearDepth(float reversed) {
 float d = 1.0 - reversed; // reverse-Z stores 1 - D3D depth
 return params.zn * params.zf / (params.zf - d * (params.zf - params.zn));
}

// GX screen-space sun shadows: march from the pixel towards the sun through
// the depth buffer; anything on screen in the way (trees, walls, characters,
// grass) shades it. Soft edges come from per-pixel jitter smoothed by TAA.
float sunShadow(ivec2 pixel, ivec2 size, float z) {
 if (params.sun <= 0 || z > 170.0) {
  return 1.0;
 }
 vec3 L = normalize(params.toSun.xyz);
 vec2 ndc = (vec2(pixel) + 0.5) / vec2(size) * 2.0 - 1.0;
 vec3 P = vec3(ndc * params.ndcToView * z, z);
 const int STEPS = 32;
 float maxDist = 10.0 + 6.0 * float(params.sun); // long shadows from trees and walls
 float noise = fract(52.9829189 * fract(dot(vec2(pixel), vec2(0.06711056, 0.00583715)) + 0.37));
 float hit = 0.0;
 for (int i = 0; i < STEPS; i++) {
  float t = (float(i) + noise) / float(STEPS);
  float dist = 0.08 + t * t * maxDist;
  vec3 Q = P + L * dist;
  if (Q.z <= params.zn) {
   break;
  }
  vec2 uv = Q.xy / (Q.z * params.ndcToView) * 0.5 + 0.5;
  if (any(lessThan(uv, vec2(0.0))) || any(greaterThan(uv, vec2(1.0)))) {
   break;
  }
  float sraw = texelFetch(depthTexture, ivec2(uv * vec2(size)), 0).r;
  if (sraw <= 1e-6) {
   continue;
  }
  float sz = linearDepth(sraw);
  float diff = Q.z - sz; // > 0: something on screen is in front of the ray
  float thickness = 0.6 + dist * 0.35;
  if (diff > 0.04 + Q.z * 0.002 && diff < thickness) {
   hit = max(hit, 1.0 - t * 0.6);
  }
 }
 float strength = 0.26 + 0.12 * float(params.sun);
 float s = 1.0 - hit * strength;
 return mix(s, 1.0, smoothstep(100.0, 170.0, z));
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
 if (z > 180.0) {
  return;
 }
 float shadow = sunShadow(pixel, size, z);
 if (params.level <= 0) {
  frag = vec4(vec3(shadow), 1.0);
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
 frag = vec4(vec3(ao * shadow), 1.0);
}
