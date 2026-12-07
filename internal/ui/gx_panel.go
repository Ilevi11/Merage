package ui

import (
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// GXPanel is the GX in-game graphics centre (hotkey ']' / Arabic 'د'). It is
// drawn entirely from the solid texture in the gold-glass interface style and
// edits the client settings live.
type GXPanel struct {
	Open           bool
	X, Y           int
	placed         bool
	dragging       bool
	dragDX, dragDY int
	pressed        int // control index held since the press, -1 none
	hover          int
}

const (
	gxPanelW      = 330
	gxTitleH      = 34
	gxRowH        = 34
	gxPad         = 14
	gxCellW       = 26
	gxCellH       = 16
	gxFooterH     = 46
	gxCloseSize   = 18
	gxControlBase = 100 // footer buttons: base+0 reset, base+1 close, base+2 title close, base+3.. presets
	gxPresetH     = 40
)

type gxRow struct {
	label string
	max   int
	value func(*ClientSettings) *int
}

var gxRows = []gxRow{
	{"الحدة", 3, func(s *ClientSettings) *int { return &s.Sharpen }},
	{"الألوان", 3, func(s *ClientSettings) *int { return &s.ColorGrade }},
	{"التوهج", 3, func(s *ClientSettings) *int { return &s.Bloom }},
	{"ظلال الشمس", 3, func(s *ClientSettings) *int { return &s.SunShadow }},
	{"الظلال العميقة", 3, func(s *ClientSettings) *int { return &s.AO }},
	{"أشعة الشمس", 3, func(s *ClientSettings) *int { return &s.Rays }},
	{"الضباب", 3, func(s *ClientSettings) *int { return &s.Fog }},
	{"الغيوم", 3, func(s *ClientSettings) *int { return &s.Clouds }},
	{"لمعة المؤثرات", 2, func(s *ClientSettings) *int { return &s.Glow }},
	{"السطوع", 4, func(s *ClientSettings) *int { return &s.Brightness }},
	{"التفاصيل", 2, func(s *ClientSettings) *int { return &s.Details }},
	{"مدى الرؤية", 2, func(s *ClientSettings) *int { return &s.VisualDistance }},
}

var (
	gxGlass  = [4]float32{20. / 255, 17. / 255, 15. / 255, .93}
	gxGlass2 = [4]float32{34. / 255, 28. / 255, 23. / 255, .96}
	gxLine   = [4]float32{222. / 255, 190. / 255, 128. / 255, 1}
	gxDim    = [4]float32{140. / 255, 112. / 255, 70. / 255, 1}
	gxGlow   = [4]float32{1, 176. / 255, 80. / 255, 1}
	gxText   = [4]float32{244. / 255, 226. / 255, 190. / 255, 1}
	gxShadow = [4]float32{0, 0, 0, .45}
)

func (p *GXPanel) Size() (int, int) {
	return gxPanelW, gxTitleH + 10 + len(gxRows)*gxRowH + gxPresetH + gxFooterH
}

// Toggle opens or closes the panel.
func (p *GXPanel) Toggle() {
	p.Open = !p.Open
	p.dragging, p.pressed = false, -1
}

func (p *GXPanel) place(w, h int) {
	pw, ph := p.Size()
	if !p.placed {
		p.X, p.Y, p.placed = (w-pw)/2, max(10, (h-ph)/2-40), true
	}
	p.X = max(0, min(p.X, w-pw))
	p.Y = max(0, min(p.Y, h-ph))
}

func inRect(in *platform.Input, x, y, w, h int) bool {
	return in.MouseX >= x && in.MouseX < x+w && in.MouseY >= y && in.MouseY < y+h
}

// Contains reports whether the pointer is over the open panel.
func (p *GXPanel) Contains(x, y int) bool {
	pw, ph := p.Size()
	return p.Open && x >= p.X && x < p.X+pw && y >= p.Y && y < p.Y+ph
}

// rowCells returns the left x of the first value cell of a row.
func (p *GXPanel) rowCells(row int) (x, y int) {
	return p.X + gxPad, p.Y + gxTitleH + 10 + row*gxRowH + (gxRowH-gxCellH)/2
}

func (p *GXPanel) footer() (resetX, closeX, y, bw, bh int) {
	_, ph := p.Size()
	bw, bh = 130, 26
	y = p.Y + ph - gxFooterH + (gxFooterH-bh)/2
	return p.X + gxPad, p.X + gxPanelW - gxPad - bw, y, bw, bh
}

// GX one-click presets: every row to this level, clamped to the row's range.
var gxPresets = []struct {
	label string
	level int
}{{"منخفض", 0}, {"متوسط", 1}, {"عالي", 2}, {"ألترا", 3}}

func (p *GXPanel) presetButton(i int) (x, y, w, h int) {
	_, ph := p.Size()
	w = (gxPanelW - 2*gxPad - 3*6) / len(gxPresets)
	return p.X + gxPanelW - gxPad - (i+1)*w - i*6, p.Y + ph - gxFooterH - gxPresetH + 8, w, 26
}

// control returns the control under the pointer: row*8+cell for value cells,
// gxControlBase+n for buttons, -1 for none.
func (p *GXPanel) control(in *platform.Input) int {
	for r, row := range gxRows {
		x, y := p.rowCells(r)
		for c := 0; c <= row.max; c++ {
			if inRect(in, x+c*(gxCellW+4), y-4, gxCellW+4, gxCellH+8) {
				return r*8 + c
			}
		}
	}
	for i := range gxPresets {
		if x, y, w, h := p.presetButton(i); inRect(in, x, y, w, h) {
			return gxControlBase + 3 + i
		}
	}
	rx, cx, fy, bw, bh := p.footer()
	switch {
	case inRect(in, rx, fy, bw, bh):
		return gxControlBase
	case inRect(in, cx, fy, bw, bh):
		return gxControlBase + 1
	case inRect(in, p.X+gxPanelW-gxCloseSize-8, p.Y+(gxTitleH-gxCloseSize)/2, gxCloseSize, gxCloseSize):
		return gxControlBase + 2
	}
	return -1
}

// Update handles the pointer while open. It reports whether a setting changed
// and whether the panel owns this frame's pointer input.
func (p *GXPanel) Update(in *platform.Input, s *ClientSettings, w, h int) (changed, captured bool) {
	if !p.Open {
		return false, false
	}
	p.place(w, h)
	if in.HasKey(platform.KeyEscape) {
		p.Toggle()
		return false, true
	}
	over := p.Contains(in.MouseX, in.MouseY)
	p.hover = -1
	if over {
		p.hover = p.control(in)
	}
	if in.Pressed && over {
		p.pressed = p.hover
		if p.hover < 0 && in.MouseY < p.Y+gxTitleH {
			p.dragging, p.dragDX, p.dragDY = true, in.MouseX-p.X, in.MouseY-p.Y
		}
	}
	if p.dragging {
		if in.MouseDown {
			p.X, p.Y = in.MouseX-p.dragDX, in.MouseY-p.dragDY
			p.place(w, h)
		} else {
			p.dragging = false
		}
	}
	if in.Clicked {
		if p.pressed >= 0 && p.pressed == p.hover {
			switch {
			case p.pressed == gxControlBase:
				d := DefaultClientSettings()
				for _, row := range gxRows {
					*row.value(s) = *row.value(&d)
				}
				changed = true
			case p.pressed >= gxControlBase+3:
				level := gxPresets[p.pressed-gxControlBase-3].level
				for _, row := range gxRows {
					v := min(level, row.max)
					if row.max == 4 { // brightness keeps its own scale
						continue
					}
					if *row.value(s) != v {
						*row.value(s), changed = v, true
					}
				}
			case p.pressed >= gxControlBase+1:
				p.Open = false
			default:
				row, cell := p.pressed/8, p.pressed%8
				if v := gxRows[row].value(s); *v != cell {
					*v, changed = cell, true
				}
			}
		}
		p.pressed = -1
	}
	captured = over || p.dragging || p.pressed >= 0
	return changed, captured
}

func gxRect(sp render.QuadDrawer, solid *render.Texture, x, y, w, h int, c [4]float32) {
	sp.Draw(solid, float32(x), float32(y), float32(w), float32(h), 0, 0, 1, 1, c)
}

func gxFrame(sp render.QuadDrawer, solid *render.Texture, x, y, w, h int, c [4]float32) {
	gxRect(sp, solid, x, y, w, 1, c)
	gxRect(sp, solid, x, y+h-1, w, 1, c)
	gxRect(sp, solid, x, y, 1, h, c)
	gxRect(sp, solid, x+w-1, y, 1, h, c)
}

func gxButton(sp render.QuadDrawer, f *Font, solid *render.Texture, x, y, w, h int, label string, hot, down bool) {
	fill := gxGlass2
	if hot {
		fill = [4]float32{60. / 255, 46. / 255, 30. / 255, .98}
	}
	if down {
		fill = [4]float32{90. / 255, 64. / 255, 34. / 255, 1}
	}
	gxRect(sp, solid, x, y, w, h, fill)
	gxRect(sp, solid, x+1, y+1, w-2, 1, [4]float32{1, .86, .6, .18})
	border := gxDim
	if hot {
		border = gxGlow
	}
	gxFrame(sp, solid, x, y, w, h, border)
	tw := f.Width(label)
	f.Draw(sp, label, x+(w-tw)/2, y+(h-14)/2, gxText, 0)
}

// Draw renders the open panel.
func (p *GXPanel) Draw(sp render.QuadDrawer, f *Font, solid *render.Texture, s ClientSettings, w, h int) {
	if !p.Open || solid == nil || f == nil {
		return
	}
	p.place(w, h)
	pw, ph := p.Size()
	x, y := p.X, p.Y
	// drop shadow, glass body, double gold frame
	gxRect(sp, solid, x+4, y+5, pw, ph, gxShadow)
	gxRect(sp, solid, x, y, pw, ph, gxGlass)
	gxFrame(sp, solid, x, y, pw, ph, gxLine)
	gxFrame(sp, solid, x+3, y+3, pw-6, ph-6, [4]float32{gxDim[0], gxDim[1], gxDim[2], .7})
	// title bar
	gxRect(sp, solid, x+4, y+4, pw-8, gxTitleH-6, gxGlass2)
	gxRect(sp, solid, x+4, y+4, pw-8, 1, [4]float32{1, .86, .6, .22})
	gxRect(sp, solid, x+16, y+gxTitleH, pw-32, 1, gxLine)
	gxRect(sp, solid, x+pw/2-30, y+gxTitleH-1, 60, 3, gxGlow)
	title := "إعدادات الجرافيكس  GX"
	f.Draw(sp, title, x+(pw-f.Width(title))/2, y+(gxTitleH-14)/2, gxText, 0)
	// close box
	cx, cy := x+pw-gxCloseSize-8, y+(gxTitleH-gxCloseSize)/2
	closeHot := p.hover == gxControlBase+2
	gxButton(sp, f, solid, cx, cy, gxCloseSize, gxCloseSize, "x", closeHot, closeHot && p.pressed == gxControlBase+2)
	// rows
	for r, row := range gxRows {
		ry := y + gxTitleH + 10 + r*gxRowH
		if r%2 == 0 {
			gxRect(sp, solid, x+8, ry, pw-16, gxRowH, [4]float32{1, .85, .55, .035})
		}
		value := *row.value(&s)
		lw := f.Width(row.label)
		f.Draw(sp, row.label, x+pw-gxPad-lw, ry+(gxRowH-14)/2, gxText, 0)
		cellX, cellY := p.rowCells(r)
		for c := 0; c <= row.max; c++ {
			bx := cellX + c*(gxCellW+4)
			fill := [4]float32{.08, .07, .06, .9}
			switch {
			case c == value:
				fill = gxGlow
			case c < value:
				fill = [4]float32{gxDim[0], gxDim[1], gxDim[2], .85}
			}
			hot := p.hover == r*8+c
			gxRect(sp, solid, bx, cellY, gxCellW, gxCellH, fill)
			border := gxDim
			if hot {
				border = gxLine
			}
			gxFrame(sp, solid, bx, cellY, gxCellW, gxCellH, border)
			label := strconv.Itoa(c)
			if c == 0 {
				label = "-"
			}
			tc := gxText
			if c == value {
				tc = [4]float32{.12, .08, .04, 1}
			}
			f.Draw(sp, label, bx+(gxCellW-f.Width(label))/2, cellY+1, tc, 0)
		}
	}
	// presets
	for i, preset := range gxPresets {
		bx, by, bw, bh := p.presetButton(i)
		id := gxControlBase + 3 + i
		gxButton(sp, f, solid, bx, by, bw, bh, preset.label, p.hover == id, p.pressed == id)
	}
	// footer
	gxRect(sp, solid, x+16, y+ph-gxFooterH, pw-32, 1, gxDim)
	rx, bx, fy, bw, bh := p.footer()
	gxButton(sp, f, solid, rx, fy, bw, bh, "الافتراضي", p.hover == gxControlBase, p.pressed == gxControlBase)
	gxButton(sp, f, solid, bx, fy, bw, bh, "إغلاق", p.hover == gxControlBase+1, p.pressed == gxControlBase+1)
}

// Exported gold-glass pieces, shared by other GX in-game windows.
var (
	GXGlass, GXGlass2, GXLine, GXDim = gxGlass, gxGlass2, gxLine, gxDim
	GXGlow, GXText, GXShadow         = gxGlow, gxText, gxShadow
)

func GXRect(sp render.QuadDrawer, solid *render.Texture, x, y, w, h int, c [4]float32) {
	gxRect(sp, solid, x, y, w, h, c)
}

func GXFrame(sp render.QuadDrawer, solid *render.Texture, x, y, w, h int, c [4]float32) {
	gxFrame(sp, solid, x, y, w, h, c)
}

func GXButton(sp render.QuadDrawer, f *Font, solid *render.Texture, x, y, w, h int, label string, hot, down bool) {
	gxButton(sp, f, solid, x, y, w, h, label, hot, down)
}
