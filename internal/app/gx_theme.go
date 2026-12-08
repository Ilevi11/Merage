package app

import (
	"math"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/image"
)

// GX interface theme: the original window art is warm brown and gold. When
// the theme is on (the default; Settings > Interface), the warm tones of
// every window, button and frame are moved to the night blue and silver of
// the GX menu as the artwork loads. Text, layout and hit areas stay the same;
// reds, greens and blues (health, mana, states) are left alone, and pictures
// that are not window chrome (icons, maps, portraits, logos, loading art,
// bars) are never touched.

var gxThemeSkip = []string{
	"icon/", "login", "logo", "loading", "loadbar", "select_country", "class_", "ch_face",
	"emblem", "main_map", "map_", "radar_", "gx/", "mall", "item", "minimap", "face",
	"bar", "graph", "random_", "portrait", "char_", "create_race", "create_sex", "create_job",
}

func gxThemed(name string) bool {
	n := strings.ToLower(strings.ReplaceAll(name, "\\", "/"))
	for _, s := range gxThemeSkip {
		if strings.Contains(n, s) {
			return false
		}
	}
	return true
}

// gxRecolor moves the warm hues of an RGBA image to the GX palette in place.
func gxRecolor(t *image.RGBA) {
	if t == nil {
		return
	}
	p := t.Pix
	for i := 0; i+3 < len(p); i += 4 {
		if p[i+3] == 0 {
			continue
		}
		p[i], p[i+1], p[i+2] = gxRecolorPixel(p[i], p[i+1], p[i+2])
	}
}

func gxRecolorPixel(r8, g8, b8 uint8) (uint8, uint8, uint8) {
	r, g, b := float64(r8)/255, float64(g8)/255, float64(b8)/255
	mx := math.Max(r, math.Max(g, b))
	mn := math.Min(r, math.Min(g, b))
	v := mx
	if mx <= 0 {
		return r8, g8, b8
	}
	s := (mx - mn) / mx
	if s < .10 {
		return r8, g8, b8
	}
	var h float64
	switch mx {
	case r:
		h = 60 * math.Mod((g-b)/(mx-mn), 6)
	case g:
		h = 60 * ((b-r)/(mx-mn) + 2)
	default:
		h = 60 * ((r-g)/(mx-mn) + 4)
	}
	if h < 0 {
		h += 360
	}
	// Weight of the warm band 8°..70° with soft edges.
	w := clamp01((h-8)/10) * clamp01((70-h)/10)
	if w <= 0 {
		return r8, g8, b8
	}
	// Bright saturated gold becomes silver-blue, darker browns become navy.
	ns := s * .55
	nv := v * .96
	nh := 214.0
	if v > .78 && s > .35 {
		ns, nh = s*.38, 205
		nv = math.Min(1, v*1.02)
	}
	nr, ng, nb := hsvToRGB(nh, ns, nv)
	mixc := func(a, b float64) uint8 { return uint8(math.Round(255 * math.Max(0, math.Min(1, a+(b-a)*w)))) }
	return mixc(r, nr), mixc(g, ng), mixc(b, nb)
}

func clamp01(x float64) float64 { return math.Max(0, math.Min(1, x)) }

func hsvToRGB(h, s, v float64) (float64, float64, float64) {
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}

// classicUI reads the theme choice once, before the settings are loaded:
// the window art is uploaded at startup.
func (a *App) classicUI() bool {
	if !a.themeRead {
		a.themeRead = true
		if a.cfg.RememberLayout {
			if v, _, err := readClientSettings(); err == nil {
				a.themeClassic = v.ClassicUI
			}
		}
	}
	return a.themeClassic
}
