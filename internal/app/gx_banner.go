package app

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg" // banners picked from the PC may be JPEG
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Season banners live in data/interface/gx/season beside the client. GMs
// pick a picture from their PC in the admin console: it is scaled, saved
// there as PNG and its name stored in the season.

const bannerDir = "interface/gx/season"

func (a *App) bannerPath(name string) string {
	if a.arc == nil || a.arc.Directory() == "" {
		return ""
	}
	return filepath.Join(a.arc.Directory(), filepath.FromSlash(bannerDir), name)
}

// bannerTexture loads a banner from disk once (files added while the game
// runs are not in the asset index).
func (a *App) bannerTexture(name string) *render.Texture {
	if name == "" {
		return nil
	}
	if a.banners == nil {
		a.banners = map[string]*render.Texture{}
	}
	if t, ok := a.banners[name]; ok {
		return t
	}
	a.banners[name] = nil
	path := a.bannerPath(name)
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	tex, err := img.DecodePNG(b)
	if err != nil {
		return nil
	}
	t, err := a.uploadInterfaceTexture(tex)
	if err != nil {
		return nil
	}
	a.banners[name] = t
	return t
}

// importBanner converts a picture to a PNG banner (at most 1920 pixels wide)
// in the banner folder and returns its file name.
func (a *App) importBanner(src string) (string, error) {
	b, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	m, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return "", fmt.Errorf("not a PNG or JPEG picture: %w", err)
	}
	bounds := m.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < 64 || h < 32 {
		return "", fmt.Errorf("the picture is too small (%dx%d)", w, h)
	}
	if w > 1920 {
		h = h * 1920 / w
		w = 1920
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if w == bounds.Dx() {
		draw.Draw(dst, dst.Bounds(), m, bounds.Min, draw.Src)
	} else {
		scaleBilinear(dst, m)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return "", err
	}
	name := fmt.Sprintf("banner_%d.png", time.Now().Unix())
	path := a.bannerPath(name)
	if path == "" {
		return "", fmt.Errorf("the client data folder is not available")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		return "", err
	}
	return name, nil
}

func scaleBilinear(dst *image.RGBA, src image.Image) {
	sb := src.Bounds()
	dw, dh := dst.Bounds().Dx(), dst.Bounds().Dy()
	sw, sh := sb.Dx(), sb.Dy()
	at := func(x, y int) [4]float64 {
		x = max(0, min(sw-1, x))
		y = max(0, min(sh-1, y))
		r, g, b, a := src.At(sb.Min.X+x, sb.Min.Y+y).RGBA()
		return [4]float64{float64(r), float64(g), float64(b), float64(a)}
	}
	for y := 0; y < dh; y++ {
		fy := (float64(y)+.5)*float64(sh)/float64(dh) - .5
		y0 := int(fy)
		ty := fy - float64(y0)
		for x := 0; x < dw; x++ {
			fx := (float64(x)+.5)*float64(sw)/float64(dw) - .5
			x0 := int(fx)
			tx := fx - float64(x0)
			c00, c10, c01, c11 := at(x0, y0), at(x0+1, y0), at(x0, y0+1), at(x0+1, y0+1)
			i := dst.PixOffset(x, y)
			for c := 0; c < 4; c++ {
				v := (c00[c]*(1-tx)+c10[c]*tx)*(1-ty) + (c01[c]*(1-tx)+c11[c]*tx)*ty
				dst.Pix[i+c] = uint8(v / 257)
			}
		}
	}
}

// bannerFiles lists the banners already in the folder, newest first.
func (a *App) bannerFiles() []string {
	path := a.bannerPath("")
	if path == "" {
		return nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil
	}
	var out []string
	for i := len(entries) - 1; i >= 0; i-- {
		if n := entries[i].Name(); strings.HasSuffix(strings.ToLower(n), ".png") {
			out = append(out, n)
		}
	}
	return out
}
