package world

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// GX progression: the season battle pass, monster mastery (50/100/200...
// kills of one monster), kill streaks, PvP bounties, daily missions and
// achievements with titles. The rules live in internal/gxprog so the client
// draws exactly what the server pays. Every change runs in the character's
// own session; kills credited by other goroutines arrive through the admin
// mailbox. Answers for the client start with "GXP|" and never reach chat.

type gxProgressData struct {
	Season      int                 `json:"season"`
	XP          uint32              `json:"xp"`
	Premium     bool                `json:"premium"`
	FreeTier    int                 `json:"freeTier,omitempty"` // before claims: tiers paid automatically
	PremTier    int                 `json:"premTier,omitempty"`
	ClaimedFree [2]uint64           `json:"claimedFree"`
	ClaimedPrem [2]uint64           `json:"claimedPrem"`
	Mobs        map[uint16]uint32   `json:"mobs"`
	Kills       uint32              `json:"kills"`
	Quests      uint32              `json:"quests"`
	Bosses      uint32              `json:"bosses"`
	PvP         uint32              `json:"pvp"`
	PvPStreak   uint32              `json:"pvpStreak"`
	Dailies     uint32              `json:"dailies"`
	BestStreak  uint32              `json:"bestStreak"`
	FirstBoss   []uint16            `json:"firstBoss"`
	Achieved    uint64              `json:"achieved"`
	Title       int                 `json:"title"`
	Day         int                 `json:"day"`
	Daily       [3]gxprog.DailyKind `json:"daily"`
	DailyHave   [3]uint32           `json:"dailyHave"`
	DailyDone   [3]bool             `json:"dailyDone"`
	DailyBonus  bool                `json:"dailyBonus"`
	Week        int                 `json:"week"`
	WeeklyHave  [3]uint32           `json:"weeklyHave"`
	WeeklyDone  [3]bool             `json:"weeklyDone"`
	WeeklyBonus bool                `json:"weeklyBonus"`
	Rerolled    bool                `json:"rerolled"`
	Pending     []gxprog.Item       `json:"pending"`
	Attend      int                 `json:"attend,omitempty"`     // check-ins done, all cycles
	AttendLast  int                 `json:"attendLast,omitempty"` // day number of the last check-in
	SpinDay     int                 `json:"spinDay,omitempty"`
	SpinLast    int                 `json:"spinLast,omitempty"`
	Journey     int                 `json:"journey,omitempty"`
	Collected   []uint16            `json:"collected,omitempty"`
	ChWeek      int                 `json:"chWeek,omitempty"` // weekly challenge: week, own kills, reward taken
	ChKills     uint32              `json:"chKills,omitempty"`
	ChGot       bool                `json:"chGot,omitempty"`
}

type gxProgressState struct {
	d         gxProgressData
	loaded    bool
	dirty     bool
	savedAt   time.Time
	streak    uint32
	lastKill  time.Time
	wasDead   bool
	syncDue   bool
	syncAt    time.Time
	pendingAt time.Time
	topAt     time.Time
	greeted   bool
	victims   map[string]time.Time
}

const (
	gxProgressSaveEvery = 30 * time.Second
	gxProgressSyncEvery = time.Second
)

func gxDayNumber(t time.Time) int {
	y, m, d := t.Date()
	return int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// gxIsBoss treats the GX Claudian bosses and the long-respawn or one-off
// named monsters as bosses.
func gxIsBoss(def *db.MobDef) bool {
	if def == nil {
		return false
	}
	if _, ok := claudianBosses[def.MobID]; ok {
		return true
	}
	if def.RespawnSeconds >= 3600 && def.Level >= 15 && def.MaxHP >= 20000 {
		return true
	}
	return def.RespawnSeconds == 0 && def.MaxHP >= 1_000_000
}

// loadGXProgress reads the character's progression at world entry.
func (s *Session) loadGXProgress() {
	s.gxp = gxProgressState{}
	if s.char == nil {
		return
	}
	raw, err := db.LoadGXProgress(s.char.ID)
	if err != nil {
		s.log.Printf("GX progress load character_id=%d: %v", s.char.ID, err)
		return
	}
	d := &s.gxp.d
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), d); err != nil {
			s.log.Printf("GX progress decode character_id=%d: %v", s.char.ID, err)
			*d = gxProgressData{}
		}
	}
	if d.Mobs == nil {
		d.Mobs = map[uint16]uint32{}
	}
	// Tiers paid automatically before rewards were claimed stay paid.
	for ; d.FreeTier > 0; d.FreeTier-- {
		gxprog.SetClaimed(&d.ClaimedFree, d.FreeTier)
	}
	for ; d.PremTier > 0; d.PremTier-- {
		gxprog.SetClaimed(&d.ClaimedPrem, d.PremTier)
	}
	s.gxCheckSeason(false)
	s.gxp.loaded = true
	s.gxp.savedAt = time.Now()
	s.gxRollDay(time.Now())
}

func (s *Session) saveGXProgress() {
	if !s.gxp.loaded || !s.gxp.dirty || s.char == nil {
		return
	}
	raw, err := json.Marshal(&s.gxp.d)
	if err != nil {
		return
	}
	if err := db.SaveGXProgress(s.char.ID, string(raw)); err != nil {
		s.log.Printf("GX progress save character_id=%d: %v", s.char.ID, err)
		return
	}
	s.gxp.dirty, s.gxp.savedAt = false, time.Now()
}

// gxCheckSeason restarts the pass when GMs start a new season; mastery,
// statistics, achievements and titles stay.
func (s *Session) gxCheckSeason(announce bool) {
	d := &s.gxp.d
	cfg := gxSeason()
	if d.Season == cfg.Season {
		return
	}
	d.Season, d.XP, d.Premium = cfg.Season, 0, false
	d.ClaimedFree, d.ClaimedPrem = [2]uint64{}, [2]uint64{}
	s.gxp.dirty, s.gxp.syncDue = true, true
	if announce {
		s.sendGXSeason()
		s.gxToast("tier", "A new season has begun", cfg.Name+": your battle pass starts again at tier 0.")
	}
}

// gxRollDay gives the character new daily missions on a new day.
func (s *Session) gxRollDay(now time.Time) {
	d := &s.gxp.d
	day := gxDayNumber(now)
	if week := gxprog.WeekNumber(day); d.Week != week {
		d.Week = week
		d.WeeklyHave, d.WeeklyDone, d.WeeklyBonus = [3]uint32{}, [3]bool{}, false
		s.gxp.dirty, s.gxp.syncDue = true, true
	}
	if d.Day == day && d.Daily[0] != 0 {
		return
	}
	d.Day = day
	d.Daily = gxprog.PickDailies(s.char.ID, day)
	d.DailyHave, d.DailyDone, d.DailyBonus, d.Rerolled = [3]uint32{}, [3]bool{}, false, false
	s.gxp.dirty, s.gxp.syncDue = true, true
}

// tickGXProgress runs every session tick.
func (s *Session) tickGXProgress(now time.Time) {
	g := &s.gxp
	if !g.loaded || s.char == nil {
		return
	}
	if s.dead && !g.wasDead {
		if g.streak >= 10 {
			s.gxToast("warn", "Kill streak lost", fmt.Sprintf("Your streak ended at %d kills.", g.streak))
		}
		g.streak = 0
		if g.d.PvPStreak > 0 {
			g.d.PvPStreak, g.dirty = 0, true
		}
		g.syncDue = true
	}
	g.wasDead = s.dead
	if g.streak > 0 && now.Sub(g.lastKill) > gxprog.StreakWindow*time.Second {
		g.streak, g.syncDue = 0, true
	}
	if gxDayNumber(now) != g.d.Day {
		s.gxRollDay(now)
		s.gxToast("info", "New daily missions", "Three new missions are waiting in the Battle Pass (Y).")
	}
	s.gxCheckSeason(true)
	gxWorldTick(now)
	if len(g.d.Pending) > 0 && now.Sub(g.pendingAt) > time.Minute {
		g.pendingAt = now
		s.gxDeliverPending(false)
	}
	if g.syncDue && now.Sub(g.syncAt) >= gxProgressSyncEvery {
		s.sendGXSnapshot()
	}
	if g.dirty && now.Sub(g.savedAt) >= gxProgressSaveEvery {
		s.saveGXProgress()
	}
}

// ---------------------------------------------------------------- events

// gxMobKill credits one monster kill to this character (killer or party).
func (s *Session) gxMobKill(mobID, level uint16) {
	g := &s.gxp
	if !g.loaded || s.char == nil {
		return
	}
	def := db.MustDefs().Mobs[mobID]
	boss := gxIsBoss(def)
	low := level+gxprog.LowLevelMargin < s.char.Level
	now := time.Now()
	d := &g.d
	d.Kills++
	g.dirty, g.syncDue = true, true
	if wk := gxprog.WeekNumber(gxDayNumber(now)); d.ChWeek != wk {
		d.ChWeek, d.ChKills, d.ChGot = wk, 0, false
	}
	d.ChKills++
	if gxWorldKill(s.char.Name, mobID, boss) && def != nil {
		s.gxGrant(gxprog.WantedReward(def.Level), "WANTED bounty: "+def.Name)
	}

	// Kill streak.
	if g.streak > 0 && now.Sub(g.lastKill) > gxprog.StreakWindow*time.Second {
		g.streak = 0
	}
	g.streak++
	g.lastKill = now
	if g.streak > d.BestStreak {
		d.BestStreak = g.streak
	}
	for i, m := range gxprog.StreakMilestones {
		if g.streak == m {
			s.gxGrant(gxprog.StreakReward(i, s.char.Level), fmt.Sprintf("%d Kill Streak!", m))
			if i >= 2 {
				gxNews(fmt.Sprintf("%s is on a %d kill streak!", s.char.Name, m))
			}
		}
	}
	s.gxDailyAdd(gxprog.DailyStreak, 0, g.streak)

	// Battle pass XP.
	if !low {
		xp := uint32(gxprog.MobXPBase) + uint32(level)/10
		if boss {
			xp += gxprog.BossXP
		}
		s.gxAddXP(xp, true)
	}

	// Monster mastery: 50, 100, 200 ... kills of this monster.
	before := d.Mobs[mobID]
	d.Mobs[mobID] = before + 1
	if after := gxprog.MilestoneIndex(before + 1); after > gxprog.MilestoneIndex(before) {
		name := strconv.Itoa(int(mobID))
		if def != nil && def.Name != "" {
			name = def.Name
		}
		r := gxprog.MasteryReward(after-1, level, low)
		s.gxGrant(r, fmt.Sprintf("%s Mastery: %s kills", name, gxprog.Group(int(gxprog.Milestones[after-1]))))
		s.gxDailyAdd(gxprog.DailyMastery, 1, 0)
	}

	if boss {
		d.Bosses++
		s.gxDailyAdd(gxprog.DailyBoss, 1, 0)
		if !slices.Contains(d.FirstBoss, mobID) {
			d.FirstBoss = append(d.FirstBoss, mobID)
			name := "a boss"
			if def != nil {
				name = def.Name
			}
			s.gxGrant(gxprog.FirstBossReward, "First kill: "+name)
		}
	}
	s.gxDailyAdd(gxprog.DailyKill, 1, 0)
	s.gxDailyAdd(gxprog.DailyKillMany, 1, 0)
	s.gxCheckAchievements()
}

// gxPvPDeath runs on the dead player's session and returns the bounty its
// streak carried.
func (s *Session) gxPvPDeath() uint32 {
	g := &s.gxp
	if !g.loaded {
		return 0
	}
	streak := g.d.PvPStreak
	g.d.PvPStreak, g.dirty, g.syncDue = 0, true, true
	return streak
}

// gxPvPKill credits a player kill; victimStreak pays the bounty on it.
func (s *Session) gxPvPKill(victim string, victimLevel uint16, victimStreak uint32) {
	g := &s.gxp
	if !g.loaded || s.char == nil {
		return
	}
	// No progression for far lower victims or the same victim again within
	// ten minutes: kills between friends or on low alts earn nothing.
	now := time.Now()
	if victimLevel+gxprog.LowLevelMargin < s.char.Level || now.Sub(g.victims[victim]) < 10*time.Minute {
		return
	}
	if g.victims == nil {
		g.victims = map[string]time.Time{}
	}
	g.victims[victim] = now
	d := &g.d
	d.PvP++
	d.PvPStreak++
	g.dirty, g.syncDue = true, true
	s.gxAddXP(gxprog.PvPXP, true)
	s.gxDailyAdd(gxprog.DailyPvP, 1, 0)
	if bounty := gxprog.BountyPoints(victimStreak); bounty > 0 {
		s.gxGrant(gxprog.Reward{Points: bounty}, "Bounty collected: "+victim)
		gxNews(fmt.Sprintf("%s collected the bounty on %s (%d points)!", s.char.Name, victim, bounty))
	}
	if d.PvPStreak >= gxprog.BountyStart && d.PvPStreak%gxprog.BountyStart == 0 {
		gxNews(fmt.Sprintf("WANTED: %s has %d kills in a row. Bounty: %d points!", s.char.Name, d.PvPStreak, gxprog.BountyPoints(d.PvPStreak)))
	}
	s.gxCheckAchievements()
}

// gxAddXP adds battle pass XP (with the streak and peak hour bonuses when
// boosted) and pays every newly reached tier.
func (s *Session) gxAddXP(xp uint32, boosted bool) {
	g := &s.gxp
	if xp == 0 {
		return
	}
	if boosted {
		xp += xp * gxprog.StreakBonus(g.streak) / 100
		if time.Now().Hour() == gxprog.PeakHour {
			xp *= 2
		}
		if gxGoldenNow(time.Now()) {
			xp *= 2
		}
	}
	d := &g.d
	cfg := gxSeason()
	if cfg.Ended(time.Now().Unix()) {
		return
	}
	before := cfg.TierOf(d.XP)
	d.XP = min(d.XP+xp, cfg.MaxXP())
	g.dirty, g.syncDue = true, true
	s.gxDailyAdd(gxprog.DailyPassXP, xp, 0)
	if after := cfg.TierOf(d.XP); after > before {
		s.gxToast("tier", fmt.Sprintf("Tier %d reached!", after), "New battle pass rewards are ready to claim (Y).")
		s.gxCheckAchievements()
	}
}

// gxClaim pays tier t of a track; quiet skips the toast.
func (s *Session) gxClaim(premium bool, t int, quiet bool) bool {
	d := &s.gxp.d
	cfg := gxSeason()
	if t < 1 || t > cfg.TierCount() || t > cfg.TierOf(d.XP) {
		return false
	}
	bits, r, track := &d.ClaimedFree, cfg.Tiers[t-1].Free, "Free"
	if premium {
		if !d.Premium {
			return false
		}
		bits, r, track = &d.ClaimedPrem, cfg.Tiers[t-1].Premium, "Premium"
	}
	if gxprog.Claimed(*bits, t) {
		return false
	}
	gxprog.SetClaimed(bits, t)
	s.gxp.dirty, s.gxp.syncDue = true, true
	why := fmt.Sprintf("Tier %d %s reward", t, track)
	if quiet {
		why = ""
	}
	s.gxGrant(r, why)
	return true
}

// gxDailyAdd advances the day's missions of kind k by add, or raises them to
// at least value.
func (s *Session) gxDailyAdd(k gxprog.DailyKind, add, value uint32) {
	d := &s.gxp.d
	for i, kind := range d.Daily {
		if kind != k || d.DailyDone[i] {
			continue
		}
		def, ok := gxprog.DailyDefOf(k)
		if !ok {
			continue
		}
		d.DailyHave[i] = max(d.DailyHave[i]+add, value)
		if d.DailyHave[i] < def.Target {
			continue
		}
		d.DailyHave[i], d.DailyDone[i] = def.Target, true
		d.Dailies++
		s.gxp.dirty = true
		s.gxGrant(gxprog.DailyReward(s.char.Level), "Daily mission complete: "+def.Name)
		s.gxDailyAdd(gxprog.DailyDailies, 1, 0)
		if d.DailyDone[0] && d.DailyDone[1] && d.DailyDone[2] && !d.DailyBonus {
			d.DailyBonus = true
			s.gxGrant(gxprog.DailyAllReward, "All daily missions complete!")
		}
	}
	for i, def := range gxprog.Weeklies {
		if def.Kind != k || d.WeeklyDone[i] {
			continue
		}
		d.WeeklyHave[i] = max(d.WeeklyHave[i]+add, value)
		s.gxp.dirty = true
		if d.WeeklyHave[i] < def.Target {
			continue
		}
		d.WeeklyHave[i], d.WeeklyDone[i] = def.Target, true
		s.gxGrant(gxprog.WeeklyReward, "Weekly mission complete: "+def.Name)
		if d.WeeklyDone[0] && d.WeeklyDone[1] && d.WeeklyDone[2] && !d.WeeklyBonus {
			d.WeeklyBonus = true
			s.gxGrant(gxprog.WeeklyAllReward, "All weekly missions complete!")
		}
	}
}

func (s *Session) gxSnapshot() gxprog.Snapshot {
	g := &s.gxp
	d := &g.d
	var bestiary, mastered uint32
	for _, n := range d.Mobs {
		if n >= gxprog.Milestones[0] {
			bestiary++
		}
		if n >= 1000 {
			mastered++
		}
	}
	return gxprog.Snapshot{Season: d.Season, XP: d.XP, Premium: d.Premium, ClaimedFree: d.ClaimedFree, ClaimedPrem: d.ClaimedPrem,
		Now: time.Now().Unix(), TZ: gxZoneOffset(), Pending: len(d.Pending), WeeklyBonus: d.WeeklyBonus, Streak: g.streak, BestStreak: d.BestStreak,
		Peak: time.Now().Hour() == gxprog.PeakHour, Title: d.Title, Kills: d.Kills, Bosses: d.Bosses, PvP: d.PvP,
		Dailies: d.Dailies, PvPStreak: d.PvPStreak, Achieved: d.Achieved, Bestiary: bestiary, Mastered: mastered,
		DailyDay: d.Day, Daily: d.Daily, DailyHave: d.DailyHave, DailyDone: d.DailyDone, DailyBonus: d.DailyBonus,
		Week: d.Week, WeeklyHave: d.WeeklyHave, WeeklyDone: d.WeeklyDone, Rerolled: d.Rerolled, Quests: d.Quests,
		Attend: gxAttendCycle(d.Attend, d.AttendLast == gxDayNumber(time.Now())), AttendToday: d.AttendLast == gxDayNumber(time.Now()),
		SpinToday: d.SpinDay == gxDayNumber(time.Now()), SpinLast: d.SpinLast, Journey: d.Journey, Collected: d.Collected}
}

func (s *Session) gxCheckAchievements() {
	d := &s.gxp.d
	snap := s.gxSnapshot()
	tier := gxSeason().TierOf(d.XP)
	for i, a := range gxprog.Achievements {
		bit := uint64(1) << uint(i)
		if d.Achieved&bit != 0 || snap.StatValue(a.Stat, tier) < a.Target {
			continue
		}
		d.Achieved |= bit
		s.gxp.dirty = true
		s.gxToast("ach", "Achievement unlocked: "+a.Name, "New title: "+a.Title)
		s.gxGrant(gxprog.AchievementReward(i), "")
		if i == 3 || i == 6 || i == 9 || i == 11 || i == 15 || i == 20 {
			gxNews(fmt.Sprintf("%s earned the title \"%s\"!", s.char.Name, a.Title))
		}
	}
}

// ---------------------------------------------------------------- rewards

// gxGrant pays a reward and tells the player why.
func (s *Session) gxGrant(r gxprog.Reward, why string) {
	if r.Empty() || s.char == nil {
		return
	}
	if r.Money > 0 {
		s.gxAddMoney(r.Money)
	}
	if r.Points > 0 && s.accountID != 0 {
		if balance, ok, err := db.AddPoints(uint32(s.accountID), int64(r.Points)); err != nil {
			s.log.Printf("GX progress points character_id=%d: %v", s.char.ID, err)
		} else if ok {
			s.points = balance
			s.send(buildAccountPoints(s.points), "0x2601 account points (GX progress)")
		}
	}
	if len(r.Items) > 0 {
		s.gxp.d.Pending = append(s.gxp.d.Pending, r.Items...)
		s.gxp.dirty = true
		s.gxDeliverPending(true)
	}
	text := r.Text(gxItemName)
	if why != "" {
		s.gxToast("reward", why, text)
	}
	s.log.Printf("GX progress reward character_id=%d reason=%q reward=%q", s.char.ID, why, text)
	if r.XP > 0 {
		s.gxAddXP(r.XP, false)
	}
}

func (s *Session) gxAddMoney(n uint32) {
	next := *s.char
	next.Money = uint32(min(uint64(next.Money)+uint64(n), uint64(db.MoneyCap)))
	if next.Money == s.char.Money {
		return
	}
	if err := db.SaveCharacter(&next); err != nil {
		s.log.Printf("GX progress money character_id=%d: %v", s.char.ID, err)
		return
	}
	*s.char = next
	s.syncPlayer()
	s.send(buildSetMoney(next.Money), "GX progress money")
}

// gxDeliverPending gives the waiting reward items that fit; the rest wait
// for free bag space.
func (s *Session) gxDeliverPending(quiet bool) {
	d := &s.gxp.d
	if len(d.Pending) == 0 || s.char == nil || tradeFor(s.char.ID) != nil {
		return
	}
	var left []gxprog.Item
	for _, it := range d.Pending {
		def := db.MustDefs().Item(it.Type, it.ID)
		if def == nil {
			// Not in this server's catalog: pay its worth in gold instead.
			s.gxAddMoney(uint32(max(it.Count, 1)) * 20000)
			continue
		}
		sim, changed, added, err := planGMGrant(s.items, def, max(it.Count, 1))
		if err == nil {
			err = db.ApplyGMItemGrant(s.char.ID, changed, added)
		}
		if err != nil {
			left = append(left, it)
			continue
		}
		s.items = sim
		for i := range changed {
			s.send(buildAddItem(&changed[i]), "GX progress item stack")
		}
		for i := range added {
			s.send(buildAddItem(&added[i]), "GX progress item")
		}
	}
	if s.player != nil {
		s.player.UpdateItems(s.items)
	}
	if len(left) != len(d.Pending) {
		s.gxp.dirty = true
	}
	d.Pending = left
	if len(left) > 0 && !quiet {
		s.gxToast("warn", "Inventory full", fmt.Sprintf("%d reward items are waiting for free bag space.", len(left)))
	} else if len(left) > 0 {
		s.gxToast("warn", "Inventory full", "Your rewards are kept safe and arrive as soon as you free a bag slot.")
	}
}

// ---------------------------------------------------------------- client wire

// gxToast shows a notification card: kind is reward, tier, ach, info or warn.
func (s *Session) gxToast(kind, title, body string) {
	s.gmReply("GXP|toast|" + kind + "~" + gxaField(title) + "~" + gxaField(body))
}

// gxItemName names a reward item from the server catalog.
func gxItemName(it gxprog.Item) string {
	if def := db.MustDefs().Item(it.Type, it.ID); def != nil && def.Name != "" {
		return def.Name
	}
	return it.Name
}

// gxNews tells every player in the world about a big moment.
func gxNews(text string) {
	text = gxaField(text)
	for _, p := range AllPlayers() {
		p.queueAdmin(func(t *Session) { t.gmReply("GXP|toast|news~World~" + text) })
	}
}

func (s *Session) sendGXSnapshot() {
	if !s.gxp.loaded {
		return
	}
	s.gxp.syncDue, s.gxp.syncAt = false, time.Now()
	s.gmReply("GXP|s|" + s.gxSnapshot().Encode())
}

func (s *Session) sendGXBestiary() {
	d := &s.gxp.d
	ids := make([]int, 0, len(d.Mobs))
	for id := range d.Mobs {
		ids = append(ids, int(id))
	}
	slices.Sort(ids)
	var b strings.Builder
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(';')
		}
		b.WriteString(strconv.Itoa(id))
		b.WriteByte('~')
		b.WriteString(strconv.FormatUint(uint64(d.Mobs[uint16(id)]), 10))
		if b.Len() > 50000 {
			break
		}
	}
	s.gmReply("GXP|m|" + b.String())
}

// handleGXPCommand serves the GX client's progression window ("/gxp ...").
func (s *Session) handleGXPCommand(text string) bool {
	f := strings.Fields(text)
	if len(f) == 0 || !strings.EqualFold(f[0], "/gxp") {
		return false
	}
	if s.char == nil || !s.gxp.loaded {
		return true
	}
	arg := ""
	if len(f) > 1 {
		arg = strings.ToLower(f[1])
	}
	if s.gxEventCommand(append([]string{f[0], arg}, f[2:]...)) {
		return true
	}
	switch arg {
	case "", "sync":
		s.sendGXSnapshot()
	case "mobs":
		s.sendGXBestiary()
	case "premium":
		d := &s.gxp.d
		cfg := gxSeason()
		if d.Premium {
			s.gxToast("info", "Premium Pass", "Your premium pass is already active.")
			break
		}
		if s.accountID == 0 || cfg.Ended(time.Now().Unix()) {
			break
		}
		balance, ok, err := db.AddPoints(uint32(s.accountID), -int64(cfg.PremiumCost))
		if err != nil {
			s.log.Printf("GX progress premium character_id=%d: %v", s.char.ID, err)
			break
		}
		if !ok {
			s.gxToast("warn", "Not enough points", fmt.Sprintf("The premium pass costs %s points.", gxprog.Group(int(cfg.PremiumCost))))
			break
		}
		s.points = balance
		s.send(buildAccountPoints(s.points), "0x2601 account points (GX premium pass)")
		d.Premium = true
		s.gxp.dirty, s.gxp.syncDue = true, true
		s.log.Printf("GX progress premium pass character_id=%d", s.char.ID)
		s.gxToast("tier", "Premium Pass unlocked!", "Claim the premium rewards of every tier you have reached.")
		s.saveGXProgress()
	case "title":
		n := 0
		if len(f) > 2 {
			n, _ = strconv.Atoi(f[2])
		}
		d := &s.gxp.d
		if n < 0 || n > len(gxprog.Achievements) || n > 0 && d.Achieved&(uint64(1)<<uint(n-1)) == 0 {
			s.gxToast("warn", "Title locked", "Complete its achievement to unlock this title.")
			break
		}
		d.Title = n
		s.gxp.dirty, s.gxp.syncDue = true, true
		if n == 0 {
			s.gxToast("info", "Title removed", "No title is shown over your name.")
		} else {
			s.gxToast("ach", "Title equipped", gxprog.TitleName(n))
		}
		if s.player != nil {
			s.player.gxTitle.Store(int32(n))
		}
		s.gxBroadcastTitle()
	case "top":
		cat := 0
		if len(f) > 2 {
			cat, _ = strconv.Atoi(f[2])
		}
		if cat < 0 || cat > len(gxRankKeys) || time.Since(s.gxp.topAt) < 2*time.Second {
			break
		}
		s.gxp.topAt = time.Now()
		s.saveGXProgress() // the board shows this character's latest numbers
		var rows []db.GXRankEntry
		var err error
		if cat == len(gxRankKeys) {
			rows, err = db.GXGuildLeaderboard(20) // the guild board follows the player boards
		} else {
			rows, err = db.GXLeaderboard(gxRankKeys[cat], 20)
		}
		if err != nil {
			s.log.Printf("GX progress leaderboard: %v", err)
			break
		}
		var b strings.Builder
		for i, r := range rows {
			if i > 0 {
				b.WriteByte(';')
			}
			fmt.Fprintf(&b, "%s~%d~%d~%d~%d", gxaField(r.Name), r.Level, r.Job, r.Family, r.Value)
		}
		s.gmReply(fmt.Sprintf("GXP|top|%d|%s", cat, b.String()))
	case "reroll":
		i := -1
		if len(f) > 2 {
			i, _ = strconv.Atoi(f[2])
		}
		d := &s.gxp.d
		if i < 0 || i > 2 || d.DailyDone[i] || d.Rerolled {
			s.gxToast("warn", "Swap unavailable", "You can swap one unfinished mission per day.")
			break
		}
		cost := gxprog.RerollCost(s.char.Level)
		if s.char.Money < cost {
			s.gxToast("warn", "Not enough gold", fmt.Sprintf("Swapping a mission costs %s gold.", gxprog.Group(int(cost))))
			break
		}
		next := *s.char
		next.Money -= cost
		if err := db.SaveCharacter(&next); err != nil {
			s.log.Printf("GX progress reroll character_id=%d: %v", s.char.ID, err)
			break
		}
		*s.char = next
		s.syncPlayer()
		s.send(buildSetMoney(next.Money), "GX progress reroll money")
		d.Daily[i] = gxprog.RerollKind(d.Daily, i, s.char.ID, d.Day)
		d.DailyHave[i], d.Rerolled = 0, true
		s.gxp.dirty, s.gxp.syncDue = true, true
		if def, ok := gxprog.DailyDefOf(d.Daily[i]); ok {
			s.gxToast("info", "New mission", def.Name)
		}
	case "attend":
		d := &s.gxp.d
		today := gxDayNumber(time.Now())
		if d.AttendLast == today {
			s.gxToast("warn", "Already checked in", "Come back tomorrow for the next gift.")
			s.sendGXSnapshot()
			break
		}
		d.Attend++
		d.AttendLast = today
		s.gxp.dirty = true
		day := (d.Attend-1)%gxprog.AttendDays + 1
		s.gxGrant(gxprog.AttendReward(day), "")
		s.gxToast("reward", fmt.Sprintf("Day %d check-in", day), gxprog.AttendReward(day).Text(gxItemName))
		if day%7 == 0 {
			gxNews(fmt.Sprintf("%s collected the day %d check-in gift!", s.char.Name, day))
		}
		s.sendGXSnapshot()
	case "deliver":
		s.gxDeliverPending(false)
		s.gxp.syncDue = true
	case "claim":
		// claim f|p <tier>
		if len(f) < 4 {
			break
		}
		t, _ := strconv.Atoi(f[3])
		if !s.gxClaim(strings.EqualFold(f[2], "p"), t, false) {
			s.gxToast("warn", "Cannot claim", "Reach the tier first; premium rewards need the premium pass.")
		}
		s.sendGXSnapshot()
	case "claimall":
		n := 0
		tier := gxSeason().TierOf(s.gxp.d.XP)
		for t := 1; t <= tier; t++ {
			if s.gxClaim(false, t, true) {
				n++
			}
			if s.gxClaim(true, t, true) {
				n++
			}
		}
		if n > 0 {
			s.gxToast("reward", fmt.Sprintf("Claimed %d rewards", n), "Gold, points and items were added to your character.")
		}
		s.sendGXSnapshot()
	case "season":
		s.sendGXSeason()
	case "addxp":
		// GM testing aid: /gxp addxp <n> adds pass XP to the GM's own character.
		if !s.isAdmin || len(f) < 3 {
			break
		}
		if n, err := strconv.Atoi(f[2]); err == nil && n > 0 {
			s.gxAddXP(uint32(min(n, 1_000_000)), false)
			s.sendGXSnapshot()
		}
	}
	return true
}

// gxCreditKill credits a monster kill to the killer and the party members
// that shared its reward, each in its own session.
func gxCreditKill(killer *ConnectedPlayer, rewards []killReward, mobID, level uint16) {
	seen := make(map[*ConnectedPlayer]bool, len(rewards)+1)
	credit := func(p *ConnectedPlayer) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		p.queueAdmin(func(t *Session) { t.gxMobKill(mobID, level) })
	}
	credit(killer)
	for _, r := range rewards {
		credit(r.member)
	}
	if killer != nil {
		if def := db.MustDefs().Mobs[mobID]; gxIsBoss(def) {
			gxNews(fmt.Sprintf("%s has slain the boss %s!", killer.CharacterName, def.Name))
		}
	}
}

// gxMapEntered shares titles with the players of the map just entered.
func (s *Session) gxMapEntered() {
	if s.player == nil || s.char == nil || !s.gxp.loaded {
		return
	}
	s.player.gxTitle.Store(int32(s.gxp.d.Title))
	var b strings.Builder
	for _, p := range PlayersOnMap(s.char.MapID) {
		if n := p.gxTitle.Load(); n > 0 && p != s.player {
			if b.Len() > 0 {
				b.WriteByte(';')
			}
			fmt.Fprintf(&b, "%d~%d", p.CharacterID, n)
		}
	}
	s.gmReply("GXP|tl|" + b.String())
	s.sendGXSeason()
	if s.gxp.d.Title > 0 {
		s.gxBroadcastTitle()
	}
	s.sendGXSnapshot()
	if !s.gxp.greeted {
		s.gxp.greeted = true
		left := 0
		for _, done := range s.gxp.d.DailyDone {
			if !done {
				left++
			}
		}
		if s.gxp.d.AttendLast != gxDayNumber(time.Now()) {
			s.gxToast("reward", "Daily check-in ready", "Press Esc and open Check-in to collect today's gift.")
		} else if left > 0 {
			s.gxToast("info", "Welcome back!", fmt.Sprintf("%d daily missions are waiting. Battle Pass: Y  •  Journal: J", left))
		}
	}
}

// gxBroadcastTitle tells the players of this map about this title.
func (s *Session) gxBroadcastTitle() {
	if s.player == nil || s.char == nil {
		return
	}
	msg := fmt.Sprintf("GXP|t|%d~%d", s.char.ID, s.gxp.d.Title)
	for _, p := range PlayersOnMap(s.char.MapID) {
		if p == s.player {
			s.gmReply(msg)
			continue
		}
		p.queueAdmin(func(t *Session) { t.gmReply(msg) })
	}
}

// gxRankKeys are the leaderboard categories of "/gxp top N".
var gxRankKeys = []string{"xp", "kills", "pvp", "bestStreak"}

// gxMasteryDamage adds the monster mastery damage bonus (+2% per milestone
// reached against this monster).
func (s *Session) gxMasteryDamage(mobID uint16, damage int32) int32 {
	if !s.gxp.loaded || damage <= 0 {
		return damage
	}
	if bonus := gxprog.MasteryDamage(s.gxp.d.Mobs[mobID]) + gxprog.CollectionBonus(s.gxp.d.Collected); bonus > 0 {
		return damage + damage*bonus/100
	}
	return damage
}

// gxQuestDone credits a completed quest.
func (s *Session) gxQuestDone() {
	if !s.gxp.loaded || s.char == nil {
		return
	}
	s.gxp.d.Quests++
	s.gxp.dirty, s.gxp.syncDue = true, true
	s.gxAddXP(gxprog.QuestXP, false)
	s.gxDailyAdd(gxprog.DailyQuest, 1, 0)
	s.gxCheckAchievements()
}

func gxZoneOffset() int {
	_, off := time.Now().Zone()
	return off
}

// gxAttendCycle is the number of days already checked in this 28-day cycle.
// A finished cycle stays full until the next check-in starts a new one.
func gxAttendCycle(total int, today bool) int {
	if total <= 0 {
		return 0
	}
	n := (total-1)%gxprog.AttendDays + 1
	if n == gxprog.AttendDays && !today {
		return 0 // the next check-in opens a fresh calendar
	}
	return n
}
