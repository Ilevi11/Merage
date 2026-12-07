package platform

import (
	"runtime"
	"slices"
	"testing"
)

func TestRendererChoicesRoundTrip(t *testing.T) {
	choices := RendererChoices()
	hasDX11 := runtime.GOOS == "windows"
	if slices.Contains(choices, RendererDX11) != hasDX11 {
		t.Fatalf("DX11 availability on %s: %v", runtime.GOOS, choices)
	}
	for _, choice := range choices {
		if parsed, ok := ParseRenderer(choice.String()); !ok || parsed != choice {
			t.Fatalf("%v round trip returned %v, valid=%v", choice, parsed, ok)
		}
	}
	want := []RendererPreference{RendererAuto, RendererVulkan}
	if hasDX11 {
		want = append(want, RendererDX11)
	}
	want = append(want, RendererOpenGL)
	if !slices.Equal(choices, want) {
		t.Fatalf("renderer choices on %s: %v, want %v", runtime.GOOS, choices, want)
	}
	if _, ok := ParseRenderer("DX11"); ok != hasDX11 {
		t.Fatalf("DX11 parsing on %s: valid=%v", runtime.GOOS, ok)
	}
}
