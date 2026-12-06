package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/skilltiming"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
	"math"
	"time"
)

// Stinger is a bounded server-authored sweep, never a client speed allowance.
// The selected target is captured once, as in the original result handler.
func (s *Session) beginStinger(def *db.SkillDef, destination [3]float32) bool {
	if def.SkillID != 56 {
		return true
	}
	if s.initPlayerMovement(time.Now()) != nil || s.dead || s.char.CurrentHP == 0 || s.movement.jumping || s.movement.ladder.Active || underwater(s.movement.pos[1]) {
		return false
	}
	from := s.movement.pos
	to := mapgeometry.Position(destination)
	if !validPlayerHeight(to[1]) || math.Abs(float64(to[1]-from[1])) > float64(maxJumpRise)*2 {
		s.sendSkillMessage(def.SkillID, 458)
		return false
	}
	d := proto.SkillDash{Source: s.char.ID, From: [3]float32(from), To: [3]float32(to), Started: mapgeometry.PhysicsSeconds(), Contact: skilltiming.StingerContact(s.char.Race, s.char.Gender)}
	if d.Distance() > proto.MaxSkillDashDistance {
		return false
	}
	s.dash = &d
	s.broadcastNear(buildSkillDash(d), "Stinger trajectory", true)
	return true
}

// tickStinger advances the announced segment for viewers. The client stops
// on its own collision; its next sample is accepted anywhere on the segment.
func (s *Session) tickStinger() bool {
	d := s.dash
	if d == nil {
		return false
	}
	if s.char == nil || s.dead || s.char.CurrentHP == 0 || s.ridingVehicle() {
		s.dash = nil
		return false
	}
	elapsed := mapgeometry.PhysicsSeconds() - d.Started
	next := mapgeometry.Position(d.Position(elapsed))
	old := s.movement.pos
	s.movement.pos = next
	if s.recoverPlayerHeight() {
		return true
	}
	s.movement.budgetAt = time.Now()
	s.movement.credit = 0
	s.commitMovement()
	s.positionDirty = true
	if next != old {
		if s.player != nil && s.player.moveViewCell(next[0], next[2]) {
			s.refreshView()
			s.sendToViewers(buildSkillDash(*d), "Stinger new view cell")
		}
		s.duelCheckMove()
		s.sendToViewers(buildCharacterMove(s.char, 0, s.movement.direction), "Stinger movement")
	}
	if s.cannotAct() || elapsed >= d.Duration() {
		s.dash = nil
		if elapsed < d.Duration() {
			stopped := proto.SkillDash{Source: s.char.ID, From: [3]float32(next), To: [3]float32(next), Started: mapgeometry.PhysicsSeconds(), Contact: 10, Stopped: true}
			s.broadcastNear(buildSkillDash(stopped), "Stinger stopped", true)
		}
		m := &s.movement
		m.dashFrom, m.dashTo, m.dashUntil = mapgeometry.Position(d.From), next, time.Now().Add(2*time.Second)
		m.packetAt = time.Now()
		m.fallPeak = next[1]
		s.sendToViewers(buildCharacterMove(s.char, 0, s.movement.direction), "Stinger complete")
	}
	return true
}

func buildSkillDash(d proto.SkillDash) []byte {
	raw := proto.SkillDashPacket(d)
	w := packet.New(packet.Opcode(proto.GXSkillDash))
	w.Bytes(raw[2:])
	return w.MustFinish()
}
