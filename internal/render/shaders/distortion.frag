#version 450 core
layout(binding=0) uniform sampler2D sceneTexture;
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;
layout(push_constant) uniform Parameters {
    float strength;
    float phase;
    uint seed;
} p;

// Jump to a vertex's two successive MSVCRT rand() values without storing
// the original 27-by-20 grid. Every vertex shares the same initial seed.
vec2 offsetAt(ivec2 vertex) {
    if (vertex.x == 0 || vertex.x == 26 || vertex.y == 0 || vertex.y == 19)
        return vec2(0);
    uint steps = uint(vertex.y*27+vertex.x)*2u+1u;
    uint seed = p.seed;
    uint mul = 214013u;
    uint add = 2531011u;
    while (steps != 0u) {
        if ((steps & 1u) != 0u)
            seed = seed*mul+add;
        add *= mul+1u;
        mul *= mul;
        steps >>= 1u;
    }
    uint next = seed*214013u+2531011u;
    vec2 phase = vec2((seed>>16u & 32767u)%10000u, (next>>16u & 32767u)%10000u);
    return cos(phase+p.phase)*vec2(.0092592593, .0125);
}

void main() {
    vec2 point = clamp(vUV, 0.0, 1.0)*vec2(26, 19);
    ivec2 i = min(ivec2(point), ivec2(25, 18));
    vec2 f = point-vec2(i);
    // Native index order splits each quad between top-right and bottom-left.
    vec2 b = offsetAt(i+ivec2(1, 0));
    vec2 c = offsetAt(i+ivec2(0, 1));
    vec2 warp;
    if (f.x+f.y <= 1.0)
        warp = offsetAt(i)*(1.0-f.x-f.y)+b*f.x+c*f.y;
    else
        warp = offsetAt(i+ivec2(1, 1))*(f.x+f.y-1.0)+b*(1.0-f.y)+c*(1.0-f.x);
    frag = mix(texture(sceneTexture, vUV), texture(sceneTexture, vUV+warp), p.strength);
}
