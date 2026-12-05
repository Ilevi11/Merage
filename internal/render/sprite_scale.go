package render

// GX per-window interface size: a window draws in its own layout space and
// the batch maps it to the screen as screen = offset + p*scale. The mapping
// applies to quads, clip rectangles, circles and rotated quads alike.

type spriteXform struct {
	ax, ay, k float32
	on        bool
}

func (x spriteXform) point(px, py float32) (float32, float32) {
	if !x.on {
		return px, py
	}
	return x.ax + px*x.k, x.ay + py*x.k
}

// PushScale maps layout point (lx,ly) to screen point (sx,sy) and scales
// everything around it by k; the returned func restores the previous mapping.
func (s *Sprites) PushScale(sx, sy, lx, ly, k float32) func() {
	prev := s.xf
	inner := spriteXform{ax: sx - lx*k, ay: sy - ly*k, k: k, on: true}
	if prev.on {
		inner = spriteXform{ax: prev.ax + inner.ax*prev.k, ay: prev.ay + inner.ay*prev.k, k: inner.k * prev.k, on: true}
	}
	s.xf = inner
	return func() { s.xf = prev }
}

// MapRect returns where a layout rectangle lands on screen under the current mapping.
func (s *Sprites) MapRect(x, y, w, h int) (int, int, int, int) {
	if !s.xf.on {
		return x, y, w, h
	}
	fx, fy := s.xf.point(float32(x), float32(y))
	return int(fx + .5), int(fy + .5), int(float32(w)*s.xf.k + .5), int(float32(h)*s.xf.k + .5)
}
