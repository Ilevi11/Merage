#version 450 core
// GX atmosphere, drawn over the opaque 3D scene from its reverse-Z depth:
// height and distance haze lit by the sun, light shafts from the sun through
// gaps in trees and buildings, drifting clouds and a sun halo in the open sky.
// Output is premultiplied: dst = src.rgb + dst * (1 - src.a).
layout(binding=0) uniform sampler2D depthTexture;
layout(push_constant) uniform AtmosParams {
 int fog; int rays; int clouds; float time;
 float zn; float zf; vec2 ndcToView;
 vec4 toSun;   // view-space direction towards the sun; w = camera world height
 vec4 up;      // view-space world up
 vec4 axisX;   // view-space world +X
 vec4 fogColor;// map fog colour; a = 1 under a weather or night tint
} p;
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;

float linearDepth(float reversed) {
 float d = 1.0 - reversed;
 return p.zn * p.zf / (p.zf - d * (p.zf - p.zn));
}

float hash(vec2 q) { return fract(sin(dot(q, vec2(127.1, 311.7))) * 43758.5453); }

float noise(vec2 x) {
 vec2 i = floor(x), f = fract(x);
 f = f * f * (3.0 - 2.0 * f);
 return mix(mix(hash(i), hash(i + vec2(1, 0)), f.x), mix(hash(i + vec2(0, 1)), hash(i + vec2(1, 1)), f.x), f.y);
}

float fbm(vec2 x) {
 float v = 0.0, a = 0.5;
 for (int i = 0; i < 5; i++) {
  v += a * noise(x);
  x = x * 2.03 + vec2(17.0, 9.0);
  a *= 0.5;
 }
 return v;
}

bool skyAt(vec2 uv, ivec2 size) {
 ivec2 at = clamp(ivec2(uv * vec2(size)), ivec2(0), size - 1);
 return texelFetch(depthTexture, at, 0).r <= 1e-6;
}

void main() {
 ivec2 size = textureSize(depthTexture, 0);
 ivec2 pixel = clamp(ivec2(vUV * vec2(size)), ivec2(0), size - 1);
 float raw = texelFetch(depthTexture, pixel, 0).r;
 bool sky = raw <= 1e-6;
 vec2 ndc = (vec2(pixel) + 0.5) / vec2(size) * 2.0 - 1.0;
 vec3 ray = vec3(ndc * p.ndcToView, 1.0);
 vec3 V = normalize(ray);
 vec3 L = normalize(p.toSun.xyz);
 vec3 U = normalize(p.up.xyz);
 vec3 X = normalize(p.axisX.xyz);
 vec3 Z = cross(U, X);
 vec3 sunColor = vec3(1.0, 0.86, 0.62);
 float facing = max(dot(V, L), 0.0);
 // Night, rain and fog tints dim the sun-driven parts.
 float daylight = clamp(dot(p.fogColor.rgb, vec3(0.3, 0.5, 0.2)) * 1.8, 0.25, 1.0);

 vec3 add = vec3(0.0);
 vec4 over = vec4(0.0); // premultiplied layer: haze or clouds

 if (!sky && p.fog > 0) {
  float z = linearDepth(raw);
  vec3 P = ray * z;
  float dist = length(P);
  float worldY = p.toSun.w + dot(P, U);
  float level = float(p.fog);
  float density = 0.0011 + 0.0009 * level;
  float amount = 1.0 - exp(-max(dist - 12.0, 0.0) * density);
  // Valleys and water collect more mist than ridges.
  float low = exp(-max(worldY - (p.toSun.w - 8.0), 0.0) * 0.045);
  amount *= mix(0.6, 1.15, low);
  amount = clamp(amount, 0.0, 0.32 + 0.12 * level);
  vec3 haze = mix(p.fogColor.rgb, sunColor * daylight, pow(facing, 5.0) * 0.55);
  over = vec4(haze * amount, amount);
 }

 if (sky && p.clouds > 0) {
  float level = float(p.clouds);
  float h = dot(V, U);
  if (h > 0.015) {
   float t = 1.0 / h;
   vec2 plane = vec2(dot(V, X), dot(V, Z)) * t;
   vec2 wind = vec2(0.010, 0.004) * p.time;
   float d = fbm(plane * 0.55 + wind);
   d = d * 0.75 + fbm(plane * 1.7 - wind * 1.6) * 0.25;
   float cover = smoothstep(0.62 - 0.06 * level, 0.9, d);
   cover *= smoothstep(0.015, 0.22, h);
   float lit = pow(facing, 3.0);
   vec3 cloud = mix(vec3(0.78, 0.81, 0.86), vec3(1.0, 0.97, 0.92), 0.5 + 0.5 * h) * daylight;
   cloud += sunColor * lit * 0.35 * daylight; // silver lining towards the sun
   float a = cover * (0.38 + 0.14 * level);
   over = vec4(cloud * a, a);
  }
  // Halo around the sun in the open sky.
  add += sunColor * (pow(facing, 60.0) * 0.55 + pow(facing, 7.0) * 0.12) * daylight * (0.5 + 0.25 * level);
 }

 if (p.rays > 0 && L.z > 0.05) {
  vec2 sunUV = (L.xy / L.z) / p.ndcToView * 0.5 + 0.5;
  vec2 aspect = vec2(float(size.x) / float(size.y), 1.0);
  float span = length((sunUV - vUV) * aspect);
  float reach = 1.0 - smoothstep(0.0, 1.25, span);
  if (reach > 0.0) {
   const int STEPS = 28;
   vec2 step = (sunUV - vUV) / float(STEPS);
   float jitter = fract(52.9829189 * fract(dot(vec2(pixel), vec2(0.06711056, 0.00583715))));
   vec2 uv = vUV + step * jitter;
   float lightSum = 0.0, weight = 1.0, total = 0.0;
   for (int i = 0; i < STEPS; i++) {
    uv += step;
    if (any(lessThan(uv, vec2(0.0))) || any(greaterThan(uv, vec2(1.0)))) {
     break;
    }
    lightSum += (skyAt(uv, size) ? 1.0 : 0.0) * weight;
    total += weight;
    weight *= 0.965;
   }
   float shafts = total > 0.0 ? lightSum / total : 0.0;
   float k = (0.10 + 0.07 * float(p.rays)) * reach * reach * daylight;
   if (sky) {
    k *= 0.45;
   }
   add += sunColor * shafts * k;
  }
 }

 frag = vec4(over.rgb + add, over.a);
}
