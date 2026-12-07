// Package gxprog holds the GX progression rules shared by the server and the
// client: the season battle pass, monster mastery (kill N of one monster),
// kill streaks, daily missions and achievements with their titles. The server
// applies them; the client only draws them, so both always agree.
package gxprog

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	Season      = 1
	SeasonName  = "الموسم الأول: صحوة كلاوديان"
	Tiers       = 50
	TierXP      = 1000 // battle pass XP per tier
	PremiumCost = 1500 // cash points to unlock the premium track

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
	Type, ID uint8
	Count    int
	Name     string
}

var (
	MiniSunStone    = Item{100, 108, 1, "حجر خبرة الشمس الصغير"}
	SmallSunStone   = Item{100, 109, 1, "حجر خبرة الشمس"}
	SunStone        = Item{100, 135, 1, "حجر خبرة الشمس الكبير"}
	EtainPotion     = Item{100, 1, 3, "جرعة إيتين"}
	HealthRemedy    = Item{100, 2, 3, "علاج الصحة"}
	GreatHealing    = Item{25, 21, 20, "جرعة شفاء كبيرة"}
	LuckyBag        = Item{44, 187, 1, "كيس الحظ"}
	BigLuckyBag     = Item{44, 188, 1, "كيس الحظ الكبير"}
	LapisPocket     = Item{100, 68, 1, "كيس لابيس غامض"}
	NormalPocket    = Item{100, 78, 1, "كيس أغراض"}
	HardPocket      = Item{100, 79, 1, "كيس أغراض نادر"}
	UltimatePocket  = Item{100, 80, 1, "كيس الأغراض الأسطوري"}
	LinkHammer1     = Item{100, 195, 1, "مطرقة الربط 1"}
	LinkHammer3     = Item{100, 197, 1, "مطرقة الربط 3"}
	LinkHammer5     = Item{100, 199, 1, "مطرقة الربط 5"}
	TeleportStone   = Item{100, 65, 1, "حجر الانتقال"}
	MysteriousCharm = Item{100, 113, 1, "تعويذة غامضة"}
	DragonCharm     = Item{100, 72, 1, "تعويذة التنين الأزرق"}
	TigerCharm      = Item{100, 73, 1, "تعويذة النمر الأبيض"}
	PhoenixCharm    = Item{100, 74, 1, "تعويذة العنقاء الحمراء"}
	VictoryFirework = Item{100, 115, 5, "ألعاب نارية النصر"}
	StatReset       = Item{100, 48, 1, "حجر إعادة الإحصائيات"}
)

// Reward is what one step pays out.
type Reward struct {
	Money  uint32
	Points uint32 // cash points
	XP     uint32 // battle pass XP
	Items  []Item
}

func (r Reward) Empty() bool { return r.Money == 0 && r.Points == 0 && r.XP == 0 && len(r.Items) == 0 }

// Text is a short Arabic summary such as "5,000 ذهب • 20 نقطة • حجر خبرة".
func (r Reward) Text() string {
	var parts []string
	if r.Money > 0 {
		parts = append(parts, Group(int(r.Money))+" ذهب")
	}
	if r.Points > 0 {
		parts = append(parts, Group(int(r.Points))+" نقطة")
	}
	for _, it := range r.Items {
		if it.Count > 1 {
			parts = append(parts, fmt.Sprintf("%s ×%d", it.Name, it.Count))
		} else {
			parts = append(parts, it.Name)
		}
	}
	if r.XP > 0 {
		parts = append(parts, Group(int(r.XP))+" خبرة باس")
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

// ---------------------------------------------------------------- battle pass

// TierOf converts total battle pass XP to the reached tier (0..Tiers).
func TierOf(xp uint32) int { return min(int(xp/TierXP), Tiers) }

// FreeReward is the free track reward of tier t (1..Tiers).
func FreeReward(t int) Reward {
	r := Reward{Money: uint32(3000 * t)}
	switch {
	case t == Tiers:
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

// PremiumReward is the premium track reward of tier t (1..Tiers).
func PremiumReward(t int) Reward {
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

// ---------------------------------------------------------------- daily missions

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
	{DailyKill, 150, "اقتل 150 وحش"},
	{DailyKillMany, 400, "اقتل 400 وحش"},
	{DailyBoss, 1, "اقتل زعيم واحد"},
	{DailyPvP, 3, "اقتل 3 لاعبين من المملكة الأخرى"},
	{DailyStreak, 75, "وصّل سلسلة قتل 75"},
	{DailyMastery, 1, "حقق مرحلة إتقان لأي وحش"},
	{DailyPassXP, 1500, "اجمع 1,500 خبرة باتل باس"},
	{DailyQuest, 3, "أنهِ 3 كويستات"},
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
	{DailyKill, 2500, "اقتل 2,500 وحش هالأسبوع"},
	{DailyBoss, 5, "اقتل 5 زعماء هالأسبوع"},
	{DailyDailies, 10, "أنهِ 10 مهام يومية هالأسبوع"},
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

type Achievement struct {
	Name, Title string
	Stat        Stat
	Target      uint32
	Points      uint32
}

// Achievements unlock in order of their index; title N is Achievements[N-1].
var Achievements = []Achievement{
	{"الصياد: اقتل 100 وحش", "الصياد", StatKills, 100, 10},
	{"قاتل الوحوش: اقتل 1,000 وحش", "قاتل الوحوش", StatKills, 1000, 30},
	{"المُبيد: اقتل 10,000 وحش", "المُبيد", StatKills, 10000, 100},
	{"أسطورة الصيد: اقتل 50,000 وحش", "أسطورة الصيد", StatKills, 50000, 300},
	{"كاسر الزعماء: اقتل أول زعيم", "كاسر الزعماء", StatBosses, 1, 20},
	{"قاهر العمالقة: اقتل 25 زعيم", "قاهر العمالقة", StatBosses, 25, 80},
	{"سيد الزعماء: اقتل 100 زعيم", "سيد الزعماء", StatBosses, 100, 200},
	{"المحارب: اقتل 10 لاعبين", "المحارب", StatPvP, 10, 20},
	{"أمير الحرب: اقتل 100 لاعب", "أمير الحرب", StatPvP, 100, 80},
	{"الفاتح: اقتل 1,000 لاعب", "الفاتح", StatPvP, 1000, 300},
	{"لا يُوقف: سلسلة قتل 100", "لا يُوقف", StatBestStreak, 100, 30},
	{"الإعصار: سلسلة قتل 500", "الإعصار", StatBestStreak, 500, 150},
	{"المثابر: أنهِ 7 مهام يومية", "المثابر", StatDailies, 7, 20},
	{"المخلص: أنهِ 30 مهمة يومية", "المخلص", StatDailies, 30, 80},
	{"نجم الموسم: مستوى 25 بالباتل باس", "نجم الموسم", StatTier, 25, 50},
	{"بطل الموسم: مستوى 50 بالباتل باس", "بطل الموسم", StatTier, 50, 200},
	{"عالِم الوحوش: أول مرحلة إتقان لـ25 وحش", "عالِم الوحوش", StatBestiary, 25, 100},
	{"خبير الوحوش: اقتل 1,000 من وحش واحد", "خبير الوحوش", StatMastered, 1, 100},
	{"المغامر: أنهِ 25 كويست", "المغامر", StatQuests, 25, 40},
	{"الرحّالة: أنهِ 150 كويست", "الرحّالة", StatQuests, 150, 150},
	{"سيد الوحوش: اقتل 1,000 من 10 وحوش مختلفة", "سيد الوحوش", StatMastered, 10, 300},
	{"الأسطورة الحية: أنهِ 100 مهمة يومية", "الأسطورة الحية", StatDailies, 100, 250},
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

// Snapshot is the "GXP|s|" record the server sends and the client reads.
type Snapshot struct {
	Season, XP                  uint32
	Premium                     bool
	Streak, BestStreak          uint32
	Peak                        bool
	Title                       int
	Kills, Bosses, PvP, Dailies uint32
	PvPStreak                   uint32
	Achieved                    uint64
	Bestiary, Mastered          uint32
	DailyDay                    int
	Daily                       [3]DailyKind
	DailyHave                   [3]uint32
	DailyDone                   [3]bool
	DailyBonus                  bool
	Week                        int
	WeeklyHave                  [3]uint32
	WeeklyDone                  [3]bool
	Rerolled                    bool
	Quests                      uint32
}

func b2u(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

func (s Snapshot) Encode() string {
	v := []uint64{uint64(s.Season), uint64(s.XP), b2u(s.Premium), uint64(s.Streak), uint64(s.BestStreak), b2u(s.Peak),
		uint64(s.Title), uint64(s.Kills), uint64(s.Bosses), uint64(s.PvP), uint64(s.Dailies), uint64(s.PvPStreak),
		s.Achieved, uint64(s.Bestiary), uint64(s.Mastered), uint64(s.DailyDay), b2u(s.DailyBonus)}
	for i := 0; i < 3; i++ {
		v = append(v, uint64(s.Daily[i]), uint64(s.DailyHave[i]), b2u(s.DailyDone[i]))
	}
	v = append(v, uint64(s.Week))
	for i := 0; i < 3; i++ {
		v = append(v, uint64(s.WeeklyHave[i]), b2u(s.WeeklyDone[i]))
	}
	v = append(v, b2u(s.Rerolled), uint64(s.Quests))
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.FormatUint(n, 10)
	}
	return strings.Join(parts, "~")
}

func DecodeSnapshot(text string) (Snapshot, bool) {
	f := strings.Split(text, "~")
	if len(f) < 26 {
		return Snapshot{}, false
	}
	v := make([]uint64, len(f))
	for i, x := range f {
		n, err := strconv.ParseUint(strings.TrimSpace(x), 10, 64)
		if err != nil {
			return Snapshot{}, false
		}
		v[i] = n
	}
	s := Snapshot{Season: uint32(v[0]), XP: uint32(v[1]), Premium: v[2] != 0, Streak: uint32(v[3]), BestStreak: uint32(v[4]),
		Peak: v[5] != 0, Title: int(v[6]), Kills: uint32(v[7]), Bosses: uint32(v[8]), PvP: uint32(v[9]), Dailies: uint32(v[10]),
		PvPStreak: uint32(v[11]), Achieved: v[12], Bestiary: uint32(v[13]), Mastered: uint32(v[14]), DailyDay: int(v[15]), DailyBonus: v[16] != 0}
	for i := 0; i < 3; i++ {
		s.Daily[i], s.DailyHave[i], s.DailyDone[i] = DailyKind(v[17+i*3]), uint32(v[18+i*3]), v[19+i*3] != 0
	}
	if len(v) >= 33 {
		s.Week = int(v[26])
		for i := 0; i < 3; i++ {
			s.WeeklyHave[i], s.WeeklyDone[i] = uint32(v[27+i*2]), v[28+i*2] != 0
		}
	}
	if len(v) >= 34 {
		s.Rerolled = v[33] != 0
	}
	if len(v) >= 35 {
		s.Quests = uint32(v[34])
	}
	return s, true
}

// StatValue reads an achievement statistic from a snapshot.
func (s Snapshot) StatValue(st Stat) uint32 {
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
		return uint32(TierOf(s.XP))
	case StatBestiary:
		return s.Bestiary
	case StatMastered:
		return s.Mastered
	case StatQuests:
		return s.Quests
	}
	return 0
}
