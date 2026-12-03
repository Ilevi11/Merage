package model

import (
	"encoding/binary"
	"testing"
)

func TestParseMLX(t *testing.T) {
	b := []byte("MLX2")
	u32 := func(v uint32) { b = binary.LittleEndian.AppendUint32(b, v) }
	str := func(s string) { u32(uint32(len(s) + 1)); b = append(append(b, s...), 0) }
	u32(1) // records
	u32(7) // id
	for p, show := range []uint32{1, 0, 0, 1} {
		u32(show)
		if p == 0 {
			b = append(b, 0)
		}
		str("t.dds")
		str("m.3DC")
	}
	u32(1)
	m, err := ParseMLX(b)
	if err != nil {
		t.Fatal(err)
	}
	r := m.Records[0]
	if len(m.Records) != 1 || r.ID != 7 || !r.Parts[0].Show || r.Parts[1].Show || !r.Parts[3].Show || !r.KeepHead || r.Parts[0].Mesh != "m.3DC" {
		t.Fatalf("record = %+v", r)
	}
	if _, err := ParseMLX(append(b, 0)); err == nil {
		t.Fatal("trailing byte accepted")
	}
}
