package world

import (
	"context"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/server/internal/netx"
)

// EP4.5 CWorld::LeaveUser schedules the first in-zone disconnect at now + 10,000 ms.
const disconnectDelay = 10 * time.Second

// holdDisconnected leaves the same character registered and simulated until
// the fixed deadline. Serve still owns the account and performs the usual
// final save after the grace period, or immediately during server shutdown.
func (s *Session) holdDisconnected(ctx context.Context, deadline time.Time) {
	if ctx.Err() != nil || !s.beginDisconnectHold() {
		return
	}
	netx.Abort(s.conn)
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	ticker := time.NewTicker(loopTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tickDisconnected()
		case <-timer.C:
			s.tickDisconnected()
			return
		}
	}
}

func (s *Session) tickDisconnected() {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	s.tick(false)
}

func (s *Session) beginDisconnectHold() bool {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	if s.char == nil || s.player == nil || s.persistenceFailed {
		return false
	}
	s.out.disconnected.Store(true)
	s.logoutAt, s.nextBasicAttackAt = time.Time{}, time.Time{}
	s.autoAttack, s.cast, s.pendingSkill, s.dash = false, nil, nil, nil
	s.cancelMove()
	s.cancelTravelCast()
	s.dismount()
	s.useNpc(0)
	s.endMyShop()
	s.closeMyShopView()
	tradeCancelForDisconnect(s.char.ID, s.logger)
	m := &s.movement
	m.dashUntil, m.motion = time.Time{}, 0
	if m.ladder.Active {
		m.ladder.Mode = mapgeometry.LadderHold
		s.notifyLadder()
	}
	if !s.dead {
		s.player.UpdateMotion(0, m.direction)
		s.sendToViewers(buildCharacterMove(s.char, 0, m.direction), "disconnected character stopped")
	}
	return true
}
