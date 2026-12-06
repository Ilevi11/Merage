package app

import (
	"bufio"
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestRelogClosesOnOwnStandUpEcho(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.state.Self.Dead = true
	a.relog = relogState{active: true, sent: true, intent: ui.MenuExit}
	a.relogMessage = &ui.Message{Visible: true}

	for _, id := range []uint32{2, 1} {
		w := proto.NewWriter(proto.CharacterMotion)
		w.U32(id)
		w.U8(proto.MotionStandUp)
		frame := w.Bytes()
		if _, err := a.state.Apply(frame); err != nil {
			t.Fatal(err)
		}
		a.confirmedAnimation(frame)
		want := id != a.state.SelfID
		if a.relog.active != want || a.relogMessage.Visible != want || a.Quit {
			t.Fatalf("stand-up for %d: relog=%+v visible=%v quit=%v", id, a.relog, a.relogMessage.Visible, a.Quit)
		}
	}
}

func TestRelogDismountsBeforeRequestingPosture(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mount  uint8
		intent int
	}{
		{"driver changes character", proto.VehicleDriver, ui.MenuCharacters},
		{"passenger exits", proto.VehiclePassenger, ui.MenuExit},
		{"mount cast is cancelled", proto.VehicleCasting, ui.MenuCharacters},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			client, err := netx.Dial(listener.Addr().String(), time.Second)
			if err != nil {
				t.Fatal(err)
			}
			a := inputApp()
			a.world = session.NewWorld(client)
			defer a.world.Close()
			server, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			if err := server.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			reader := bufio.NewReader(server)
			expect := func(want []byte) {
				t.Helper()
				got, err := netx.ReadFrame(reader)
				if err != nil || !bytes.Equal(got, want) {
					t.Fatalf("world packet = %x (%v), want %x", got, err, want)
				}
			}

			a.state.SelfID = 1
			a.state.Self.Vehicle = proto.VehicleState{ID: 1, State: tc.mount}
			a.state.Self.Mounted = tc.mount >= proto.VehicleDriver
			a.relogMessage, _ = ui.NewMessage(inputTextures{})
			a.startRelog(tc.intent)
			expect(proto.UseVehiclePacket())
			a.updateRelog(&platform.Input{}, 1024, 768)
			if a.wv.sitPending || a.relog.sent || a.relogMessage.Visible {
				t.Fatal("relog requested posture before vehicle confirmation")
			}

			a.applyWorldPacket(proto.VehicleStatePacket(proto.VehicleState{ID: 1, State: proto.VehicleOff}))
			a.updateRelog(&platform.Input{}, 1024, 768)
			expect(proto.StopAttackPacket())
			expect(proto.MotionPacket(proto.MotionSitDown))
			if !a.wv.sitPending || a.relog.sent {
				t.Fatal("relog did not wait for the sit confirmation")
			}

			motion := func(kind uint8) {
				w := proto.NewWriter(proto.CharacterMotion)
				w.U32(1)
				w.U8(kind)
				a.applyWorldPacket(w.Bytes())
			}
			motion(proto.MotionSitDown)
			a.updateRelog(&platform.Input{}, 1024, 768)
			expect(proto.LogoutPacket())
			if !a.relog.sent || a.relog.intent != tc.intent || !a.relogMessage.Visible {
				t.Fatal("normal logout countdown did not start")
			}

			a.updateRelog(&platform.Input{Keys: []platform.Key{platform.KeyEscape}}, 1024, 768)
			expect(proto.MotionPacket(proto.MotionStandUp))
			motion(proto.MotionStandUp)
			if a.relog.active || a.relogMessage.Visible || a.wv.sitPending || a.state.Self.Sitting {
				t.Fatal("cancelling relog left posture or logout pending")
			}
		})
	}
}
