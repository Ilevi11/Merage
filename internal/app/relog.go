package app

import (
	"math"
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Leaving the world follows the native options window (0x4fcd70 cases
// 7/8 and 0x11/0x12): the character sits (0x0506 = 1), and once seated the
// client sends 0x0107 and opens the countdown window with SysMsg 10083
// (character screen) or 10084 (exit). The server completes the logout when
// the countdown ends; standing up or Cancel (0x4f75d0, 0x0506 = 0) aborts
// it. The original counted 10 seconds; GX uses 5.
const relogSeconds = 5

type relogState struct {
	active, sent      bool
	prepared          bool
	dismountRequested bool
	intent            int
	endsAt            float64
}

func (a *App) startRelog(intent int) {
	if a.world == nil || a.state == nil || a.wv == nil || a.relog.active {
		return
	}
	a.relog = relogState{active: true, intent: intent}
	a.prepareRelog()
}

// World only confirms a sit once the character is off the mount.
func (a *App) prepareRelog() {
	self := &a.state.Self
	if !self.Dead {
		if a.vehicle.pending {
			return
		}
		if self.Mounted || self.Vehicle.State == proto.VehicleCasting {
			if a.relog.dismountRequested || a.state.CompulsionSource != 0 {
				a.cancelRelog()
				return
			}
			a.requestVehicle()
			if !a.vehicle.pending {
				a.relog = relogState{}
				return
			}
			a.relog.dismountRequested = true
			return
		}
		if !self.Sitting && !a.wv.sitPending && !a.requestPosture(proto.MotionSitDown) {
			a.relog = relogState{}
			return
		}
	}
	a.relog.prepared = true
}

func (a *App) relogText() string {
	id := 10083
	if a.relog.intent == ui.MenuExit {
		id = 10084
	}
	left := min(relogSeconds, max(0, int(math.Ceil(a.relog.endsAt-a.clock))))
	return a.msg.Format(id, map[string]string{"v": strconv.Itoa(left)})
}

func (a *App) cancelRelog() {
	a.relog = relogState{}
	a.relogMessage.Visible = false
}

// updateRelog runs every world frame; it reports whether it took the input.
func (a *App) updateRelog(in *platform.Input, w, h int) bool {
	r := &a.relog
	if !r.active || a.state == nil || a.wv == nil {
		return false
	}
	if !r.sent && !r.prepared {
		a.prepareRelog()
		if !r.prepared {
			return false
		}
	}
	seated := a.state.Self.Dead || a.state.Self.Sitting && !a.wv.sitPending
	if !r.sent {
		switch {
		case seated:
			if err := a.world.Send(proto.LogoutPacket()); err != nil {
				a.backToLoginID(12083)
				return true
			}
			r.sent, r.endsAt = true, a.clock+relogSeconds
			a.relogMessage.Open(a.relogText(), false)
			a.relogMessage.CancelOnly = true
		case !a.state.Self.Sitting && !a.wv.sitPending:
			a.cancelRelog() // the sit was refused or interrupted
		}
		return false
	}
	if !seated {
		a.cancelRelog() // standing up already cancelled it on the server
		return false
	}
	if a.clock >= r.endsAt+10 {
		a.backToLoginID(12082)
		return true
	}
	a.relogMessage.Text = a.relogText()
	if !a.relogMessage.Contains(in.MouseX, in.MouseY, w, h) && !in.HasKey(platform.KeyEscape) {
		return false
	}
	if a.relogMessage.Update(in, w, h) == ui.MessageCancel {
		a.cancelRelog()
		if a.state.Self.Dead {
			_ = a.world.Send(proto.MotionPacket(proto.MotionStandUp))
		} else {
			a.requestPosture(proto.MotionStandUp)
		}
	}
	return true
}
