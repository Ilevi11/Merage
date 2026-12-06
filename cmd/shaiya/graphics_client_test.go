package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func TestRendererStartupSelection(t *testing.T) {
	startupFailure := errors.New("renderer unavailable")
	sessionFailure := errors.New("session interrupted")
	auto, vk, dx, gl := platform.RendererAuto, platform.RendererVulkan, platform.RendererDX11, platform.RendererOpenGL
	fallback := []platform.RendererPreference{vk}
	if platform.DX11Supported {
		fallback = append(fallback, dx)
	}
	fallback = append(fallback, gl)
	type startupTest struct {
		name       string
		preference platform.RendererPreference
		failures   map[platform.RendererPreference]error
		want       []platform.RendererPreference
		wantErrs   []error
	}
	tests := []startupTest{
		{name: "default prefers Vulkan", preference: auto, want: []platform.RendererPreference{vk}},
		{"OpenGL is the last fallback", auto, map[platform.RendererPreference]error{vk: graphicsStartupError{startupFailure}, dx: graphicsStartupError{startupFailure}}, fallback, nil},
		{"session errors stay visible", auto, map[platform.RendererPreference]error{vk: sessionFailure}, []platform.RendererPreference{vk}, []error{sessionFailure}},
		{"Vulkan override does not fall back", vk, map[platform.RendererPreference]error{vk: graphicsStartupError{startupFailure}}, []platform.RendererPreference{vk}, []error{startupFailure}},
		{name: "OpenGL override skips other renderers", preference: gl, want: []platform.RendererPreference{gl}},
		{"all errors are retained", auto, map[platform.RendererPreference]error{vk: graphicsStartupError{startupFailure}, dx: graphicsStartupError{startupFailure}, gl: graphicsStartupError{sessionFailure}}, fallback, []error{startupFailure, sessionFailure}},
	}
	if platform.DX11Supported {
		tests = append(tests, startupTest{
			name: "DX11 remains the first Windows fallback", preference: auto,
			failures: map[platform.RendererPreference]error{vk: graphicsStartupError{startupFailure}},
			want:     []platform.RendererPreference{vk, dx},
		})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var attempts []platform.RendererPreference
			err := tryClientRenderer(tc.preference, func(api platform.RendererPreference) error {
				attempts = append(attempts, api)
				return tc.failures[api]
			})
			if !slices.Equal(attempts, tc.want) || (err != nil) != (len(tc.wantErrs) > 0) {
				t.Fatalf("attempts %v, error %v; want %v, errors %v", attempts, err, tc.want, tc.wantErrs)
			}
			for _, cause := range tc.wantErrs {
				if !errors.Is(err, cause) {
					t.Fatalf("startup error %v is missing %v", err, cause)
				}
			}
		})
	}
}
