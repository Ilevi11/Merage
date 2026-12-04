package render

import "testing"

func TestHoverMemoryBridgesPointerMovement(t *testing.T) {
	var m hoverMemory
	if _, ok := m.recall(10, 10, 1); ok {
		t.Fatal("empty memory returned a sample")
	}
	m.remember(100, 100, .4, 5)
	if v, ok := m.recall(120, 110, 6); !ok || v != .4 {
		t.Fatal("nearby pointer lost the last sample", v, ok)
	}
	if _, ok := m.recall(100+hoverMemoryPixels+1, 100, 6); ok {
		t.Fatal("distant pointer reused the last sample")
	}
	if _, ok := m.recall(100, 100, 5+hoverMemoryFrames+1); ok {
		t.Fatal("stale sample reused")
	}
	if _, ok := m.recall(100, 100, 4); ok {
		t.Fatal("sample reused before it was taken")
	}
}
