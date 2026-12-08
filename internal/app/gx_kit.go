package app

import (
	"math"
	"strings"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX modern UI kit: the flat dark style of the GX windows (Battle Pass,
// Journal, toasts). Rounded shapes come from a small anti-aliased disk
// texture split into quarters, so they cost ordinary quads and no extra
// draw calls.

var (
	kBg     = [4]float32{.034, .041, .062, .985}
	kPanel  = [4]float32{.064, .077, .108, 1}
	kPanel2 = [4]float32{.088, .104, .143, 1}
	kPanel3 = [4]float32{.122, .14, .188, 1}
	kLine   = [4]float32{.62, .74, 1, .11}
	kText   = [4]float32{.95, .95, .97, 1}
	kMuted  = [4]float32{.62, .64, .70, 1}
	kFaint  = [4]float32{.42, .44, .50, 1}
	kGold   = [4]float32{1, .76, .30, 1}
	kGold2  = [4]float32{1, .58, .16, 1}
	kBlue   = [4]float32{.38, .64, 1, 1}
	kGreen  = [4]float32{.36, .86, .56, 1}
	kRed    = [4]float32{1, .40, .40, 1}
	kPurple = [4]float32{.72, .52, 1, 1}
	kShadow = [4]float32{0, 0, 0, .5}
)

func withAlpha(c [4]float32, a float32) [4]float32 { return [4]float32{c[0], c[1], c[2], c[3] * a} }

func mix(a, b [4]float32, t float32) [4]float32 {
	return [4]float32{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t, a[3] + (b[3]-a[3])*t}
}

type gxKit struct {
	disk, ring, glow, vgrad, hgrad, inv *render.Texture
	ready                               bool
}

// kitTextures builds the kit textures once.
func (a *App) kitTextures() *gxKit {
	k := &a.kitTex
	if k.ready {
		return k
	}
	k.ready = true
	const n = 128
	disk := make([]byte, n*n*4)
	ring := make([]byte, n*n*4)
	glow := make([]byte, n*n*4)
	inv := make([]byte, n*n*4)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := float64(x)+.5-n/2, float64(y)+.5-n/2
			d := math.Hypot(dx, dy)
			edge := float32(math.Max(0, math.Min(1, n/2-d)))
			inner := float32(math.Max(0, math.Min(1, d-(n/2-n/2*0.11))))
			g := float32(math.Max(0, 1-d/(n/2)))
			i := (y*n + x) * 4
			for c := 0; c < 3; c++ {
				disk[i+c], ring[i+c], glow[i+c], inv[i+c] = 255, 255, 255, 255
			}
			inv[i+3] = byte((1 - edge) * 255)
			disk[i+3] = byte(edge * 255)
			ring[i+3] = byte(edge * inner * 255)
			glow[i+3] = byte(g * g * 255)
		}
	}
	vg := make([]byte, n*4)
	hg := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float32(i) / float32(n-1)
		for c := 0; c < 3; c++ {
			vg[i*4+c], hg[i*4+c] = 255, 255
		}
		vg[i*4+3] = byte(t * 255)
		hg[i*4+3] = byte(t * 255)
	}
	up := func(w, h int, pix []byte) *render.Texture {
		t, err := a.uploadInterfaceTexture(img.Texture{RGBA: &img.RGBA{W: w, H: h, Pix: pix}})
		if err != nil {
			return nil
		}
		return t
	}
	k.disk, k.ring, k.glow, k.inv = up(n, n, disk), up(n, n, ring), up(n, n, glow), up(n, n, inv)
	k.vgrad, k.hgrad = up(1, n, vg), up(n, 1, hg)
	return k
}

// ---------------------------------------------------------------- shapes

func (a *App) kRect(x, y, w, h int, c [4]float32) {
	if w <= 0 || h <= 0 || c[3] <= 0 {
		return
	}
	a.sprites.Draw(a.white, float32(x), float32(y), float32(w), float32(h), 0, 0, 1, 1, c)
}

// kRound fills a rounded rectangle.
func (a *App) kRound(x, y, w, h, r int, c [4]float32) {
	k := a.kitTextures()
	r = min(r, w/2, h/2)
	if r <= 0 || k.disk == nil {
		a.kRect(x, y, w, h, c)
		return
	}
	a.kRect(x+r, y, w-2*r, h, c)
	a.kRect(x, y+r, r, h-2*r, c)
	a.kRect(x+w-r, y+r, r, h-2*r, c)
	a.kCorners(k.disk, x, y, w, h, r, c)
}

// kRoundTop rounds only the top corners.
func (a *App) kRoundTop(x, y, w, h, r int, c [4]float32) {
	k := a.kitTextures()
	r = min(r, w/2, h)
	if r <= 0 || k.disk == nil {
		a.kRect(x, y, w, h, c)
		return
	}
	a.kRect(x+r, y, w-2*r, h, c)
	a.kRect(x, y+r, r, h-r, c)
	a.kRect(x+w-r, y+r, r, h-r, c)
	sp, fr := a.sprites, float32(r)
	sp.Draw(k.disk, float32(x), float32(y), fr, fr, 0, 0, .5, .5, c)
	sp.Draw(k.disk, float32(x+w-r), float32(y), fr, fr, .5, 0, 1, .5, c)
}

func (a *App) kCorners(t *render.Texture, x, y, w, h, r int, c [4]float32) {
	sp, fr := a.sprites, float32(r)
	sp.Draw(t, float32(x), float32(y), fr, fr, 0, 0, .5, .5, c)
	sp.Draw(t, float32(x+w-r), float32(y), fr, fr, .5, 0, 1, .5, c)
	sp.Draw(t, float32(x), float32(y+h-r), fr, fr, 0, .5, .5, 1, c)
	sp.Draw(t, float32(x+w-r), float32(y+h-r), fr, fr, .5, .5, 1, 1, c)
}

// kMaskCorners paints the outside of rounded corners in c, so a square
// picture drawn before looks rounded on a background of colour c.
func (a *App) kMaskCorners(x, y, w, h, r int, c [4]float32, top, bottom bool) {
	k := a.kitTextures()
	if k.inv == nil || r <= 0 {
		return
	}
	sp, fr := a.sprites, float32(r)
	if top {
		sp.Draw(k.inv, float32(x), float32(y), fr, fr, 0, 0, .5, .5, c)
		sp.Draw(k.inv, float32(x+w-r), float32(y), fr, fr, .5, 0, 1, .5, c)
	}
	if bottom {
		sp.Draw(k.inv, float32(x), float32(y+h-r), fr, fr, 0, .5, .5, 1, c)
		sp.Draw(k.inv, float32(x+w-r), float32(y+h-r), fr, fr, .5, .5, 1, 1, c)
	}
}

// kImageCover draws t filling the box, cropped to keep its aspect.
func (a *App) kImageCover(t *render.Texture, x, y, w, h int, tint [4]float32) {
	if t == nil || t.W == 0 || t.H == 0 || w <= 0 || h <= 0 {
		return
	}
	ta, ba := float32(t.W)/float32(t.H), float32(w)/float32(h)
	u0, v0, u1, v1 := float32(0), float32(0), float32(1), float32(1)
	if ta > ba {
		f := ba / ta
		u0, u1 = (1-f)/2, (1+f)/2
	} else {
		f := ta / ba
		v0 = (1 - f) * .35
		v1 = v0 + f
	}
	a.sprites.Draw(t, float32(x), float32(y), float32(w), float32(h), u0, v0, u1, v1, tint)
}

// kBorder outlines a rounded rectangle with a thin line.
func (a *App) kBorder(x, y, w, h, r int, c [4]float32) {
	k := a.kitTextures()
	r = min(r, w/2, h/2)
	if r <= 1 || k.ring == nil {
		a.kRect(x, y, w, 1, c)
		a.kRect(x, y+h-1, w, 1, c)
		a.kRect(x, y+1, 1, h-2, c)
		a.kRect(x+w-1, y+1, 1, h-2, c)
		return
	}
	a.kRect(x+r, y, w-2*r, 1, c)
	a.kRect(x+r, y+h-1, w-2*r, 1, c)
	a.kRect(x, y+r, 1, h-2*r, c)
	a.kRect(x+w-1, y+r, 1, h-2*r, c)
	a.kCorners(k.ring, x, y, w, h, r, c)
}

// kVGrad fades c from transparent at the top to opaque at the bottom
// (flip reverses it).
func (a *App) kVGrad(x, y, w, h int, c [4]float32, flip bool) {
	k := a.kitTextures()
	if k.vgrad == nil || w <= 0 || h <= 0 {
		return
	}
	v0, v1 := float32(0), float32(1)
	if flip {
		v0, v1 = 1, 0
	}
	a.sprites.Draw(k.vgrad, float32(x), float32(y), float32(w), float32(h), 0, v0, 1, v1, c)
}

// kHGrad fades c from transparent on the left to opaque on the right.
func (a *App) kHGrad(x, y, w, h int, c [4]float32, flip bool) {
	k := a.kitTextures()
	if k.hgrad == nil || w <= 0 || h <= 0 {
		return
	}
	u0, u1 := float32(0), float32(1)
	if flip {
		u0, u1 = 1, 0
	}
	a.sprites.Draw(k.hgrad, float32(x), float32(y), float32(w), float32(h), u0, 0, u1, 1, c)
}

// kGlow draws a soft round glow centred at cx, cy.
func (a *App) kGlow(cx, cy, radius int, c [4]float32) {
	k := a.kitTextures()
	if k.glow == nil {
		return
	}
	a.sprites.Draw(k.glow, float32(cx-radius), float32(cy-radius), float32(2*radius), float32(2*radius), 0, 0, 1, 1, c)
}

// kCircle fills a circle.
func (a *App) kCircle(cx, cy, radius int, c [4]float32) {
	k := a.kitTextures()
	if k.disk == nil {
		a.kRect(cx-radius, cy-radius, 2*radius, 2*radius, c)
		return
	}
	a.sprites.Draw(k.disk, float32(cx-radius), float32(cy-radius), float32(2*radius), float32(2*radius), 0, 0, 1, 1, c)
}

func (a *App) kRingCircle(cx, cy, radius int, c [4]float32) {
	k := a.kitTextures()
	if k.ring == nil {
		return
	}
	a.sprites.Draw(k.ring, float32(cx-radius), float32(cy-radius), float32(2*radius), float32(2*radius), 0, 0, 1, 1, c)
}

// kShadow draws a soft drop shadow under a w×h box.
func (a *App) kShadowBox(x, y, w, h int, alpha float32) {
	for i := 1; i <= 4; i++ {
		d := i * 3
		a.kRound(x-d+2, y-d+6, w+2*d-4, h+2*d-4, 14+d, [4]float32{0, 0, 0, alpha * .09})
	}
}

// kCheck draws a check mark centred at cx, cy.
func (a *App) kCheck(cx, cy, size int, c [4]float32) {
	s := float32(size)
	sp := a.sprites
	sp.DrawRotated(a.white, float32(cx)-s*.2, float32(cy)+s*.08, s*.38, s*.13, .785, 0, 0, 1, 1, c)
	sp.DrawRotated(a.white, float32(cx)+s*.1, float32(cy)-s*.04, s*.62, s*.13, -.873, 0, 0, 1, 1, c)
}

// kLock draws a small padlock.
func (a *App) kLock(cx, cy, size int, c [4]float32) {
	bw, bh := size*7/10, size*5/10
	a.kRound(cx-bw/2, cy-bh/2+size/8, bw, bh, max(2, size/8), c)
	a.kRingCircle(cx, cy-size/8, size*3/10, c)
	a.kRingCircle(cx, cy-size/8, size*3/10-1, c)
}

// ---------------------------------------------------------------- text

func (a *App) kFont(size int) *ui.Font {
	switch {
	case size >= 3 && a.fontXL != nil:
		return a.fontXL
	case size == 2 && a.fontL != nil:
		return a.fontL
	case size == 1 && a.fontM != nil:
		return a.fontM
	}
	return a.font
}

func (a *App) kFontH(size int) int {
	if f := a.kFont(size); f != nil && f.Height > 0 {
		return f.Height
	}
	return 14
}

func (a *App) kWidth(size int, s string) int { return a.kFont(size).Width(s) }

func (a *App) kText(size int, s string, x, y int, c [4]float32) {
	a.kFont(size).Draw(a.sprites, s, x, y, c, 0)
}

func (a *App) kTextR(size int, s string, x, y int, c [4]float32) {
	f := a.kFont(size)
	f.Draw(a.sprites, s, x-f.Width(s), y, c, 0)
}

func (a *App) kTextC(size int, s string, x, y, w int, c [4]float32) {
	f := a.kFont(size)
	f.Draw(a.sprites, s, x+(w-f.Width(s))/2, y, c, 0)
}

// kFit shortens s with an ellipsis to fit w pixels.
func (a *App) kFit(size int, s string, w int) string {
	f := a.kFont(size)
	if f.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && f.Width(string(r)+"…") > w {
		r = r[:len(r)-1]
	}
	return strings.TrimSpace(string(r)) + "…"
}

// kSpaced draws letter-spaced capitals for small labels.
func (a *App) kSpaced(size int, s string, x, y int, c [4]float32) int {
	f := a.kFont(size)
	for _, r := range s {
		ch := string(r)
		f.Draw(a.sprites, ch, x, y, c, 0)
		x += f.Width(ch) + 2
	}
	return x
}

func (a *App) kSpacedWidth(size int, s string) int {
	f := a.kFont(size)
	w := 0
	for _, r := range s {
		w += f.Width(string(r)) + 2
	}
	return w
}

// ---------------------------------------------------------------- interaction

type kScroll struct {
	pos, target float32
	drag        bool
	dragFrom    float32
	dragAt      int
}

type kitState struct {
	pressed string
	hover   map[string]float32
	scrolls map[string]*kScroll
}

// kUI draws the widgets of one window for one frame.
type kUI struct {
	a    *App
	st   *kitState
	in   *platform.Input
	busy bool // the window is moving: widgets ignore the pointer
}

func (st *kitState) scroll(id string) *kScroll {
	if st.scrolls == nil {
		st.scrolls = map[string]*kScroll{}
	}
	s := st.scrolls[id]
	if s == nil {
		s = &kScroll{}
		st.scrolls[id] = s
	}
	return s
}

func (u *kUI) hit(x, y, w, h int) bool {
	in := u.in
	return !u.busy && in.MouseX >= x && in.MouseX < x+w && in.MouseY >= y && in.MouseY < y+h
}

// hover returns the eased hover amount of a widget.
func (u *kUI) hover(id string, on bool) float32 {
	if u.st.hover == nil {
		u.st.hover = map[string]float32{}
	}
	v := u.st.hover[id]
	target := float32(0)
	if on {
		target = 1
	}
	v += (target - v) * min(1, float32(u.a.frameDT)*14)
	u.st.hover[id] = v
	return v
}

// clicked reports a press and release inside the same widget.
func (u *kUI) clicked(id string, x, y, w, h int) bool {
	hot := u.hit(x, y, w, h)
	if hot && u.in.Pressed {
		u.st.pressed = id
	}
	return hot && u.in.Clicked && u.st.pressed == id
}

const (
	kPrimary = iota
	kSecondary
	kGhost
	kDisabled
	kDanger
)

// button draws a rounded button.
func (u *kUI) button(id string, x, y, w, h int, label string, style int) bool {
	a := u.a
	hot := u.hit(x, y, w, h) && style != kDisabled
	t := u.hover(id, hot)
	down := hot && u.in.MouseDown && u.st.pressed == id
	r := min(8, h/2)
	switch style {
	case kPrimary:
		base := mix(kGold2, kGold, .35+.3*t)
		if down {
			base = mix(base, [4]float32{0, 0, 0, 1}, .15)
		}
		a.kGlow(x+w/2, y+h/2, w/2+12, withAlpha(kGold, .10+.12*t))
		a.kRound(x, y, w, h, r, base)
		a.kVGrad(x, y, w, h/2, [4]float32{1, 1, 1, .18}, true)
		a.kTextC(1, a.kFit(1, label, w-16), x, y+(h-a.kFontH(1))/2, w, [4]float32{.12, .08, .02, 1})
	case kSecondary, kDanger:
		bg := mix(kPanel3, [4]float32{.2, .21, .25, 1}, t)
		line := mix(kLine, [4]float32{1, 1, 1, .22}, t)
		tc := kText
		if style == kDanger {
			line = mix(withAlpha(kRed, .4), kRed, t)
			tc = mix(kRed, kText, t*.4)
		}
		if down {
			bg = mix(bg, [4]float32{0, 0, 0, 1}, .2)
		}
		a.kRound(x, y, w, h, r, bg)
		a.kBorder(x, y, w, h, r, line)
		a.kTextC(1, a.kFit(1, label, w-14), x, y+(h-a.kFontH(1))/2, w, tc)
	case kGhost:
		if t > .01 {
			a.kRound(x, y, w, h, r, [4]float32{1, 1, 1, .06 * t})
		}
		a.kTextC(1, a.kFit(1, label, w-10), x, y+(h-a.kFontH(1))/2, w, mix(kMuted, kText, t))
	case kDisabled:
		a.kRound(x, y, w, h, r, kPanel2)
		a.kTextC(1, a.kFit(1, label, w-14), x, y+(h-a.kFontH(1))/2, w, kFaint)
	}
	return style != kDisabled && u.clicked(id, x, y, w, h)
}

// tab draws an underlined tab; it returns true when clicked.
func (u *kUI) tab(id string, x, y, h int, label string, active bool) (bool, int) {
	a := u.a
	w := a.kWidth(1, label) + 28
	hot := u.hit(x, y, w, h)
	t := u.hover(id, hot || active)
	c := mix(kMuted, kText, t)
	if active {
		c = kText
	}
	a.kTextC(1, label, x, y+(h-a.kFontH(1))/2-1, w, c)
	if active {
		a.kRound(x+10, y+h-3, w-20, 3, 1, kGold)
		a.kGlow(x+w/2, y+h-2, w/2, withAlpha(kGold, .12))
	} else if t > .01 {
		a.kRound(x+14, y+h-2, w-28, 2, 1, withAlpha(kMuted, .5*t))
	}
	return u.clicked(id, x, y, w, h), w
}

// pill draws a selectable rounded chip.
func (u *kUI) pill(id string, x, y, h int, label string, active bool) (bool, int) {
	a := u.a
	w := a.kWidth(0, label) + 24
	hot := u.hit(x, y, w, h)
	t := u.hover(id, hot)
	if active {
		a.kRound(x, y, w, h, h/2, withAlpha(kGold, .16))
		a.kBorder(x, y, w, h, h/2, withAlpha(kGold, .7))
		a.kTextC(0, label, x, y+(h-a.kFontH(0))/2, w, kGold)
	} else {
		a.kRound(x, y, w, h, h/2, mix(kPanel2, kPanel3, t))
		a.kBorder(x, y, w, h, h/2, kLine)
		a.kTextC(0, label, x, y+(h-a.kFontH(0))/2, w, mix(kMuted, kText, t))
	}
	return u.clicked(id, x, y, w, h), w
}

// chip draws a static label chip and returns its width.
func (a *App) kChip(x, y, h int, label string, fg, bg [4]float32) int {
	w := a.kWidth(0, label) + 20
	a.kRound(x, y, w, h, h/2, bg)
	a.kTextC(0, label, x, y+(h-a.kFontH(0))/2, w, fg)
	return w
}

// bar draws a rounded progress bar.
func (a *App) kBar(x, y, w, h int, frac float32, c [4]float32) {
	frac = max(0, min(1, frac))
	r := h / 2
	a.kRound(x, y, w, h, r, [4]float32{1, 1, 1, .07})
	if fw := int(float32(w) * frac); fw > 0 {
		fw = max(fw, h)
		a.kRound(x, y, fw, h, r, c)
		a.kVGrad(x+r, y, fw-2*r, h/2+1, [4]float32{1, 1, 1, .25}, true)
		if frac < 1 {
			a.kGlow(x+fw-r, y+h/2, h*2, withAlpha(c, .35))
		}
	}
}

// vscroll clips a vertical list area; it returns the scroll offset and a
// function that ends the clip and draws the scrollbar.
func (u *kUI) vscroll(id string, x, y, w, h, content int) (int, func()) {
	a, s := u.a, u.st.scroll(id)
	maxOff := float32(max(0, content-h))
	if u.hit(x, y, w, h) && u.in.Wheel != 0 {
		s.target -= float32(u.in.Wheel) / 120 * 72
	}
	barX := x + w - 6
	var thumbH, thumbY int
	if maxOff > 0 {
		thumbH = max(36, h*h/max(content, 1))
		thumbY = y + int(float32(h-thumbH)*(s.pos/maxOff))
		if u.in.Pressed && u.hit(barX-4, y, 12, h) {
			s.drag, s.dragAt, s.dragFrom = true, u.in.MouseY, s.target
		}
	}
	if s.drag {
		if u.in.MouseDown && maxOff > 0 {
			s.target = s.dragFrom + float32(u.in.MouseY-s.dragAt)*maxOff/float32(max(1, h-thumbH))
		} else {
			s.drag = false
		}
	}
	s.target = max(0, min(maxOff, s.target))
	s.pos += (s.target - s.pos) * min(1, float32(a.frameDT)*16)
	if math.Abs(float64(s.target-s.pos)) < .5 {
		s.pos = s.target
	}
	restore := a.sprites.ClipRect(float32(x), float32(y), float32(w), float32(h))
	return int(s.pos), func() {
		restore()
		if maxOff > 0 {
			hot := u.hit(barX-4, y, 12, h) || s.drag
			c := withAlpha(kMuted, .25)
			if hot {
				c = withAlpha(kMuted, .55)
			}
			a.kRound(barX, thumbY, 4, thumbH, 2, c)
		}
	}
}

// kAnyDrag reports a scrollbar being dragged.
func (st *kitState) anyDrag() bool {
	for _, s := range st.scrolls {
		if s.drag {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- windows

// kWindow is a movable, resizable GX window.
type kWindow struct {
	open               bool
	anim               float32
	x, y, w, h         int
	placed             bool
	dragging, resizing bool
	dx, dy             int
	frame              platform.Input
	fresh              bool
	ui                 kitState
}

func (wd *kWindow) place(sw, sh, minW, minH int) {
	wd.w = max(min(wd.w, sw-8), min(minW, sw-8))
	wd.h = max(min(wd.h, sh-8), min(minH, sh-8))
	if !wd.placed {
		wd.x, wd.y, wd.placed = (sw-wd.w)/2, max(4, (sh-wd.h)/2), true
	}
	wd.x = max(0, min(wd.x, sw-wd.w))
	wd.y = max(0, min(wd.y, sh-wd.h))
}

func (wd *kWindow) contains(x, y int) bool {
	return wd.open && x >= wd.x && x < wd.x+wd.w && y >= wd.y && y < wd.y+wd.h
}

func (wd *kWindow) busy() bool {
	return wd.dragging || wd.resizing || wd.ui.pressed != "" || wd.ui.anyDrag()
}

// capture takes the pointer from the game while over the window.
func (wd *kWindow) capture(in *platform.Input) *platform.Input {
	if !wd.open {
		return in
	}
	wd.frame, wd.fresh = *in, true
	if wd.contains(in.MouseX, in.MouseY) || wd.busy() {
		out := *in
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		out.RightPressed, out.RightDown, out.MiddlePressed = false, false, false
		out.Wheel = 0
		return &out
	}
	return in
}

// begin starts a frame: it handles moving (dragH pixels at the top) and
// resizing, draws the window body and returns the widget context.
func (a *App) kBegin(wd *kWindow, sw, sh, minW, minH, dragH int) *kUI {
	in := wd.frame
	if !wd.fresh {
		in = platform.Input{MouseX: wd.frame.MouseX, MouseY: wd.frame.MouseY, MouseDown: wd.frame.MouseDown}
	}
	wd.place(sw, sh, minW, minH)
	wd.anim = min(1, wd.anim+float32(a.frameDT)*6)
	u := &kUI{a: a, st: &wd.ui, in: &in}
	if in.Pressed && u.hit(wd.x, wd.y, wd.w-56, dragH) {
		wd.dragging, wd.dx, wd.dy = true, in.MouseX-wd.x, in.MouseY-wd.y
	}
	if wd.dragging {
		if in.MouseDown {
			wd.x, wd.y = in.MouseX-wd.dx, in.MouseY-wd.dy
			wd.place(sw, sh, minW, minH)
		} else {
			wd.dragging = false
		}
	}
	gx, gy := wd.x+wd.w-18, wd.y+wd.h-18
	if in.Pressed && u.hit(gx, gy, 18, 18) {
		wd.resizing, wd.dx, wd.dy = true, in.MouseX-wd.w, in.MouseY-wd.h
	}
	if wd.resizing {
		if in.MouseDown {
			wd.w, wd.h = max(minW, in.MouseX-wd.dx), max(minH, in.MouseY-wd.dy)
			wd.place(sw, sh, minW, minH)
		} else {
			wd.resizing = false
		}
	}
	u.busy = wd.dragging || wd.resizing
	ease := 1 - (1-wd.anim)*(1-wd.anim)
	a.kShadowBox(wd.x, wd.y, wd.w, wd.h, ease)
	a.kRound(wd.x, wd.y, wd.w, wd.h, 14, withAlpha(kBg, ease))
	a.kBorder(wd.x, wd.y, wd.w, wd.h, 14, withAlpha(kLine, ease))
	return u
}

// kEnd draws the resize grip and finishes the frame.
func (a *App) kEnd(wd *kWindow, u *kUI) {
	gx, gy := wd.x+wd.w-16, wd.y+wd.h-16
	c := withAlpha(kMuted, .35)
	if u.hit(gx, gy, 16, 16) || wd.resizing {
		c = withAlpha(kGold, .8)
	}
	for i := 0; i < 3; i++ {
		a.kRect(gx+10-i*4, gy+11, 2, 2, c)
		a.kRect(gx+11, gy+10-i*4, 2, 2, c)
	}
	if !u.in.MouseDown {
		u.st.pressed = ""
	}
	wd.fresh = false
}

// kClose draws a round close button.
func (u *kUI) close(id string, x, y int) bool {
	a := u.a
	hot := u.hit(x, y, 30, 30)
	t := u.hover(id, hot)
	a.kCircle(x+15, y+15, 15, [4]float32{0, 0, 0, .35 + .25*t})
	c := mix(kMuted, kText, t)
	a.sprites.DrawRotated(a.white, float32(x+15), float32(y+15), 13, 2, .785, 0, 0, 1, 1, c)
	a.sprites.DrawRotated(a.white, float32(x+15), float32(y+15), 13, 2, -.785, 0, 0, 1, 1, c)
	return u.clicked(id, x, y, 30, 30)
}
