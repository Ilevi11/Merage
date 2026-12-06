package platform

import (
	"runtime"
	"strings"
)

// RendererPreference selects which graphics API to initialize at startup.
type RendererPreference uint8

const (
	RendererAuto RendererPreference = iota
	RendererVulkan
	RendererOpenGL
	RendererDX11
)

const DX11Supported = runtime.GOOS == "windows"

func ParseRenderer(value string) (RendererPreference, bool) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "AUTO":
		return RendererAuto, true
	case "VULKAN":
		return RendererVulkan, true
	case "OPENGL":
		return RendererOpenGL, true
	case "DX11", "D3D11":
		if DX11Supported {
			return RendererDX11, true
		}
	}
	return RendererAuto, false
}

func (r RendererPreference) String() string {
	switch r {
	case RendererVulkan:
		return "VULKAN"
	case RendererDX11:
		return "DX11"
	case RendererOpenGL:
		return "OPENGL"
	default:
		return "AUTO"
	}
}

func (r RendererPreference) Label() string {
	switch r {
	case RendererVulkan:
		return "Vulkan 1.3"
	case RendererDX11:
		return "Direct3D 11"
	case RendererOpenGL:
		return "OpenGL 3.3"
	default:
		return "Auto"
	}
}

// RendererChoices returns the API choices available on this platform in startup preference order.
func RendererChoices() []RendererPreference {
	if DX11Supported {
		return []RendererPreference{RendererAuto, RendererVulkan, RendererDX11, RendererOpenGL}
	}
	return []RendererPreference{RendererAuto, RendererVulkan, RendererOpenGL}
}
