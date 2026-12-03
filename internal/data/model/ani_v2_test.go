package model

import (
	"encoding/binary"
	"math"
	"reflect"
	"testing"
)

func testClip() []byte {
	var b []byte
	u32 := func(v uint32) { b = binary.LittleEndian.AppendUint32(b, v) }
	f32 := func(v float32) { u32(math.Float32bits(v)) }
	u32(0)
	u32(30)
	b = binary.LittleEndian.AppendUint16(b, 1)
	u32(math.MaxUint32) // parent -1
	for i := 0; i < 16; i++ {
		if i%5 == 0 {
			f32(1)
		} else {
			f32(0)
		}
	}
	u32(1)
	u32(0)
	f32(0)
	f32(0)
	f32(0)
	f32(1)
	u32(1)
	u32(0)
	f32(1)
	f32(2)
	f32(3)
	return b
}

func TestParseANIAcceptsEP6Tag(t *testing.T) {
	plain := testClip()
	want, err := ParseANI(plain)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseANI(append([]byte("ANI_V2"), plain...))
	if err != nil {
		t.Fatalf("ANI_V2: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ANI_V2 clip = %+v, want %+v", got, want)
	}
}
