// Package gxprog holds the GX progression rules shared by the server and the
// client: the season battle pass, monster mastery (kill N of one monster),
// kill streaks, daily and weekly missions and achievements with their
// titles. The server applies them; the client only draws them, so both
// always agree. The battle pass content itself is a SeasonConfig that GMs
// edit from the admin panel.
package gxprog

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const (
	MaxTiers = 100

	// Battle pass XP sources.
	MobXPBase      = 2
	BossXP         = 150
	FirstBossXP    = 300
	PvPXP          = 40
	DailyXP        = 250
	AchievementXP  = 100
	QuestXP        = 60
	LowLevelMargin = 20 // monsters this far below the character give no XP or items

	// Kill streak: kills chained within StreakWindow seconds, broken by death.
	StreakWindow = 90
	// PeakHour is the server hour (0..23) with double battle pass XP.
	PeakHour = 21
)

// Item is one reward item. The server checks it exists before granting it.
type Item struct {
	Type  uint8  `json:"t"`
	ID    uint8  `json:"id"`
	Count int    `json:"n"`
	Name  string `json:"-"`
}

var (
	MiniSunStone    = Item{100, 108, 1, "Mini Sun EXP Stone"}
	SmallSunStone   = Item{100, 109, 1, "Small Sun EXP Stone"}
	SunStone        = Item{100, 135, 1, "Sun EXP Stone"}
	EtainPotion     = Item{100, 1, 3, "Etain Potion"}
	HealthRemedy    = Item{100, 2, 3, "Health Remedy"}
	GreatHealing    = Item{25, 21, 20, "Great Healing Potion"}
	LuckyBag        = Item{44, 187, 1, "Lucky Bag"}
	BigLuckyBag     = Item{44, 188, 1, "Big Lucky Bag"}
	LapisPocket     = Item{100, 68, 1, "Mysterious Lapis Pocket"}
	NormalPocket    = Item{100, 78, 1, "Item Pocket"}
	HardPocket      = Item{100, 79, 1, "Hard Item Pocket"}
	UltimatePocket  = Item{100, 80, 1, "Ultimate Item Pocket"}
	LinkHammer1     = Item{100, 195, 1, "Linking Hammer Lv1"}
	LinkHammer3     = Item{100, 197, 1, "Linking Hammer Lv3"}
	LinkHammer5     = Item{100, 199, 1, "Linking Hammer Lv5"}
	TeleportStone   = Item{100, 65, 1, "Teleportation Stone"}
	MysteriousCharm = Item{100, 113, 1, "Mysterious Charm"}
	DragonCharm     = Item{100, 72, 1, "Blue Dragon Charm"}
	TigerCharm      = Item{100, 73, 1, "White Tiger Charm"}
	PhoenixCharm    = Item{100, 74, 1, "Red Phoenix Charm"}
	VictoryFirework = Item{100, 115, 5, "Victory Firecracker"}
	StatReset       = Item{100, 48, 1, "Stat Reset Stone"}
)

// Reward is what one step pays out.
type Reward struct {
	Money  uint32 `json:"g,omitempty"`
	Points uint32 `json:"p,omitempty"` // cash points
	XP     uint32 `json:"x,omitempty"` // battle pass XP
	Items  []Item `json:"i,omitempty"`
}

func (r Reward) Empty() bool { return r.Money == 0 && r.Points == 0 && r.XP == 0 && len(r.Items) == 0 }

// Text is a short summary such as "5,000 Gold • 20 Points • Lucky Bag". name
// resolves item names (nil uses the built-in names).
func (r Reward) Text(name func(Item) string) string {
	var parts []string
	if r.Money > 0 {
		parts = append(parts, Group(int(r.Money))+" Gold")
	}
	if r.Points > 0 {
		parts = append(parts, Group(int(r.Points))+" Points")
	}
	for _, it := range r.Items {
		n := it.Name
		if name != nil {
			n = name(it)
		}
		if n == "" {
			n = fmt.Sprintf("Item %d-%d", it.Type, it.ID)
		}
		if it.Count > 1 {
			n = fmt.Sprintf("%s x%d", n, it.Count)
		}
		parts = append(parts, n)
	}
	if r.XP > 0 {
		parts = append(parts, Group(int(r.XP))+" Pass XP")
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " • ")
}

// Group formats 12345 as "12,345".
func Group(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && r != '-' && s[i-1] != '-' && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---------------------------------------------------------------- season

// PassTier is one battle pass tier: a free and a premium reward.
type PassTier struct {
	Free    Reward `json:"f"`
	Premium Reward `json:"p"`
}

// SeasonConfig is the battle pass content GMs edit from the admin panel.
type SeasonConfig struct {
	Season      int        `json:"season"`
	Name        string     `json:"name"`
	Subtitle    string     `json:"sub"`
	EndsAt      int64      `json:"ends"` // unix seconds; 0 never ends
	TierXP      uint32     `json:"tierXP"`
	PremiumCost uint32     `json:"price"`
	Banner      string     `json:"banner"` // file under data/interface/gx/season
	Tiers       []PassTier `json:"tiers"`
}

// DefaultSeason is the built-in first season.
func DefaultSeason() SeasonConfig {
	c := SeasonConfig{Season: 1, Name: "Claudian Awakening", Subtitle: "Season 1  •  Rise through 50 tiers of rewards",
		TierXP: 1000, PremiumCost: 1500}
	for t := 1; t <= 50; t++ {
		c.Tiers = append(c.Tiers, PassTier{Free: defaultFree(t), Premium: defaultPremium(t)})
	}
	return c
}

// Normalize keeps a configuration within the limits the game supports.
func (c *SeasonConfig) Normalize() {
	c.Season = max(c.Season, 1)
	c.TierXP = min(max(c.TierXP, 100), 1_000_000)
	c.PremiumCost = min(c.PremiumCost, 1_000_000)
	if len(c.Tiers) > MaxTiers {
		c.Tiers = c.Tiers[:MaxTiers]
	}
	if len(c.Tiers) == 0 {
		c.Tiers = []PassTier{{}}
	}
	c.Name = clip(c.Name, 48)
	c.Subtitle = clip(c.Subtitle, 96)
	for i := range c.Tiers {
		for _, r := range []*Reward{&c.Tiers[i].Free, &c.Tiers[i].Premium} {
			if len(r.Items) > 4 {
				r.Items = r.Items[:4]
			}
			for j := range r.Items {
				r.Items[j].Count = min(max(r.Items[j].Count, 1), 255)
			}
		}
	}
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// TierCount is the number of tiers in the season.
func (c SeasonConfig) TierCount() int { return len(c.Tiers) }

// MaxXP is the pass XP that reaches the last tier.
func (c SeasonConfig) MaxXP() uint32 { return c.TierXP * uint32(len(c.Tiers)) }

// TierOf converts total pass XP to the reached tier (0..TierCount).
func (c SeasonConfig) TierOf(xp uint32) int {
	if c.TierXP == 0 {
		return 0
	}
	return min(int(xp/c.TierXP), len(c.Tiers))
}

// Ended reports whether the season is over at unix time now.
func (c SeasonConfig) Ended(now int64) bool { return c.EndsAt > 0 && now >= c.EndsAt }

func (c SeasonConfig) Encode() string {
	b, _ := json.Marshal(c)
	return string(b)
}

func DecodeSeason(s string) (SeasonConfig, bool) {
	var c SeasonConfig
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return SeasonConfig{}, false
	}
	c.Normalize()
	return c, true
}

func defaultFree(t int) Reward {
	r := Reward{Money: uint32(3000 * t)}
	switch {
	case t == 50:
		r.Points = 500
		r.Items = []Item{BigLuckyBag, SunStone}
	case t%10 == 0:
		r.Points = uint32(10 * t)
		r.Items = []Item{LuckyBag}
	case t%5 == 0:
		if t < 25 {
			r.Items = []Item{MiniSunStone}
		} else {
			r.Items = []Item{SmallSunStone}
		}
	case t%5 == 2:
		r.Items = []Item{GreatHealing}
	case t%5 == 4:
		r.Items = []Item{HealthRemedy}
	}
	return r
}

var premiumCycle = []Item{EtainPotion, MiniSunStone, TeleportStone, MysteriousCharm, SmallSunStone, VictoryFirework, LinkHammer1, LuckyBag}

func defaultPremium(t int) Reward {
	r := Reward{Points: 15, Money: uint32(2000 * t)}
	switch t {
	case 10:
		r.Items = []Item{LinkHammer1, LuckyBag, DragonCharm}
	case 20:
		r.Items = []Item{LapisPocket, TigerCharm}
	case 30:
		r.Items = []Item{HardPocket, PhoenixCharm, LinkHammer3}
	case 40:
		r.Items = []Item{LinkHammer5, BigLuckyBag}
	case 50:
		r.Points = 1000
		r.Items = []Item{UltimatePocket, LapisPocket, SunStone}
	default:
		if t%2 == 0 {
			r.Items = []Item{premiumCycle[(t/2)%len(premiumCycle)]}
		}
	}
	return r
}

// ParseItems reads "type:id:count,type:id:count" ("-" or "" is none).
func ParseItems(s string) ([]Item, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return nil, true
	}
	var out []Item
	for _, part := range strings.Split(s, ",") {
		f := strings.Split(part, ":")
		if len(f) < 2 || len(f) > 3 {
			return nil, false
		}
		t, e1 := strconv.Atoi(f[0])
		id, e2 := strconv.Atoi(f[1])
		n := 1
		var e3 error
		if len(f) == 3 {
			n, e3 = strconv.Atoi(f[2])
		}
		if e1 != nil || e2 != nil || e3 != nil || t < 1 || t > 255 || id < 0 || id > 255 || n < 1 || n > 255 {
			return nil, false
		}
		out = append(out, Item{Type: uint8(t), ID: uint8(id), Count: n})
	}
	if len(out) > 4 {
		return nil, false
	}
	return out, true
}

// FormatItems is the inverse of ParseItems.
func FormatItems(items []Item) string {
	if len(items) == 0 {
		return "-"
	}
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = fmt.Sprintf("%d:%d:%d", it.Type, it.ID, max(it.Count, 1))
	}
	return strings.Join(parts, ",")
}

// ---------------------------------------------------------------- monster mastery

// Milestones are the per-monster kill counts that pay a reward, each better
// than the one before.
var Milestones = []uint32{50, 100, 200, 500, 1000, 2500, 5000}

// MilestoneIndex returns how many milestones a kill count has reached.
func MilestoneIndex(kills uint32) int {
	n := 0
	for _, m := range Milestones {
		if kills >= m {
			n++
		}
	}
	return n
}

// NextMilestone returns the next kill count to reach, or 0 when all are done.
func NextMilestone(kills uint32) uint32 {
	for _, m := range Milestones {
		if kills < m {
			return m
		}
	}
	return 0
}

// MasteryDamage is the extra damage, in percent, a character deals to a
// monster it has mastered: +2% for every milestone reached, up to +14%.
func MasteryDamage(kills uint32) int32 { return int32(2 * MilestoneIndex(kills)) }

// MasteryReward is milestone i (0-based) of a monster of the given level.
// Only gold is paid when the monster is far below the character (lowLevel).
func MasteryReward(i int, mobLevel uint16, lowLevel bool) Reward {
	k := uint32(i + 1)
	r := Reward{Money: (uint32(mobLevel) + 10) * 150 * k * k}
	if lowLevel {
		return r
	}
	r.XP = 40 * k
	switch i {
	case 1:
		r.Items = []Item{MiniSunStone}
	case 2:
		r.Items = []Item{SmallSunStone, GreatHealing}
	case 3:
		r.Points, r.Items = 20, []Item{SunStone}
	case 4:
		r.Points, r.Items = 50, []Item{LuckyBag, LinkHammer1}
	case 5:
		r.Points, r.Items = 100, []Item{LapisPocket, HardPocket}
	case 6:
		r.Points, r.Items = 250, []Item{BigLuckyBag, UltimatePocket}
	}
	return r
}

// ---------------------------------------------------------------- streaks and bosses

// StreakMilestones announce a kill streak and pay a bonus.
var StreakMilestones = []uint32{50, 100, 250, 500, 1000}

func StreakReward(i int, level uint16) Reward {
	k := uint32(i + 1)
	r := Reward{Money: uint32(level+10) * 300 * k, XP: 50 * k}
	if i >= 2 {
		r.Points = 10 * k
	}
	return r
}

// StreakBonus is the battle pass XP multiplier, in percent, for a streak:
// +5% for every 20 kills, up to +50%.
func StreakBonus(streak uint32) uint32 { return min(streak/20, 10) * 5 }

// FirstBossReward pays the first time a character kills each boss.
var FirstBossReward = Reward{Points: 50, XP: FirstBossXP, Items: []Item{LuckyBag}}

// BountyStart is the PvP kill streak that puts a bounty on a player.
const BountyStart = 5

// BountyPoints is what killing a player with the given PvP streak pays.
func BountyPoints(streak uint32) uint32 {
	if streak < BountyStart {
		return 0
	}
	return min(10*streak, 300)
}

// ---------------------------------------------------------------- missions

type DailyKind uint8

const (
	DailyKill DailyKind = iota + 1
	DailyKillMany
	DailyBoss
	DailyPvP
	DailyStreak
	DailyMastery
	DailyPassXP
	DailyDailies // weekly only: finish daily missions
	DailyQuest
)

type DailyDef struct {
	Kind   DailyKind
	Target uint32
	Name   string
}

var Dailies = []DailyDef{
	{DailyKill, 150, "Slay 150 monsters"},
	{DailyKillMany, 400, "Slay 400 monsters"},
	{DailyBoss, 1, "Defeat a boss"},
	{DailyPvP, 3, "Defeat 3 enemy players"},
	{DailyStreak, 75, "Reach a 75 kill streak"},
	{DailyMastery, 1, "Reach a monster mastery milestone"},
	{DailyPassXP, 1500, "Earn 1,500 Pass XP"},
	{DailyQuest, 3, "Complete 3 quests"},
}

func DailyDefOf(k DailyKind) (DailyDef, bool) {
	for _, d := range Dailies {
		if d.Kind == k {
			return d, true
		}
	}
	return DailyDef{}, false
}

// PickDailies chooses the three missions of a character for a day number.
func PickDailies(charID uint32, day int) [3]DailyKind {
	seed := uint64(charID)*2654435761 + uint64(day)*40503 + 977
	var out [3]DailyKind
	used := map[int]bool{}
	for i := 0; i < 3; i++ {
		for {
			seed = seed*6364136223846793005 + 1442695040888963407
			j := int((seed >> 33) % uint64(len(Dailies)))
			if !used[j] {
				used[j] = true
				out[i] = Dailies[j].Kind
				break
			}
		}
	}
	return out
}

// RerollCost is the gold to swap one unfinished daily mission (once a day).
func RerollCost(level uint16) uint32 { return uint32(level)*1000 + 10000 }

// RerollKind picks a replacement for slot i that is not among the day's
// missions.
func RerollKind(cur [3]DailyKind, i int, charID uint32, day int) DailyKind {
	seed := uint64(charID)*7919 + uint64(day)*104729 + uint64(i)*31
	for n := 0; n < 64; n++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		k := Dailies[(seed>>33)%uint64(len(Dailies))].Kind
		if k != cur[0] && k != cur[1] && k != cur[2] {
			return k
		}
	}
	return cur[i]
}

// DailyReward pays one finished daily mission.
func DailyReward(level uint16) Reward {
	return Reward{Money: uint32(level)*400 + 5000, XP: DailyXP}
}

// DailyAllReward is the bonus for finishing all three missions of a day.
var DailyAllReward = Reward{Points: 30, Items: []Item{MiniSunStone}}

// Weeklies are the three missions of every week, the same for everyone.
var Weeklies = [3]DailyDef{
	{DailyKill, 2500, "Slay 2,500 monsters"},
	{DailyBoss, 5, "Defeat 5 bosses"},
	{DailyDailies, 10, "Complete 10 daily missions"},
}

// WeeklyReward pays one finished weekly mission.
var WeeklyReward = Reward{Points: 60, XP: 1000, Items: []Item{LuckyBag}}

// WeeklyAllReward is the bonus for finishing the three weekly missions.
var WeeklyAllReward = Reward{Points: 100, Items: []Item{BigLuckyBag, SmallSunStone}}

// WeekNumber returns the week (Monday to Sunday) of a day number.
func WeekNumber(day int) int { return (day + 3) / 7 }

// ---------------------------------------------------------------- achievements

type Stat uint8

const (
	StatKills Stat = iota
	StatBosses
	StatPvP
	StatBestStreak
	StatDailies
	StatTier
	StatBestiary // monsters with at least the first mastery milestone
	StatMastered // monsters with 1,000 kills or more
	StatQuests
)

// StatNames label the statistics.
var StatNames = map[Stat]string{StatKills: "Hunting", StatBosses: "Bosses", StatPvP: "PvP", StatBestStreak: "Streaks",
	StatDailies: "Missions", StatTier: "Season", StatBestiary: "Bestiary", StatMastered: "Bestiary", StatQuests: "Quests"}

type Achievement struct {
	Name, Desc, Title string
	Stat              Stat
	Target            uint32
	Points            uint32
}

// Achievements unlock in order of their index; title N is Achievements[N-1].
var Achievements = []Achievement{
	{"Hunter", "Slay 100 monsters", "the Hunter", StatKills, 100, 10},
	{"Monster Slayer", "Slay 1,000 monsters", "Monster Slayer", StatKills, 1000, 30},
	{"Exterminator", "Slay 10,000 monsters", "the Exterminator", StatKills, 10000, 100},
	{"Legend of the Hunt", "Slay 50,000 monsters", "Legend of the Hunt", StatKills, 50000, 300},
	{"Boss Breaker", "Defeat your first boss", "Boss Breaker", StatBosses, 1, 20},
	{"Titan Bane", "Defeat 25 bosses", "Titan Bane", StatBosses, 25, 80},
	{"Lord of Bosses", "Defeat 100 bosses", "Lord of Bosses", StatBosses, 100, 200},
	{"Warrior", "Defeat 10 enemy players", "the Warrior", StatPvP, 10, 20},
	{"Warlord", "Defeat 100 enemy players", "Warlord", StatPvP, 100, 80},
	{"Conqueror", "Defeat 1,000 enemy players", "the Conqueror", StatPvP, 1000, 300},
	{"Unstoppable", "Reach a 100 kill streak", "the Unstoppable", StatBestStreak, 100, 30},
	{"Hurricane", "Reach a 500 kill streak", "the Hurricane", StatBestStreak, 500, 150},
	{"Dedicated", "Complete 7 daily missions", "the Dedicated", StatDailies, 7, 20},
	{"Devoted", "Complete 30 daily missions", "the Devoted", StatDailies, 30, 80},
	{"Season Star", "Reach battle pass tier 25", "Season Star", StatTier, 25, 50},
	{"Season Champion", "Reach battle pass tier 50", "Season Champion", StatTier, 50, 200},
	{"Scholar of Beasts", "Reach the first milestone on 25 monsters", "Scholar of Beasts", StatBestiary, 25, 100},
	{"Beast Expert", "Slay 1,000 of a single monster", "Beast Expert", StatMastered, 1, 100},
	{"Adventurer", "Complete 25 quests", "the Adventurer", StatQuests, 25, 40},
	{"Wayfarer", "Complete 150 quests", "the Wayfarer", StatQuests, 150, 150},
	{"Beastmaster", "Slay 1,000 of 10 different monsters", "Beastmaster", StatMastered, 10, 300},
	{"Living Legend", "Complete 100 daily missions", "Living Legend", StatDailies, 100, 250},
}

func AchievementReward(i int) Reward {
	return Reward{Points: Achievements[i].Points, XP: AchievementXP}
}

// TitleName returns the title text for a title number (0: none).
func TitleName(title int) string {
	if title < 1 || title > len(Achievements) {
		return ""
	}
	return Achievements[title-1].Title
}

// ---------------------------------------------------------------- wire

// Snapshot is the "GXP|s|" record (JSON) the server sends and the client reads.
type Snapshot struct {
	Season      int          `json:"season"`
	XP          uint32       `json:"xp"`
	Premium     bool         `json:"premium"`
	ClaimedFree [2]uint64    `json:"cf"`
	ClaimedPrem [2]uint64    `json:"cp"`
	Streak      uint32       `json:"streak"`
	BestStreak  uint32       `json:"best"`
	Peak        bool         `json:"peak"`
	Title       int          `json:"title"`
	Kills       uint32       `json:"kills"`
	Bosses      uint32       `json:"bosses"`
	PvP         uint32       `json:"pvp"`
	Dailies     uint32       `json:"dailies"`
	Quests      uint32       `json:"quests"`
	PvPStreak   uint32       `json:"pvpStreak"`
	Achieved    uint64       `json:"ach"`
	Bestiary    uint32       `json:"bestiary"`
	Mastered    uint32       `json:"mastered"`
	DailyDay    int          `json:"day"`
	Daily       [3]DailyKind `json:"daily"`
	DailyHave   [3]uint32    `json:"dailyHave"`
	DailyDone   [3]bool      `json:"dailyDone"`
	DailyBonus  bool         `json:"dailyBonus"`
	Week        int          `json:"week"`
	WeeklyHave  [3]uint32    `json:"weeklyHave"`
	WeeklyDone  [3]bool      `json:"weeklyDone"`
	WeeklyBonus bool         `json:"weeklyBonus"`
	Rerolled    bool         `json:"rerolled"`
	Now         int64        `json:"now"` // server unix time, for countdowns
	TZ          int          `json:"tz"`  // server time zone offset in seconds
	Pending     int          `json:"pending"`
	Attend      int          `json:"attend,omitempty"`      // check-ins in the current 28-day cycle
	AttendToday bool         `json:"attendToday,omitempty"` // today's check-in is done
	SpinToday   bool         `json:"spun,omitempty"`        // the lucky wheel was used today
	SpinLast    int          `json:"spin,omitempty"`        // slot of the last spin
	Journey     int          `json:"journey,omitempty"`     // journey steps claimed
	Collected   []uint16     `json:"col,omitempty"`         // registered items per collection
}

// AttendDays is the length of the daily check-in cycle.
const AttendDays = 28

// AttendReward is the gift of check-in day 1..28. Missed days never reset
// the calendar: every check-in moves one day forward.
func AttendReward(day int) Reward {
	day = (day-1)%AttendDays + 1
	r := Reward{Money: uint32(20_000 + 2_500*day)}
	switch {
	case day == 28:
		r.Points, r.Items = 300, []Item{UltimatePocket, BigLuckyBag}
	case day == 21:
		r.Points, r.Items = 150, []Item{BigLuckyBag}
	case day == 14:
		r.Points, r.Items = 100, []Item{LapisPocket}
	case day == 7:
		r.Points, r.Items = 50, []Item{LuckyBag}
	case day%7 == 3:
		r.Items = []Item{SmallSunStone}
	case day%7 == 5:
		r.Items = []Item{LinkHammer1}
	case day%2 == 0:
		r.Items = []Item{GreatHealing}
	default:
		r.Items = []Item{MiniSunStone}
	}
	return r
}

func (s Snapshot) Encode() string {
	b, _ := json.Marshal(s)
	return string(b)
}

func DecodeSnapshot(text string) (Snapshot, bool) {
	var s Snapshot
	if err := json.Unmarshal([]byte(text), &s); err != nil {
		return Snapshot{}, false
	}
	return s, true
}

// Claimed reports whether tier t (1-based) of a track is claimed.
func Claimed(bits [2]uint64, t int) bool {
	if t < 1 || t > 128 {
		return false
	}
	return bits[(t-1)/64]&(uint64(1)<<uint((t-1)%64)) != 0
}

// SetClaimed marks tier t (1-based) of a track as claimed.
func SetClaimed(bits *[2]uint64, t int) {
	if t >= 1 && t <= 128 {
		bits[(t-1)/64] |= uint64(1) << uint((t-1)%64)
	}
}

// StatValue reads an achievement statistic from a snapshot; tier is the
// reached battle pass tier.
func (s Snapshot) StatValue(st Stat, tier int) uint32 {
	switch st {
	case StatKills:
		return s.Kills
	case StatBosses:
		return s.Bosses
	case StatPvP:
		return s.PvP
	case StatBestStreak:
		return s.BestStreak
	case StatDailies:
		return s.Dailies
	case StatTier:
		return uint32(tier)
	case StatBestiary:
		return s.Bestiary
	case StatMastered:
		return s.Mastered
	case StatQuests:
		return s.Quests
	}
	return 0
}
