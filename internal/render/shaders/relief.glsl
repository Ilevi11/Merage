// GX surface relief: treats a texture's brightness as a height map and
// shades the slopes as if lit from the upper left of the screen, so stones,
// bricks and rocks stand out from flat ground. strength 0 disables it.
float gxLuma(vec3 c) { return dot(c, vec3(0.299, 0.587, 0.114)); }

float gxRelief(sampler2D t, vec2 uv, float strength, float depth) {
	if (strength <= 0.0) return 1.0;
	float fade = 1.0 - smoothstep(45.0, 120.0, depth);
	if (fade <= 0.0) return 1.0;
	vec2 size = vec2(textureSize(t, 0));
	float lod = max(textureQueryLod(t, uv).y, 0.0);
	vec2 e = exp2(lod) / size;
	float hl = gxLuma(textureLod(t, uv - vec2(e.x, 0.0), lod).rgb);
	float hr = gxLuma(textureLod(t, uv + vec2(e.x, 0.0), lod).rgb);
	float hd = gxLuma(textureLod(t, uv - vec2(0.0, e.y), lod).rgb);
	float hu = gxLuma(textureLod(t, uv + vec2(0.0, e.y), lod).rgb);
	vec2 g = vec2(hr - hl, hu - hd) / (2.0 * e);          // height per uv unit
	vec2 dx = dFdx(uv), dy = dFdy(uv);
	vec2 s = vec2(dot(g, dx), dot(g, dy));                 // height per screen pixel
	// light from the upper left (screen y grows downwards)
	float slope = 0.6 * s.x + 0.8 * s.y;
	return clamp(1.0 + strength * fade * slope * 6.0, 0.55, 1.45);
}
