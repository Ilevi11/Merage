#version 450 core
// GX scene enhancement, applied to the 3D scene before the interface:
// contrast-adaptive sharpening and a filmic colour grade.
layout(binding=0) uniform sampler2D sceneTexture;
layout(push_constant) uniform EnhanceParams { int sharpen; int grade; int bloom; } params;
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;

vec3 filmic(vec3 x){ // ACES fitted curve (Narkowicz)
 const float a=2.51, b=0.03, c=2.43, d=0.59, e=0.14;
 return clamp((x*(a*x+b))/(x*(c*x+d)+e), 0.0, 1.0);
}

void main(){
 vec3 c = texture(sceneTexture, vUV).rgb;
 if (params.sharpen > 0) {
  // AMD CAS-style: sharpen more where local contrast is low, never ring edges.
  vec2 px = 1.0 / vec2(textureSize(sceneTexture, 0));
  vec3 n = texture(sceneTexture, vUV + vec2(0.0, -px.y)).rgb;
  vec3 s = texture(sceneTexture, vUV + vec2(0.0,  px.y)).rgb;
  vec3 e = texture(sceneTexture, vUV + vec2( px.x, 0.0)).rgb;
  vec3 w = texture(sceneTexture, vUV + vec2(-px.x, 0.0)).rgb;
  vec3 mn = min(c, min(min(n, s), min(e, w)));
  vec3 mx = max(c, max(max(n, s), max(e, w)));
  vec3 amp = sqrt(clamp(min(mn, 2.0 - mx) / max(mx, vec3(1e-4)), 0.0, 1.0));
  float peak = mix(-0.08, -0.2, clamp(float(params.sharpen) / 3.0, 0.0, 1.0));
  vec3 wgt = amp * peak;
  c = clamp((c + (n + s + e + w) * wgt) / (1.0 + 4.0 * wgt), 0.0, 1.0);
 }
 if (params.bloom > 0) {
  // Soft bloom: a wide golden-spiral gather of the bright parts of the scene.
  vec2 px = 1.0 / vec2(textureSize(sceneTexture, 0));
  float radius = 34.0 * (0.6 + 0.25 * float(params.bloom));
  vec3 acc = vec3(0.0); float wsum = 0.0;
  for (int i = 0; i < 24; i++) {
   float t = (float(i) + 0.5) / 24.0;
   float r = sqrt(t) * radius;
   float a = float(i) * 2.39996;
   vec3 s = texture(sceneTexture, vUV + vec2(cos(a), sin(a)) * r * px).rgb;
   float l = dot(s, vec3(0.2126, 0.7152, 0.0722));
   float w = 1.0 - t * 0.6;
   acc += s * smoothstep(0.5, 0.9, l) * w;
   wsum += w;
  }
  vec3 glow = acc / wsum;
  float k = 0.25 + 0.22 * float(params.bloom);
  c = 1.0 - (1.0 - c) * (1.0 - glow * k);   // screen blend: never clips
  // gentle vignette draws the eye to the middle
  vec2 d = vUV - 0.5;
  c *= 1.0 - 0.28 * float(params.bloom) / 3.0 * smoothstep(0.25, 0.8, dot(d, d) * 2.0);
 }
 if (params.grade > 0) {
  float k = clamp(float(params.grade) / 3.0, 0.0, 1.0);
  vec3 lin = pow(c, vec3(2.2));
  vec3 g = pow(filmic(lin * 1.35), vec3(1.0 / 2.2));
  float l = dot(g, vec3(0.2126, 0.7152, 0.0722));
  g = mix(vec3(l), g, 1.18);              // richer colour
  g = (g - 0.5) * 1.06 + 0.5;            // gentle contrast
  g *= vec3(1.025, 1.0, 0.965);          // warm sunlight
  c = mix(c, clamp(g, 0.0, 1.0), k);
 }
 frag = vec4(c, 1.0);
}
