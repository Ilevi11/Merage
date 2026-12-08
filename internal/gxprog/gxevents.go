package gxprog

import (
	"encoding/json"
	"strings"
)

// GX engagement systems: golden hour, wanted monster, weekly server
// challenge, lucky wheel, journey, collections and rare drop news. All values
// are provisional (docs/gx-content-registry.md).

// GoldenMinutes is the length of the daily golden hour.
const GoldenMinutes = 30

// ChallengeGoal is the server-wide weekly monster kill goal; ChallengeMin
// kills of a player that week earn the reward once the goal is reached.
const (
	ChallengeGoal = 100_000
	ChallengeMin  = 50
)

var ChallengeReward = Reward{Points: 100, XP: 1500, Items: []Item{BigLuckyBag, SmallSunStone}}

// WantedReward is paid to the first player who slays the day's wanted monster.
func WantedReward(level uint16) Reward {
	return Reward{Money: uint32(level+10) * 2000, Points: 50, XP: 500, Items: []Item{LuckyBag}}
}

// Events is the world event state sent to clients ("GXP|ev|").
type Events struct {
	Now          int64        `json:"now"`
	GoldenUntil  int64        `json:"golden"`     // unix end of the running golden hour, 0 none
	GoldenAt     int64        `json:"goldenAt"`   // unix start of today's (or tomorrow's) golden hour
	WantedName   string       `json:"wanted"`     // today's wanted monster
	WantedLevel  int          `json:"wantedLv"`   //
	WantedBy     string       `json:"wantedBy"`   // first hunter, "" while open
	Week         int          `json:"week"`       //
	WeekKills    uint32       `json:"weekKills"`  // server kills this week
	Goal         uint32       `json:"goal"`       //
	Bosses       []BossStatus `json:"bosses"`     //
	MyWeekKills  uint32       `json:"myWeek"`     // this character's kills this week
	ChallengeGot bool         `json:"challenged"` // reward collected
}

type BossStatus struct {
	Name   string `json:"n"`
	Level  int    `json:"l"`
	Left   int64  `json:"t"` // seconds to respawn; 0 alive or unknown; -1 never respawns (slain)
	Killer string `json:"k"`
}

func (e Events) Encode() string { b, _ := json.Marshal(e); return string(b) }

func DecodeEvents(s string) (Events, bool) {
	var e Events
	return e, json.Unmarshal([]byte(s), &e) == nil
}

// ---------------------------------------------------------------- wheel

type WheelSlot struct {
	Weight int
	Reward Reward
	Label  string
}

// Wheel is the daily lucky wheel.
var Wheel = []WheelSlot{
	{30, Reward{Money: 30_000}, "30K Gold"},
	{18, Reward{Items: []Item{GreatHealing}}, "Healing x20"},
	{15, Reward{Items: []Item{MiniSunStone}}, "Mini Sun Stone"},
	{12, Reward{Money: 100_000}, "100K Gold"},
	{9, Reward{Points: 20}, "20 Points"},
	{7, Reward{Items: []Item{LinkHammer1}}, "Linking Hammer"},
	{5, Reward{Items: []Item{LuckyBag}}, "Lucky Bag"},
	{3, Reward{Points: 100}, "100 Points"},
	{1, Reward{Items: []Item{UltimatePocket}}, "Ultimate Pocket"},
}

// WheelPick maps a roll in [0, total weight) to a slot.
func WheelPick(roll int) int {
	for i, s := range Wheel {
		if roll < s.Weight {
			return i
		}
		roll -= s.Weight
	}
	return 0
}

func WheelTotal() int {
	n := 0
	for _, s := range Wheel {
		n += s.Weight
	}
	return n
}

// ---------------------------------------------------------------- journey

type JourneyStep struct {
	Name, Desc string
	Stat       Stat
	Target     uint32
	Reward     Reward
}

// Journey is the GX adventure path: steps unlock one after another.
var Journey = []JourneyStep{
	{"First Blood", "Slay 100 monsters", StatKills, 100, Reward{Money: 20_000, Items: []Item{GreatHealing}}},
	{"On the Path", "Reach battle pass tier 3", StatTier, 3, Reward{Money: 30_000, Items: []Item{MiniSunStone}}},
	{"Helping Hands", "Complete 5 quests", StatQuests, 5, Reward{Money: 40_000, Items: []Item{TeleportStone}}},
	{"Daily Duty", "Complete 3 daily missions", StatDailies, 3, Reward{Points: 20, Items: []Item{SmallSunStone}}},
	{"Giant Slayer", "Defeat a boss", StatBosses, 1, Reward{Points: 30, Items: []Item{LuckyBag}}},
	{"Student of Beasts", "Reach the first milestone on 5 monsters", StatBestiary, 5, Reward{Points: 30, Items: []Item{LinkHammer1}}},
	{"Thousand Cuts", "Slay 1,000 monsters", StatKills, 1000, Reward{Points: 50, Items: []Item{SunStone}}},
	{"Rising Star", "Reach battle pass tier 10", StatTier, 10, Reward{Points: 50, Items: []Item{LapisPocket}}},
	{"Duelist", "Defeat 5 enemy players", StatPvP, 5, Reward{Points: 60, Items: []Item{BigLuckyBag}}},
	{"Master Hunter", "Slay 1,000 of a single monster", StatMastered, 1, Reward{Points: 200, Items: []Item{UltimatePocket, HardPocket}}},
}

// ---------------------------------------------------------------- collections

type Collection struct {
	Name  string
	Items []Item
	Bonus int32 // permanent % damage against monsters once complete
}

// Collections are registered item by item (the item is used up).
var Collections = []Collection{
	{"Healer's Satchel", []Item{GreatHealing, HealthRemedy, EtainPotion}, 1},
	{"Sun Seeker", []Item{MiniSunStone, SmallSunStone, SunStone}, 2},
	{"Fortune's Favour", []Item{LuckyBag, BigLuckyBag, MysteriousCharm}, 1},
	{"Smith's Hammers", []Item{LinkHammer1, LinkHammer3, LinkHammer5}, 2},
	{"Treasure Hunter", []Item{NormalPocket, HardPocket, UltimatePocket, LapisPocket}, 3},
	{"Guardian Charms", []Item{DragonCharm, TigerCharm, PhoenixCharm}, 2},
}

// CollectionBonus is the damage bonus of the completed collections; bits
// holds one mask of registered items per collection.
func CollectionBonus(bits []uint16) int32 {
	var b int32
	for i, c := range Collections {
		if i < len(bits) && int(bits[i]) == 1<<len(c.Items)-1 {
			b += c.Bonus
		}
	}
	return b
}

// ---------------------------------------------------------------- rare drops

// RareDropWords mark item names announced to the world when picked up.
var RareDropWords = []string{"Heroic", "Dread", "Legendary", "Ultimate", "Divine", "Ancient", "Epic"}

func RareDrop(name string) bool {
	for _, w := range RareDropWords {
		if strings.Contains(name, w) {
			return true
		}
	}
	return false
}
