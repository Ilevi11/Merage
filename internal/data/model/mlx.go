package model

import "fmt"

// MLX is the EP6 costume table ("MLX2"): each record replaces the upper,
// lower, foot and hand parts of one body with its own mesh and texture.
type MLX struct {
	Records []MLXRecord
}

// MLXRecord is one costume. Parts are upper, lower, foot and hand; a part
// whose Show flag is clear is hidden while the costume is worn (one-piece
// costumes carry the whole body in the upper mesh). KeepHead keeps the
// helmet; otherwise the hair is shown.
type MLXRecord struct {
	ID       uint32
	Parts    [4]MLXPart
	KeepHead bool
}

type MLXPart struct {
	Show          bool
	Texture, Mesh string
}

func ParseMLX(b []byte) (*MLX, error) {
	c := &cursor{b: b}
	if sig := string(c.take(4)); sig != "MLX2" {
		return nil, fmt.Errorf("model: bad MLX signature %q", sig)
	}
	n := c.count(13)
	m := &MLX{Records: make([]MLXRecord, 0, n)}
	for i := 0; i < n && c.err == nil; i++ {
		r := MLXRecord{ID: c.u32()}
		for p := range r.Parts {
			r.Parts[p].Show = c.u32() != 0
			if p == 0 {
				c.u8() // reserved byte after the first part's flag
			}
			r.Parts[p].Texture, r.Parts[p].Mesh = c.str(), c.str()
		}
		r.KeepHead = c.u32() != 0
		m.Records = append(m.Records, r)
	}
	if c.err == nil && c.off != len(b) {
		return nil, fmt.Errorf("model: %d trailing MLX bytes", len(b)-c.off)
	}
	return m, c.err
}
