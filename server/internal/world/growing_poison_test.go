package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestDoublingPoisonSequenceAndCap(t *testing.T) {
	def := &db.SkillDef{TimeDamageHP: 160, TimeDamageSP: 2}
	start := time.Unix(1000, 0)
	last := start
	var pulse uint8
	if _, ok := nextDoublingPoisonPulse(def, &last, &pulse, start.Add(time.Second)); ok {
		t.Fatal("a partial interval should not produce a pulse")
	}
	want := []int32{160, 320, 640, 1280, 2560, 5120, 10240, 20480, 40960, 81920} // GX: no 30000 ceiling
	for i, hp := range want {
		at := start.Add(time.Duration(i+1) * doublingPoisonInterval)
		dmg, ok := nextDoublingPoisonPulse(def, &last, &pulse, at)
		if !ok || dmg != ([3]int32{hp, 2 << i, 0}) {
			t.Fatalf("pulse %d = %v (due %t)", i+1, dmg, ok)
		}
		if _, ok := nextDoublingPoisonPulse(def, &last, &pulse, at); ok {
			t.Fatal("same interval produced two hits")
		}
	}
}

func TestDeadlyPoisonShotMobCatchupAndExpiry(t *testing.T) {
	s, _ := lapisSession(t)
	defs := loadEP5CatalogFixture(t)
	id, _ := lapisMob(t, s, defs)
	def := defs.Skill(354, 3)
	if def == nil || def.TimeDamageType != timeDamageDoubling || def.KeepSeconds != 15 {
		t.Fatalf("unexpected poison definition: %+v", def)
	}
	ApplyMobEffect(s.char.MapID, id, s.char.ID, def)
	before, _ := MobByID(s.char.MapID, id)
	start := before.Effects[0].prevTick
	out := tickMobEffects(start.Add(16 * time.Second))
	var hits []int32
	for _, o := range out {
		if o.Mob.ID == id && o.Damaged {
			hits = append(hits, o.Damage[0])
		}
	}
	// The synthetic mob has 10,000 HP and dies to the sixth pulse.
	if len(hits) != 6 || hits[0] != 160 || hits[5] != 5120 {
		t.Fatalf("unexpected due hits: %v", hits)
	}
}

func TestDeadlyPoisonShotPlayerReapplyRestartsSequence(t *testing.T) {
	s, _ := lapisSession(t)
	defs := loadEP5CatalogFixture(t)
	def := defs.Skill(354, 1)
	before := s.char.CurrentHP
	buff, ok := s.addEffect(def, 0, 991354)
	if !ok {
		t.Fatal("poison was rejected")
	}
	s.processBuffsAt(buff.prevTick.Add(4 * time.Second))
	if s.char.CurrentHP != before-120 {
		t.Fatalf("first two pulses dealt %d, want 40 + 80", before-s.char.CurrentHP)
	}
	refreshed, ok := s.addEffect(def, 0, 991354)
	if !ok {
		t.Fatal("same rank could not refresh poison")
	}
	s.processBuffsAt(refreshed.prevTick.Add(2 * time.Second))
	if s.char.CurrentHP != before-160 {
		t.Fatalf("refresh should start at 40 damage, damage so far = %d", before-s.char.CurrentHP)
	}
}
