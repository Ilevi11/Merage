package image

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

func TestCompleteDDSLevelsRetainsTheAuthoredPayloadAndMatchesRuntime(t *testing.T) {
	for _, fourCC := range []string{"DXT3", ""} {
		t.Run(fourCC, func(t *testing.T) {
			for _, includeHiddenTail := range []bool{false, true} {
				header := make([]byte, 128)
				copy(header, "DDS ")
				for offset, value := range map[int]uint32{4: 124, 12: 8, 16: 8, 28: 1, 76: 32, 108: 0x1000} {
					binary.LittleEndian.PutUint32(header[offset:], value)
				}
				var base, tail int
				if fourCC != "" {
					binary.LittleEndian.PutUint32(header[80:], 4)
					copy(header[84:], fourCC)
					base, tail = 64, 48
				} else {
					for offset, value := range map[int]uint32{80: 0x41, 88: 32, 92: 0xff0000, 96: 0xff00, 100: 0xff, 104: 0xff000000} {
						binary.LittleEndian.PutUint32(header[offset:], value)
					}
					base, tail = 256, 84
				}
				raw := append(header, make([]byte, base)...)
				for i := range base {
					raw[128+i] = byte(i * 23)
				}
				if includeHiddenTail {
					raw = append(raw, bytes.Repeat([]byte{0x55}, tail)...)
				}
				src, err := DecodeDDS(raw)
				if err != nil {
					t.Fatal(err)
				}
				expected, err := CompleteMipChain(Texture{DDS: src})
				if err != nil {
					t.Fatal(err)
				}
				out, err := CompleteDDSLevels(raw)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(out[128:128+base], raw[128:128+base]) {
					t.Fatal("authored bytes changed")
				}
				decoded, err := DecodeDDS(out)
				if err != nil || !slices.EqualFunc(decoded.Levels, expected.DDS.Levels, bytes.Equal) {
					t.Fatalf("serialized chain does not match the runtime chain: %v", err)
				}
				if again, err := CompleteDDSLevels(out); err != nil || !bytes.Equal(out, again) {
					t.Fatalf("the second pass modified a complete file: %v", err)
				}
			}
		})
	}
}
