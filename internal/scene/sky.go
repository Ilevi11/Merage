package scene

import (
	"math"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// SkyVisible checks the portion of the sky ray within the rendered world.
func (w *World) SkyVisible(eye, target render.V3, distance float32) bool {
	ray := target.Sub(eye)
	if length := ray.Len(); length > distance {
		target = eye.Add(ray.Scale(distance / length))
	}
	return w.physics == nil || w.physics.SegmentVisible(mapgeometry.Position(eye), mapgeometry.Position(target))
}

// Sky is the field sky (0x54c8a0 / 0x54c9b0 / 0x54dd00): the data/sky/sky.3do
// dome with the map's gradient texture and two cloud planes.
//
// Clouds: quads of half size 10000 at +1000 and +1100 (0x70baa8..0x70babc),
// UV 0..4 (0x70bac0/0x70bac4), vertex colour 0x50ffffff, scrolling 0.01 and
// 0.005 UV/s (0x70ba98/0x70ba9c). NO VERIFICADO: pass order and states.
type Sky struct {
	Dome     *render.Mesh
	DomeTex  *render.Texture
	Overcast *render.Texture
	Clouds   [2]*render.Texture
	cloudUV  SkyCloudScroll
	quad     *render.Mesh
}

func LoadSky(a *Assets, w *world.WLD) *Sky {
	s := &Sky{}
	if b, err := a.Arc.ReadFile("Sky/sky.3DO"); err == nil {
		if o, err := world.Parse3DO(b); err == nil {
			v := make([]render.Vertex, len(o.Vertices))
			for i, x := range o.Vertices {
				v[i] = render.Vertex{Pos: render.V3(x.Pos), Normal: render.V3(x.Normal), UV: x.UV}
			}
			idx := make([]uint32, 0, len(o.Faces)*3)
			for _, f := range o.Faces {
				idx = append(idx, uint32(f[0]), uint32(f[1]), uint32(f[2]))
			}
			s.Dome = a.newMesh(v, idx)
		}
	}
	tex := func(name string) *render.Texture {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil
		}
		original := "Sky/" + name
		png := strings.TrimSuffix(original, path.Ext(original)) + ".png"
		if _, ok := a.Arc.Lookup(png); ok {
			return a.Texture(png)
		}
		return a.Texture(original)
	}
	s.DomeTex = tex(w.Sky)
	// GX: an equirectangular sky photo replaces the gradient dome and the
	// cloud planes. Sky/gx_<sky>.jpg overrides one map's sky; the shared
	// Sky/gx_panorama.jpg (a Poly Haven "puresky" tonemapped photo) is used
	// only on the blue daytime skies, so dusk, red and dark maps keep theirs.
	if t := panoramaTexture(a, w.Sky); t != nil && s.DomeTex != nil {
		v, idx := panoramaSphere(9000, 64, 32)
		s.Dome, s.DomeTex = a.newMesh(v, idx), t
		s.Overcast = tex("sky_001.bmp")
		vertices, indices := SkyCloudQuad(0)
		s.quad = a.newMesh(vertices[:], indices[:])
		return s
	}
	s.Overcast = tex("sky_001.bmp")
	s.Clouds[0], s.Clouds[1] = tex(w.CloudA), tex(w.CloudB)
	for _, c := range s.Clouds {
		if c != nil {
			c.SetWrap(true)
		}
	}
	vertices, indices := SkyCloudQuad(0)
	s.quad = a.newMesh(vertices[:], indices[:])
	return s
}

// SkyCloudQuad is the shared wrapped cloud plane, with UV scrolling baked
// into the four vertices for renderers without a per-material UV transform.
func SkyCloudQuad(offset float32) ([4]render.Vertex, [6]uint32) {
	const half, uv = 10000, 4
	return [4]render.Vertex{
		{Pos: render.V3{-half, 0, -half}, UV: [2]float32{offset, offset}},
		{Pos: render.V3{half, 0, -half}, UV: [2]float32{uv + offset, offset}},
		{Pos: render.V3{half, 0, half}, UV: [2]float32{uv + offset, uv + offset}},
		{Pos: render.V3{-half, 0, half}, UV: [2]float32{offset, uv + offset}},
	}, [6]uint32{0, 1, 2, 0, 2, 3}
}

// SkyCloudScroll tracks each layer's authored UV phase.
type SkyCloudScroll [2]float32

func (s *SkyCloudScroll) Advance(dt float32) {
	for i, speed := range [2]float32{.01, .005} {
		s[i] += speed * dt
		if s[i] > 4 {
			s[i] -= 4
		}
	}
}

func SkyCloudHeight(layer int) float32 { return 1000 + float32(layer)*100 }

func SkyCloudOpacity(overcast float32) float32 { return 0x50/255.0 + .14*overcast }

func (s *Sky) Update(dt float32) { s.cloudUV.Advance(dt) }

// Draw renders behind everything, centred on the eye, with its own
// (10, 100000) projection like the original sky pass.
func (s *Sky) Draw(r *render.Scene3D, eye render.V3) {
	s.DrawWeather(r, eye, 0)
}

// DrawWeather crossfades the field dome into PS107's storm dome (0x539dd8)
// and keeps the map's scrolling cloud layers visible.
func (s *Sky) DrawWeather(r *render.Scene3D, eye render.V3, overcast float32) {
	if s == nil {
		return
	}
	r.BeginSky()
	dome := render.Identity()
	dome[12], dome[13], dome[14] = eye[0], eye[1], eye[2]
	if s.Dome != nil && s.DomeTex != nil {
		r.DrawUnlit(s.Dome, s.DomeTex, dome, 1, [2]float32{})
	}
	if s.Dome != nil && s.Overcast != nil && overcast > 0 {
		r.DrawUnlit(s.Dome, s.Overcast, dome, overcast, [2]float32{})
	}
	cloudOpacity := SkyCloudOpacity(overcast)
	for i := range s.Clouds {
		if s.Clouds[i] == nil {
			continue
		}
		cloud := dome
		cloud[13] += SkyCloudHeight(i)
		r.DrawUnlit(s.quad, s.Clouds[i], cloud, cloudOpacity, [2]float32{s.cloudUV[i], s.cloudUV[i]})
	}
	r.EndSky()
}

// panoramaSphere is a UV sphere whose texture coordinates are the
// equirectangular projection of each vertex direction: u around the horizon,
// v from the zenith (0) to the nadir (1). The seam column is duplicated so u
// runs 0..1 without wrapping across a face.
func panoramaSphere(radius float32, columns, rows int) ([]render.Vertex, []uint32) {
	v := make([]render.Vertex, 0, (columns+1)*(rows+1))
	for r := 0; r <= rows; r++ {
		lat := math.Pi * float64(r) / float64(rows) // 0 at the zenith
		y, ring := math.Cos(lat), math.Sin(lat)
		for c := 0; c <= columns; c++ {
			lon := 2 * math.Pi * float64(c) / float64(columns)
			x, z := ring*math.Sin(lon), ring*math.Cos(lon)
			dir := render.V3{float32(x), float32(y), float32(z)}
			v = append(v, render.Vertex{Pos: dir.Scale(radius), Normal: dir.Scale(-1),
				UV: [2]float32{float32(c) / float32(columns), float32(r) / float32(rows)}})
		}
	}
	idx := make([]uint32, 0, columns*rows*6)
	for r := 0; r < rows; r++ {
		for c := 0; c < columns; c++ {
			a := uint32(r*(columns+1) + c)
			b := a + uint32(columns+1)
			idx = append(idx, a, b, a+1, a+1, b, b+1)
		}
	}
	return v, idx
}

// daylightSkies are the original blue gradient domes the shared panorama
// stands in for.
var daylightSkies = map[string]bool{"sky": true, "sky_a1": true, "sky_a2": true, "sky_b2": true}

func panoramaTexture(a *Assets, sky string) *render.Texture {
	stem := strings.ToLower(strings.TrimSuffix(path.Base(strings.TrimSpace(sky)), path.Ext(sky)))
	if stem == "" || stem == "." {
		return nil
	}
	files := []string{"Sky/gx_" + stem + ".jpg"}
	if daylightSkies[stem] {
		files = append(files, "Sky/gx_panorama.jpg")
	}
	for _, f := range files {
		if _, ok := a.Arc.Lookup(f); ok {
			if t := a.Texture(f); t != nil {
				return t
			}
		}
	}
	return nil
}
