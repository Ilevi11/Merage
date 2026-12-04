package platform

import (
	"github.com/go-gl/glfw/v3.4/glfw"
	"image"
)

// CursorResizeV is the OS vertical resize cursor used when hovering or dragging chat pane edges.
const CursorResizeV = 7

// Cursors owns OS cursor handles; its lifetime must end before glfw.Terminate.
type Cursors struct {
	handles [8]*glfw.Cursor
	window  *Window
	current int
	screen  ScreenMode
}

func NewCursors(w *Window) *Cursors {
	c := &Cursors{window: w, current: -1}
	c.handles[CursorResizeV] = glfw.CreateStandardCursor(glfw.ResizeNSCursor)
	return c
}
func (c *Cursors) Load(index int, pixels []byte, width, height, hx, hy int) {
	if index < 0 || index >= len(c.handles) {
		return
	}
	if old := c.handles[index]; old != nil {
		old.Destroy()
	}
	c.handles[index] = glfw.CreateCursor(&image.NRGBA{Pix: pixels, Stride: width * 4, Rect: image.Rect(0, 0, width, height)}, hx, hy)
	c.current = -1
}
func (c *Cursors) Set(index int) {
	if index < 0 || index >= len(c.handles) || c.handles[index] == nil {
		index = 0
	}
	if c.window.GetAttrib(glfw.Focused) == glfw.False {
		c.current = -1
		return
	}
	if index == c.current && c.screen == c.window.screen {
		return
	}
	c.window.SetCursor(c.handles[index])
	c.current = index
	c.screen = c.window.screen
}
func (c *Cursors) Close() {
	c.window.SetCursor(nil)
	for i, h := range c.handles {
		if h != nil {
			h.Destroy()
			c.handles[i] = nil
		}
	}
}
