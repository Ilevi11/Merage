package app

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Leaving the world (GX): the client sends 0x0107 at once and shows a
// countdown notice instead of the native seated window. The server completes
// the logout after 5 seconds. Walking, any action or Escape cancels it: the
// server ends the timer on movement and actions and echoes a stand-up
// (0x0506 = 0), which closes the notice; Escape sends that stand-up itself.
const relogSeconds = 5

type relogState struct {
	active, sent bool
	intent       int
	endsAt       float64
	from         [3]float32
}

func (a *App) startRelog(intent int) {
	if a.world == nil || a.state == nil || a.wv == nil || a.relog.active {
		return
	}
	if err := a.world.Send(proto.LogoutPacket()); err != nil {
		a.backToLoginID(12083)
		return
	}
	a.relog = relogState{active: true, sent: true, intent: intent, endsAt: a.clock + relogSeconds}
	a.relog.from = [3]float32{a.wv.pos[0], a.wv.pos[1], a.wv.pos[2]}
	a.gxMenu.open = false
	a.menuOpen = false
	if a.relogMessage != nil {
		a.relogMessage.Visible = false
	}
}

func (a *App) relogText() string {
	left := min(relogSeconds, max(0, int(math.Ceil(a.relog.endsAt-a.clock))))
	if a.relog.intent == ui.MenuExit {
		return fmt.Sprintf("Leaving the game in %d", left)
	}
	return fmt.Sprintf("Character select in %d", left)
}

func (a *App) cancelRelog() {
	a.relog = relogState{}
	if a.relogMessage != nil {
		a.relogMessage.Visible = false
	}
}

// updateRelog runs every world frame; it reports whether it took the input.
func (a *App) updateRelog(in *platform.Input, w, h int) bool {
	r := &a.relog
	if !r.active || a.state == nil || a.wv == nil {
		return false
	}
	if a.clock >= r.endsAt+10 {
		a.backToLoginID(12082)
		return true
	}
	dx, dz := a.wv.pos[0]-r.from[0], a.wv.pos[2]-r.from[2]
	if dx*dx+dz*dz > .25 {
		a.cancelRelog() // the server cancels on the same movement
		return false
	}
	if in.HasKey(platform.KeyEscape) {
		a.cancelRelog()
		_ = a.world.Send(proto.MotionPacket(proto.MotionStandUp))
		return true
	}
	return false
}

// drawRelogNotice is the GX countdown shown while leaving the world.
func (a *App) drawRelogNotice(sw, sh int) {
	r := &a.relog
	if !r.active || a.state == nil {
		return
	}
	left := max(0, r.endsAt-a.clock)
	frac := float32(left / relogSeconds)
	w, h := 420, 92
	x, y := (sw-w)/2, sh/5
	a.kGlow(x+w/2, y+h/2, w/2+30, withAlpha(mCyan, .10))
	a.kRound(x, y, w, h, 16, withAlpha(mBg, .94))
	a.kBorder(x, y, w, h, 16, withAlpha(mCyan, .55))
	cx, cy := x+48, y+h/2
	a.kCircle(cx, cy, 28, mPanel2)
	a.kRingCircle(cx, cy, 28, withAlpha(mCyan, .35+.5*frac))
	a.kTextC(3, fmt.Sprintf("%d", int(math.Ceil(left))), cx-28, cy-a.kFontH(3)/2, 56, kText)
	a.kText(2, a.relogText(), x+92, y+16, kText)
	a.kText(0, "Move or press Esc to cancel", x+92, y+22+a.kFontH(2), kMuted)
	a.kBar(x+92, y+h-20, w-116, 6, frac, mCyan)
}
