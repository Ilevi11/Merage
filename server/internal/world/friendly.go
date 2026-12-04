package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/skillrange"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// Heals and buffs on users follow CUser::ChkTargetUser 0x0044e140,
// CUser::SkillHeal / SkillBuff and their Party / NParty variants, HealUser
// 0x00450670 and BuffUser: TargetType 3 (and 7) is one chosen user, who
// must be friendly (CUser::IsTeamUsable 0x0044bf30: the caster, or alive,
// same country or a WarType P map), 4 and 5 the caster's party members on
// the map within the skill's ApplyRange (a raid only its group), and GX's
// TargetType 8 the whole raid within range. A single target answers 0x0511 (result, caster, target,
// skill, level, HP/SP/MP healed) to the view; a party skill announces
// 0x0511 result 4 and sends each member's 0x0513.

const (
	targetTypeOther    = 3
	targetTypeParty    = 4
	targetTypeNParty   = 5
	targetTypeOtherAlt = 7

	detailHeal          = 41
	detailCure          = 42
	detailSacrificeHeal = 43 // Sacrifice: transfers the caster's maximum pool to the target
	skillResultPty      = 4
)

// pendingFriendly is a heal, cure or buff to apply in a target's session.
type pendingFriendly struct {
	Source       uint32
	Op           packet.Opcode
	SkillID      uint16
	Level        uint8
	HP, MP, SP   uint32
	Cure, IsBuff bool
}

func (p *ConnectedPlayer) QueueFriendly(f pendingFriendly) {
	p.mailMu.Lock()
	if len(p.friendly) >= maxPendingCombat {
		p.mailMu.Unlock()
		p.mailboxOverflow()
		return
	}
	p.friendly = append(p.friendly, f)
	p.mailMu.Unlock()
}

func (p *ConnectedPlayer) TakeFriendly() []pendingFriendly {
	p.mailMu.Lock()
	defer p.mailMu.Unlock()
	f := p.friendly
	p.friendly = nil
	return f
}

// teamUsable is IsTeamUsable (guild duels not yet).
func (s *Session) teamUsable(p *ConnectedPlayer) bool {
	if p == nil {
		return false
	}
	if p == s.player {
		return true
	}
	if p.immune.Load() || !s.player.canSee(p) {
		return false
	}
	if (s.player != nil && inActiveDuel(s.player)) || inActiveDuel(p) {
		return false // nobody in a fighting duel is team-usable
	}
	if s.player != nil && !guildDuelSide(s.player, p) {
		return false // a guild duel's sides only help themselves
	}
	if z, ok := mapConfig.Zones[realMap(s.char.MapID)]; ok && z.WarType == "P" {
		return true
	}
	return p.Faction() == s.faction
}

// friendlyTargets resolves the users a heal or buff reaches; ok false is
// ChkTargetUser's refusal (0x0511 result 11).
func (s *Session) friendlyTargets(def *db.SkillDef, target uint32, completed ...bool) ([]*ConnectedPlayer, bool, bool) {
	me := s.player
	target = s.friendlySkillRecipient(def, target)
	if def.TypeEffect == typeEffectBuff && def.TypeDetail == detailMassAmbush {
		out := []*ConnectedPlayer{me}
		center := skillrange.Position{s.char.PosX, s.char.PosY, s.char.PosZ}
		for _, p := range PlayersNear(s.char.MapID, center[0], center[2], float32(def.ApplyRange)) {
			if p == me || !p.IsAlive() || !s.teamUsable(p) {
				continue
			}
			c := p.Snapshot()
			if s.skillAreaContains(center, skillrange.Position{c.PosX, c.PosY, c.PosZ}, float32(def.ApplyRange)) {
				out = append(out, p)
			}
		}
		return out, true, true
	}
	switch def.TargetType {
	case targetTypeOther, targetTypeOtherAlt:
		if target == 0 || target == s.char.ID {
			return []*ConnectedPlayer{me}, false, true
		}
		p := FindPlayerByID(target)
		if p == nil || p.MapID() != s.char.MapID || !p.IsAlive() || !s.teamUsable(p) {
			return nil, false, false
		}
		if !s.userSkillReach(p, def, len(completed) > 0 && completed[0]) {
			return nil, false, false
		}
		return []*ConnectedPlayer{p}, false, true
	case targetTypeParty, targetTypeNParty, proto.SkillTargetRaid:
		partyMu.Lock()
		pt := partyOf(me)
		var members []*ConnectedPlayer
		if pt != nil {
			group := -1
			if pt.isRaid() && def.TargetType != proto.SkillTargetRaid {
				for i, m := range pt.members {
					if m == me && i < len(pt.slots) {
						group = int(pt.slots[i]) / raidGroupSize
					}
				}
			}
			for i, m := range pt.members {
				if group >= 0 && (i >= len(pt.slots) || int(pt.slots[i])/raidGroupSize != group) {
					continue
				}
				members = append(members, m)
			}
		}
		partyMu.Unlock()
		if len(members) == 0 {
			return []*ConnectedPlayer{me}, true, true
		}
		center := skillrange.Position{s.char.PosX, s.char.PosY, s.char.PosZ}
		radius := float32(def.ApplyRange)
		var out []*ConnectedPlayer
		for _, m := range members {
			if m != me && (m.MapID() != s.char.MapID || !m.IsAlive() || !s.teamUsable(m)) {
				continue
			}
			c := m.Snapshot()
			var inRange bool
			if def.TargetType == targetTypeNParty {
				inRange = s.skillAreaContains(center, skillrange.Position{c.PosX, c.PosY, c.PosZ}, radius)
			} else {
				// EnableApplyRange measures X/Z once, for every effect using this scope.
				inRange = DistanceXZ(center[0], center[2], c.PosX, c.PosZ) <= radius
			}
			if inRange {
				out = append(out, m)
			}
		}
		return out, true, true
	}
	return []*ConnectedPlayer{me}, false, true
}

// friendlySkill casts a heal (TypeEffect 2) or buff (4) on its targets.
func (s *Session) friendlySkill(k db.CharacterSkill, def *db.SkillDef, target uint32, stats CharacterStats, completed ...bool) {
	ch := s.char
	targets, party, ok := s.friendlyTargets(def, target, completed...)
	if !ok {
		s.sendFriendlySkillFailure(k, def, target)
		return
	}
	s.startCooldown(k, def, len(completed) > 0 && completed[0])
	sp, mp := s.skillCosts(def, &stats)
	s.spendDelta(mp, sp)
	s.persist()
	s.send(buildSkillUsedSpMp(sp, mp), "0x050C skill used sp/mp")
	heal := pendingFriendly{SkillID: k.SkillID, Level: k.Level, IsBuff: def.TypeEffect == typeEffectBuff}
	if !heal.IsBuff {
		switch def.TypeDetail {
		case detailCure:
			heal.Cure = true
		case detailSacrificeHeal:
			// Sacrifice: the caster pays its whole SP (and MP) pool as the cost and
			// the target recovers the caster's maximum SP (level 1), SP and MP
			// (level 2) or HP (level 3). The data has no heal values for it.
			switch def.SkillLevel {
			case 1:
				heal.SP = stats.MaxSP
			case 2:
				heal.SP, heal.MP = stats.MaxSP, stats.MaxMP
			default:
				heal.HP = stats.MaxHP
			}
		default:
			// HealUser: a non-zero HealHP adds twice the caster's WIS.
			if def.HealHP > 0 {
				heal.HP = uint32(def.HealHP)
				if !def.MobSkill {
					heal.HP = satAdd(heal.HP, satMul(stats.Wis, 2))
				}
			}
			heal.MP, heal.SP = uint32(max(def.HealMP, 0)), uint32(max(def.HealSP, 0))
		}
	}
	if party {
		s.broadcastNear(buildSkillUseResult(packet.SkillUseNoTarget, skillResultPty, ch.ID, 0, k.SkillID, k.Level, 0, 0, 0),
			"0x0511 party skill", true)
	}
	for _, p := range targets {
		op := packet.SkillUseNoTarget
		if party {
			op = packet.SkillPartyMember
		}
		heal.Source, heal.Op = ch.ID, op
		if p == s.player {
			s.applyFriendly(heal)
		} else {
			p.QueueFriendly(heal)
		}
	}
	if def.TypeEffect == typeEffectBuff && def.TypeDetail == detailTaunt {
		s.tauntMobs(def, &stats)
	}
	s.log.Printf("GX Server World friendly skill skill_id=%d level=%d targets=%d party=%v", k.SkillID, k.Level, len(targets), party)
}

// applyFriendly is HealUser / BuffUser on this user.
func (s *Session) applyFriendly(f pendingFriendly) {
	if s.char == nil || s.dead || (s.invulnerable() && f.Source != s.char.ID) {
		return
	}
	var hp, mp, sp uint32
	switch {
	case f.IsBuff:
		if def := db.MustDefs().EffectSkill(f.SkillID, f.Level); def != nil {
			if _, ok := s.addEffect(def, 0, f.Source); !ok && formOf(def) != proto.FormNone {
				return
			}
		}
	case f.Cure:
		s.removeEffects(func(b *ActiveBuff) bool { return b.Effect == typeEffectDebuff }, "cure")
	default:
		hp, mp, sp = s.healDelta(f.HP, f.MP, f.SP)
		s.persist()
		st := s.stats()
		s.send(buildCurrentHitpoints(&st), "0x0521 healed")
	}
	if f.Source != 0 {
		frame := buildSkillUseResult(f.Op, skillResultNormal, f.Source, s.char.ID, f.SkillID, f.Level, uint16(min(hp, 65535)), uint16(min(sp, 65535)), uint16(min(mp, 65535)))
		sendNear(s.char.MapID, s.char.PosX, s.char.PosZ, BroadcastRadius, frame, "applied skill on user")
	}
}

func (s *Session) tickFriendly() {
	if s.player == nil {
		return
	}
	for _, f := range s.player.TakeFriendly() {
		s.applyFriendly(f)
	}
}

// cancelBuff is 0x0511 with 0xFF: CUser::RemApplySkill of an own buff.
func (s *Session) cancelBuff(skillID uint32) {
	s.removeEffects(func(b *ActiveBuff) bool {
		return uint32(b.SkillID) == skillID && b.Effect == typeEffectBuff && !isRemoteWarehouse(b)
	}, "cancelled by the user")
}

// A selected enemy is a combat selection, not a recipient for single-target help.
// Stale/missing allies and allies out of range remain errors.
func (s *Session) friendlySkillRecipient(def *db.SkillDef, target uint32) uint32 {
	if def.TypeEffect != typeEffectHeal && def.TypeEffect != typeEffectBuff || def.TargetType != targetTypeOther && def.TargetType != targetTypeOtherAlt || target == 0 || target == s.char.ID {
		return target
	}
	if _, ok := MobByID(s.char.MapID, target); ok {
		return s.char.ID
	}
	if p := FindPlayerByID(target); p != nil && p.MapID() == s.char.MapID && !s.teamUsable(p) {
		return s.char.ID
	}
	return target
}

func (s *Session) sendFriendlySkillFailure(k db.CharacterSkill, def *db.SkillDef, target uint32) {
	if p := FindPlayerByID(target); p != nil && p.MapID() == s.char.MapID && p.IsAlive() && s.teamUsable(p) {
		s.sendUserSkillRangeFailure(k, p)
		return
	}
	s.send(buildSkillUseResult(packet.SkillUseNoTarget, skillResultNotTarget, s.char.ID, 0, k.SkillID, k.Level, 0, 0, 0), "friendly skill target refused")
}

// isRemoteWarehouse marks Warehouse Call (ability 39): it cannot be cancelled
// by hand, so a stray right click never drops the remote warehouse.
func isRemoteWarehouse(b *ActiveBuff) bool {
	d := db.MustDefs().EffectSkill(b.SkillID, b.SkillLevel)
	return d != nil && (d.AbilityType[0] == 39 || d.AbilityType[1] == 39 || d.AbilityType[2] == 39)
}
