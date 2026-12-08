//go:build windows

package app

import (
	"syscall"
	"unsafe"
)

type openFileNameW struct {
	structSize    uint32
	owner         uintptr
	instance      uintptr
	filter        *uint16
	customFilter  *uint16
	maxCustFilter uint32
	filterIndex   uint32
	file          *uint16
	maxFile       uint32
	fileTitle     *uint16
	maxFileTitle  uint32
	initialDir    *uint16
	title         *uint16
	flags         uint32
	fileOffset    uint16
	fileExtension uint16
	defExt        *uint16
	custData      uintptr
	hook          uintptr
	templateName  *uint16
	reserved      uintptr
	reserved2     uint32
	flagsEx       uint32
}

var procGetOpenFileNameW = syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW")

// pickImageFile shows the Windows open dialog for a PNG or JPEG picture.
func pickImageFile(title string) (string, bool) {
	filter := utf16z("Pictures (*.png;*.jpg;*.jpeg)\x00*.png;*.jpg;*.jpeg\x00All files\x00*.*\x00\x00")
	buf := make([]uint16, 1024)
	t, _ := syscall.UTF16PtrFromString(title)
	ofn := openFileNameW{
		filter:  &filter[0],
		file:    &buf[0],
		maxFile: uint32(len(buf)),
		title:   t,
		flags:   0x00001000 | 0x00000800 | 0x00000008 | 0x00080000, // FILEMUSTEXIST|PATHMUSTEXIST|NOCHANGEDIR|EXPLORER
	}
	ofn.structSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func utf16z(s string) []uint16 {
	out := make([]uint16, 0, len(s)+1)
	for _, r := range s {
		out = append(out, uint16(r))
	}
	return out
}
