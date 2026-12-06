//go:build integration

package app

import (
	"bufio"
	"bytes"
	"net"
	"os"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
)

func TestCursorTravelAttachesToLaddersAndClearsDestination(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if data == "" {
		t.Skip("requires original map geometry")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	raw, err := arc.ReadFile("world/1.wld")
	if err != nil {
		t.Fatal(err)
	}
	layout, err := world.ParseWLD(raw)
	if err != nil {
		t.Fatal(err)
	}
	physics, err := scene.LoadWorldPhysics(&scene.Assets{Arc: arc}, layout)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name       string
		approach   uint8
		button     string
		horizontal bool
	}{
		{"walking toward the rungs", mapgeometry.LadderUp, "W", true},
		{"click directly above", mapgeometry.LadderUp, "W", false},
		{"click directly below the upper landing", mapgeometry.LadderDown, "S", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			conn, err := netx.Dial(listener.Addr().String(), time.Second)
			if err != nil {
				t.Fatal(err)
			}
			a := inputApp()
			a.world = session.NewWorld(conn)
			defer a.world.Close()
			peer, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer peer.Close()

			v := a.wv
			v.world = physics
			index := -1
			for i, ladder := range physics.PlayerLadders() {
				start, end := ladder.Bottom, ladder.Top
				if tc.approach == mapgeometry.LadderDown {
					start, end = end, start
				}
				normal := render.V3(ladder.Normal)
				pos := render.V3(start).Add(normal.Scale(.72)).Add(render.V3{0, .04, 0})
				facing := normal.Scale(-1)
				if _, _, ok := physics.AttachLadder(pos, facing, i, tc.approach); ok {
					index = i
					v.pos, v.facing = pos, facing
					v.destination = render.V3{pos[0], end[1], pos[2]}
					if tc.horizontal {
						v.destination = v.destination.Sub(normal.Scale(2))
					}
					break
				}
			}
			if index < 0 {
				t.Fatal("original map has no usable fixture ladder")
			}

			v.eye = v.pos.Sub(v.facing.Scale(5)).Add(render.V3{0, 2, 0})
			v.travel, v.travelEffect = true, &scene.Effect{}
			a.stepWorld(&platform.Input{}, 1.0/60, false)
			if !v.ladder.Active || v.ladder.Index != index || v.ladder.Mode != mapgeometry.LadderHold ||
				v.travel || v.destination != (render.V3{}) || v.travelEffect != nil {
				t.Fatalf("ladder did not replace cursor travel: ladder=%+v travel=%t destination=%v", v.ladder, v.travel, v.destination)
			}
			wire := bufio.NewReader(peer)
			if err := peer.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			for _, want := range []proto.Opcode{proto.CharacterMove, proto.GXLadder} {
				got, err := netx.ReadFrame(wire)
				if err != nil || proto.Op(got) != want {
					t.Fatalf("expected %x, got %x (%v)", want, got, err)
				}
				if want == proto.GXLadder && !bytes.Equal(got, proto.LadderPacket(uint16(index), mapgeometry.LadderHold)) {
					t.Fatalf("attachment did not hold the ladder: %x", got)
				}
			}
			before := v.pos[1]
			a.stepWorld(&platform.Input{Down: tc.button}, 1.0/60, false)
			if v.ladder.Mode != tc.approach || v.pos[1] == before || v.travel {
				t.Fatal("manual climb did not take over after boarding")
			}
		})
	}
}
