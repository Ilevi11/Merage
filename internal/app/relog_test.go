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

func TestRelogSendsLogoutAtOnceAndEscapeCancels(t *testing.T) {
	for _, intent := range []int{ui.MenuCharacters, ui.MenuExit} {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		client, err := netx.Dial(listener.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		a := inputApp()
		a.world = session.NewWorld(client)
		server, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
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
		a.startRelog(intent)
		expect(proto.LogoutPacket())
		if !a.relog.active || a.relog.intent != intent || a.state.Self.Sitting {
			t.Fatalf("logout countdown did not start: %+v", a.relog)
		}
		a.updateRelog(&platform.Input{Keys: []platform.Key{platform.KeyEscape}}, 1024, 768)
		expect(proto.MotionPacket(proto.MotionStandUp))
		if a.relog.active {
			t.Fatal("escape did not cancel the logout")
		}
		a.world.Close()
		server.Close()
		listener.Close()
	}
}
