package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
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
