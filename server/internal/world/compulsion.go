package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

func (s *Session) compulsionSource() (uint32, bool) {
	for i := len(s.buffs) - 1; i >= 0; i-- {
		b := &s.buffs[i]
		if b.Effect == typeEffectDebuff && b.Detail == proto.SkillDetailCompulsion {
			if b.CasterUser != 0 {
				return b.CasterUser, false
			}
			if b.CasterMob != 0 {
				return b.CasterMob, true
			}
		}
	}
	return 0, false
}

func (s *Session) compelled() bool {
	id, _ := s.compulsionSource()
	return id != 0
}

func (s *Session) publishCompulsion() {
	id, mob := s.compulsionSource()
	w := packet.New(packet.Opcode(proto.GXCompulsion))
	w.U32(id)
	if mob {
		w.U8(1)
	} else {
		w.U8(0)
	}
	s.send(w.MustFinish(), "0x7F31 forced movement source")
}

func (s *Session) compulsionMoveAllowed(x, z float32) bool {
	id, mob := s.compulsionSource()
	ch := s.char
	if id == 0 || x == ch.PosX && z == ch.PosZ {
		return true
	}
	if mob {
		m, ok := MobByID(ch.MapID, id)
		return ok && m.CurrentHP != 0 && towardCompulsionSource(ch.PosX, ch.PosZ, x, z, m.PosX, m.PosZ)
	}
	p := FindPlayerByID(id)
	if p == nil || !p.IsAlive() {
		return false
	}
	source := p.Snapshot()
	return source.MapID == ch.MapID && towardCompulsionSource(ch.PosX, ch.PosZ, x, z, source.PosX, source.PosZ)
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
