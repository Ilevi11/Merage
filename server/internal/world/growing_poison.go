package world

import (
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

const (
	timeDamageDoubling     = 12
	doublingPoisonInterval = 2 * time.Second
)

// Each full interval produces a separate hit. Clamp before shifting again so
// long-lived poisons stay at the damage ceiling without overflowing.
func doublingPoisonDamage(def *db.SkillDef, pulse uint8) [3]int32 {
	base := [3]int32{def.TimeDamageHP, def.TimeDamageSP, def.TimeDamageMP}
	for i, v := range base {
		base[i] = int32(min(int64(uint16(v))<<min(pulse, 15), maxDamage))
	}
	return base
}

func nextDoublingPoisonPulse(def *db.SkillDef, last *time.Time, pulse *uint8, through time.Time) ([3]int32, bool) {
	next := last.Add(doublingPoisonInterval)
	if next.After(through) {
		return [3]int32{}, false
	}
	dmg := doublingPoisonDamage(def, *pulse)
	*last = next
	*pulse = min(*pulse+1, 15)
	return dmg, true
}
