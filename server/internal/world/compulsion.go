package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
	"math"
	"math/rand/v2"
	"time"
)

func (s *Session) activeCompulsion() *ActiveBuff {
	for i := len(s.buffs) - 1; i >= 0; i-- {
		b := &s.buffs[i]
		if b.Effect == typeEffectDebuff && proto.ForcedMovementDetail(b.Detail) && (b.CasterUser != 0 || b.CasterMob != 0) {
			return b
		}
	}
	return nil
}

func (s *Session) compelled() bool { return s.activeCompulsion() != nil }

func (s *Session) publishCompulsion() {
	w := packet.New(packet.Opcode(proto.GXCompulsion))
	b := s.activeCompulsion()
	if b == nil {
		w.U32(0)
		w.U8(0)
	} else {
		id := b.CasterUser
		if id == 0 {
			id = b.CasterMob
		}
		w.U32(id)
		if b.CasterUser == 0 {
			w.U8(1)
		} else {
			w.U8(0)
		}
		if b.Detail != proto.SkillDetailCompulsion {
			w.U8(b.Detail)
			w.F32(b.forcedHeading[0])
			w.F32(b.forcedHeading[1])
		}
	}
	s.send(w.MustFinish(), "0x7F31 forced movement")
}

func (s *Session) compulsionPosition(b *ActiveBuff) (x, z float32, ok bool) {
	if b.CasterUser == 0 {
		m, found := MobByID(s.char.MapID, b.CasterMob)
		return m.PosX, m.PosZ, found && m.CurrentHP != 0
	}
	p := FindPlayerByID(b.CasterUser)
	if p == nil || !p.IsAlive() {
		return 0, 0, false
	}
	source := p.Snapshot()
	return source.PosX, source.PosZ, source.MapID == s.char.MapID
}

func randomForcedHeading() [2]float32 {
	angle := float64(rand.IntN(360)) * math.Pi / 180
	return [2]float32{float32(math.Sin(angle)), float32(math.Cos(angle))}
}

func (s *Session) initForcedHeading(b *ActiveBuff, now time.Time) {
	switch b.Detail {
	case proto.SkillDetailConfusion:
		b.forcedHeading = randomForcedHeading()
		b.nextHeadingAt = now.Add(time.Duration(1000+rand.IntN(4000)) * time.Millisecond)
	case proto.SkillDetailFear:
		x, z, ok := s.compulsionPosition(b)
		dx, dz := s.char.PosX-x, s.char.PosZ-z
		if length := float32(math.Hypot(float64(dx), float64(dz))); ok && length > .0001 {
			b.forcedHeading = [2]float32{dx / length, dz / length}
		} else {
			b.forcedHeading = randomForcedHeading()
		}
	}
}

func (s *Session) tickCompulsion(now time.Time) {
	b := s.activeCompulsion()
	if b == nil || b.Detail != proto.SkillDetailConfusion || now.Before(b.nextHeadingAt) {
		return
	}
	b.priorHeading, b.headingChangedAt = b.forcedHeading, now
	s.initForcedHeading(b, now)
	s.publishCompulsion()
}

func (s *Session) compulsionMoveAllowed(x, z float32) bool {
	b := s.activeCompulsion()
	ch := s.char
	if b == nil || x == ch.PosX && z == ch.PosZ {
		return true
	}
	if b.Detail == proto.SkillDetailCompulsion {
		tx, tz, ok := s.compulsionPosition(b)
		return ok && towardCompulsionSource(ch.PosX, ch.PosZ, x, z, tx, tz)
	}
	dx, dz := x-ch.PosX, z-ch.PosZ
	return alongForcedHeading(b.forcedHeading, dx, dz) ||
		time.Since(b.headingChangedAt) < 300*time.Millisecond && alongForcedHeading(b.priorHeading, dx, dz)
}

func alongForcedHeading(heading [2]float32, dx, dz float32) bool {
	dot := heading[0]*dx + heading[1]*dz
	return dot > 0 && dot*dot >= .25*(dx*dx+dz*dz)
}

func (s *Session) forceCombatTarget(id uint32) {
	if id == 0 {
		return
	}
	s.autoAttack, s.pendingSkill = false, nil
	w := packet.New(packet.Opcode(proto.GXForcedTarget))
	w.U32(id)
	s.send(w.MustFinish(), "0x7F32 forced target change")
}

func towardCompulsionSource(oldX, oldZ, x, z, targetX, targetZ float32) bool {
	dx, dz := x-oldX, z-oldZ
	tx, tz := targetX-oldX, targetZ-oldZ
	distance := tx*tx + tz*tz
	step := dx*dx + dz*dz
	dot := dx*tx + dz*tz
	// Allow collision sliding and a small discrepancy near the stopping point
	// due to the independently sampled positions of a moving caster.
	const slack = .25
	return distance > (proto.CompulsionStopRange-slack)*(proto.CompulsionStopRange-slack) &&
		dot > 0 && dot*dot >= .25*step*distance &&
		step < 2*dot && dot <= distance
}
