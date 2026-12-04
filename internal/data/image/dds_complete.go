package image

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"slices"
)

const ddsHeaderSize = 128

// CompleteDDSLevels bakes the same chain the model loader previously created.
// It keeps the original encoding and all declared, readable level bytes.
func CompleteDDSLevels(raw []byte) ([]byte, error) {
	src, err := DecodeDDS(raw)
	if err != nil {
		return nil, err
	}
	if len(src.Levels) == bits.Len(uint(max(src.W, src.H))) {
		return raw, nil
	}
	u32 := func(offset int) uint32 { return binary.LittleEndian.Uint32(raw[offset:]) }
	if u32(4) != 124 || u32(76) != 32 || u32(112) != 0 || u32(24) > 1 {
		return nil, fmt.Errorf("%w: expected a legacy 2D DDS header", ErrFormat)
	}
	expected, err := CompleteMipChain(Texture{DDS: src})
	if err != nil {
		return nil, err
	}
	levels := expected.DDS.Levels
	authoredEnd, fullEnd := ddsHeaderSize, ddsHeaderSize
	for i, level := range levels {
		size := len(level)
		if src.Format == FormatRGBA {
			size = size / 4 * int(u32(88)/8)
		}
		if i < len(src.Levels) {
			authoredEnd += size
		}
		fullEnd += size
	}
	if len(raw) != authoredEnd && len(raw) != fullEnd {
		return nil, fmt.Errorf("%w: unexpected data after the decoded DDS levels", ErrFormat)
	}
	// A few legacy files store a full tail without declaring it. The old
	// loader ignored those levels, so regenerate the visible chain from the
	// declared prefix rather than making the hidden levels visible.
	out := make([]byte, authoredEnd, fullEnd)
	copy(out, raw[:authoredEnd])
	binary.LittleEndian.PutUint32(out[8:], u32(8)|0x20000) // DDSD_MIPMAPCOUNT
	binary.LittleEndian.PutUint32(out[28:], uint32(len(levels)))
	binary.LittleEndian.PutUint32(out[108:], u32(108)|0x400008) // DDSCAPS_MIPMAP | DDSCAPS_COMPLEX
	for _, level := range levels[len(src.Levels):] {
		if src.Format == FormatRGBA {
			level = packDDSLevel(level, int(u32(88)/8), [4]uint32{u32(92), u32(96), u32(100), u32(104)})
		}
		out = append(out, level...)
	}
	actual, err := DecodeDDS(out)
	if err != nil {
		return nil, err
	}
	if actual.Format != src.Format || !slices.EqualFunc(actual.Levels, levels, bytes.Equal) {
		return nil, fmt.Errorf("%w: completed DDS does not match the runtime mip chain", ErrFormat)
	}
	return out, nil
}

func packDDSLevel(pixels []byte, stride int, masks [4]uint32) []byte {
	out := make([]byte, len(pixels)/4*stride)
	var shift, width [4]uint
	for i, mask := range masks {
		shift[i], width[i] = shiftOf(mask)
	}
	for i := range len(pixels) / 4 {
		var packed uint32
		for c, mask := range masks {
			maximum := (uint64(1) << width[c]) - 1
			value := (uint64(pixels[i*4+c])*maximum + 127) / 255
			packed |= (uint32(value) << shift[c]) & mask
		}
		for b := range stride {
			out[i*stride+b] = byte(packed >> (8 * b))
		}
	}
	return out
}
