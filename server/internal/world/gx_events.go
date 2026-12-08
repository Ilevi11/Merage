package world

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// GX world events (all provisional, see docs/gx-content-registry.md):
// the daily golden hour (double battle pass XP for 30 minutes at a random
// time), the daily wanted monster, the weekly server kill challenge and the
// boss timetable. The shared state is one JSON document (GX_Season ID 2).

const gxWorldDocID = 2

type gxWorldDoc struct {
	Week       int    `json:"week"`
	WeekKills  uint32 `json:"weekKills"`
	Done       bool   `json:"done"`
	WantedDay  int    `json:"wantedDay"`
	WantedMob  uint16 `json:"wantedMob"`
	WantedBy   string `json:"wantedBy"`
	GoldenDay  int    `json:"goldenDay"`
	GoldenAt   int64  `json:"goldenAt"`
	GoldenNews int    `json:"goldenNews"`
}

type gxBossSeen struct {
	at     time.Time
	killer string
}

var gxWorld struct {
	sync.Mutex
	d       gxWorldDoc
	loaded  bool
	dirty   bool
	savedAt time.Time
	tickAt  time.Time
	bosses  map[uint16]gxBossSeen
}

func gxWorldLoadLocked() {
	if gxWorld.loaded {
		return
	}
	gxWorld.loaded = true
	gxWorld.bosses = map[uint16]gxBossSeen{}
	if text, err := db.LoadGXDoc(gxWorldDocID); err == nil && text != "" {
		_ = json.Unmarshal([]byte(text), &gxWorld.d)
	}
}

func gxWorldSaveLocked(force bool) {
	if !gxWorld.dirty || !force && time.Since(gxWorld.savedAt) < 30*time.Second {
		return
	}
	b, _ := json.Marshal(gxWorld.d)
	if err := db.SaveGXDoc(gxWorldDocID, string(b)); err == nil {
		gxWorld.dirty, gxWorld.savedAt = false, time.Now()
	}
}

// gxWantedPick chooses the wanted monster of a day: a regular monster of
// level 10-80, the same for the whole server.
func gxWantedPick(day int) uint16 {
	var ids []int
	for id, m := range db.MustDefs().Mobs {
		if m == nil || m.Name == "" || m.Level < 10 || m.Level > 80 || gxIsBoss(m) {
			continue
		}
		ids = append(ids, int(id))
	}
	if len(ids) == 0 {
		return 0
	}
	sort.Ints(ids)
	r := rand.New(rand.NewPCG(uint64(day), 0x6778))
	return uint16(ids[r.IntN(len(ids))])
}

// gxWorldTick advances the shared events; any session calls it, at most
// once a second.
func gxWorldTick(now time.Time) {
	var news []string
	gxWorld.Lock()
	if now.Sub(gxWorld.tickAt) < time.Second {
		gxWorld.Unlock()
		return
	}
	gxWorld.tickAt = now
	gxWorldLoadLocked()
	d := &gxWorld.d
	day := gxDayNumber(now)
	if d.GoldenDay != day {
		// A random half hour between 12:00 and 23:00 server time.
		y, m, dd := now.Date()
		start := time.Date(y, m, dd, 12, 0, 0, 0, now.Location())
		r := rand.New(rand.NewPCG(uint64(day), 0x601d))
		d.GoldenDay, d.GoldenAt = day, start.Add(time.Duration(r.IntN(11*60))*time.Minute).Unix()
		gxWorld.dirty = true
	}
	if t := now.Unix(); t >= d.GoldenAt && t < d.GoldenAt+gxprog.GoldenMinutes*60 && d.GoldenNews != day {
		d.GoldenNews = day
		gxWorld.dirty = true
		news = append(news, fmt.Sprintf("GOLDEN HOUR! Double Battle Pass XP for %d minutes.", gxprog.GoldenMinutes))
	}
	if d.WantedDay != day {
		d.WantedDay, d.WantedMob, d.WantedBy = day, gxWantedPick(day), ""
		gxWorld.dirty = true
		if def := db.MustDefs().Mobs[d.WantedMob]; def != nil {
			news = append(news, fmt.Sprintf("Today's WANTED monster: %s (Lv %d). The first hunter wins a bounty!", def.Name, def.Level))
		}
	}
	if wk := gxprog.WeekNumber(day); d.Week != wk {
		d.Week, d.WeekKills, d.Done = wk, 0, false
		gxWorld.dirty = true
	}
	gxWorldSaveLocked(false)
	gxWorld.Unlock()
	for _, n := range news {
		gxNews(n)
	}
}

func gxGoldenNow(now time.Time) bool {
	gxWorld.Lock()
	defer gxWorld.Unlock()
	t := now.Unix()
	return gxWorld.loaded && t >= gxWorld.d.GoldenAt && t < gxWorld.d.GoldenAt+gxprog.GoldenMinutes*60
}

// gxWorldKill counts a kill for the weekly challenge, records bosses and
// reports whether this was the first kill of the day's wanted monster.
func gxWorldKill(name string, mobID uint16, boss bool) (wanted bool) {
	var news []string
	gxWorld.Lock()
	gxWorldLoadLocked()
	d := &gxWorld.d
	d.WeekKills++
	gxWorld.dirty = true
	if !d.Done && d.WeekKills >= gxprog.ChallengeGoal {
		d.Done = true
		news = append(news, fmt.Sprintf("Weekly challenge complete: %s monsters slain! Everyone with %d kills this week can collect the reward (Esc > Events).",
			gxprog.Group(int(d.WeekKills)), gxprog.ChallengeMin))
	}
	if boss {
		gxWorld.bosses[mobID] = gxBossSeen{time.Now(), name}
	}
	if mobID == d.WantedMob && d.WantedBy == "" {
		d.WantedBy, wanted = name, true
		if def := db.MustDefs().Mobs[mobID]; def != nil {
			news = append(news, fmt.Sprintf("%s hunted down today's WANTED monster %s!", name, def.Name))
		}
	}
	if wanted || len(news) > 0 {
		gxWorldSaveLocked(true)
	}
	gxWorld.Unlock()
	for _, n := range news {
		gxNews(n)
	}
	return wanted
}

func (s *Session) gxEvents() gxprog.Events {
	gxWorld.Lock()
	gxWorldLoadLocked()
	d := gxWorld.d
	e := gxprog.Events{Now: time.Now().Unix(), GoldenAt: d.GoldenAt, WantedBy: d.WantedBy, Week: d.Week,
		WeekKills: d.WeekKills, Goal: gxprog.ChallengeGoal}
	if t := time.Now().Unix(); t >= d.GoldenAt && t < d.GoldenAt+gxprog.GoldenMinutes*60 {
		e.GoldenUntil = d.GoldenAt + gxprog.GoldenMinutes*60
	}
	defs := db.MustDefs()
	if m := defs.Mobs[d.WantedMob]; m != nil {
		e.WantedName, e.WantedLevel = m.Name, int(m.Level)
	}
	// Boss timetable: the Claudian bosses and every boss slain since start.
	seen := map[uint16]bool{}
	var ids []uint16
	for id := range claudianBosses {
		ids, seen[id] = append(ids, id), true
	}
	for id := range gxWorld.bosses {
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		m := defs.Mobs[id]
		if m == nil {
			continue
		}
		b := gxprog.BossStatus{Name: m.Name, Level: int(m.Level)}
		if k, ok := gxWorld.bosses[id]; ok {
			b.Killer = k.killer
			if m.RespawnSeconds == 0 {
				b.Left = -1
			} else if left := int64(m.RespawnSeconds) - int64(time.Since(k.at).Seconds()); left > 0 {
				b.Left = left
			}
		}
		e.Bosses = append(e.Bosses, b)
	}
	gxWorld.Unlock()
	if s.gxp.loaded {
		pd := &s.gxp.d
		if pd.ChWeek == e.Week {
			e.MyWeekKills, e.ChallengeGot = pd.ChKills, pd.ChGot
		}
	}
	return e
}

// gxEventCommand handles the /gxp subcommands of the engagement systems.
func (s *Session) gxEventCommand(f []string) bool {
	if len(f) < 2 || !s.gxp.loaded || s.char == nil {
		return false
	}
	d := &s.gxp.d
	switch f[1] {
	case "events":
		s.gmReply("GXP|ev|" + s.gxEvents().Encode())
	case "challenge":
		e := s.gxEvents()
		switch {
		case e.WeekKills < e.Goal:
			s.gxToast("warn", "Not yet", fmt.Sprintf("The server has slain %s of %s monsters this week.", gxprog.Group(int(e.WeekKills)), gxprog.Group(int(e.Goal))))
		case d.ChWeek != e.Week || d.ChKills < gxprog.ChallengeMin:
			s.gxToast("warn", "Not enough kills", fmt.Sprintf("Slay %d monsters this week to share the reward.", gxprog.ChallengeMin))
		case d.ChGot:
			s.gxToast("warn", "Already collected", "Come back next week.")
		default:
			d.ChGot, s.gxp.dirty = true, true
			s.gxGrant(gxprog.ChallengeReward, "Weekly challenge reward")
		}
		s.gmReply("GXP|ev|" + s.gxEvents().Encode())
		s.sendGXSnapshot()
	case "spin":
		today := gxDayNumber(time.Now())
		if d.SpinDay == today {
			s.gxToast("warn", "Already spun", "The lucky wheel turns again tomorrow.")
			s.sendGXSnapshot()
			break
		}
		i := gxprog.WheelPick(rand.IntN(gxprog.WheelTotal()))
		d.SpinDay, d.SpinLast, s.gxp.dirty = today, i, true
		slot := gxprog.Wheel[i]
		s.gxGrant(slot.Reward, "")
		s.sendGXSnapshot()
		s.gmReply(fmt.Sprintf("GXP|spin|%d", i))
		if slot.Reward.Points >= 100 || len(slot.Reward.Items) > 0 && slot.Reward.Items[0] == gxprog.UltimatePocket {
			gxNews(fmt.Sprintf("%s won %s on the lucky wheel!", s.char.Name, slot.Label))
		}
	case "journey":
		if d.Journey >= len(gxprog.Journey) {
			s.gxToast("info", "Journey complete", "You have finished every step of the journey.")
			break
		}
		step := gxprog.Journey[d.Journey]
		if s.gxSnapshot().StatValue(step.Stat, gxSeason().TierOf(d.XP)) < step.Target {
			s.gxToast("warn", "Step not finished", step.Desc)
			break
		}
		d.Journey++
		s.gxp.dirty = true
		s.gxGrant(step.Reward, "Journey: "+step.Name)
		if d.Journey == len(gxprog.Journey) {
			gxNews(fmt.Sprintf("%s completed the GX Journey!", s.char.Name))
		}
		s.sendGXSnapshot()
	case "collect":
		// collect <collection> <item>
		if len(f) < 4 {
			break
		}
		ci, _ := strconv.Atoi(f[2])
		ii, _ := strconv.Atoi(f[3])
		if ci < 0 || ci >= len(gxprog.Collections) || ii < 0 || ii >= len(gxprog.Collections[ci].Items) {
			break
		}
		for len(d.Collected) < len(gxprog.Collections) {
			d.Collected = append(d.Collected, 0)
		}
		if d.Collected[ci]&(1<<ii) != 0 {
			break
		}
		want := gxprog.Collections[ci].Items[ii]
		index := -1
		for i, it := range s.items {
			if it.Bag >= 1 && it.Bag <= 5 && it.Type == want.Type && it.TypeID == want.ID && it.Count > 0 {
				index = i
				break
			}
		}
		if index < 0 {
			s.gxToast("warn", "Item missing", "Carry "+gxItemName(want)+" in your bags to register it.")
			break
		}
		item, err := s.consumeOne(index)
		if err != nil {
			s.log.Printf("GX collection consume: %v", err)
			break
		}
		s.send(buildUseItemResult(s.char.ID, &item), "GX collection register")
		d.Collected[ci] |= 1 << ii
		s.gxp.dirty = true
		c := gxprog.Collections[ci]
		if int(d.Collected[ci]) == 1<<len(c.Items)-1 {
			s.gxToast("reward", "Collection complete: "+c.Name, fmt.Sprintf("+%d%% damage against monsters, permanently.", c.Bonus))
			gxNews(fmt.Sprintf("%s completed the %s collection!", s.char.Name, c.Name))
		} else {
			s.gxToast("info", "Registered", gxItemName(want)+" added to "+c.Name+".")
		}
		s.sendGXSnapshot()
	case "card":
		if len(f) < 3 {
			break
		}
		target := FindPlayerByName(strings.Join(f[2:], " "))
		me := s.player
		if target == nil || me == nil {
			s.gxToast("warn", "Player not found", "Only online players can be inspected.")
			break
		}
		target.queueAdmin(func(t *Session) {
			if !t.gxp.loaded || t.char == nil {
				return
			}
			td := &t.gxp.d
			var bits int
			for a := td.Achieved; a != 0; a &= a - 1 {
				bits++
			}
			card := fmt.Sprintf("GXP|card|%s~%d~%d~%s~%d~%d~%d~%d~%d~%d~%d",
				gxaField(t.char.Name), t.char.Level, t.char.Class, gxaField(gxprog.TitleName(td.Title)),
				gxSeason().TierOf(td.XP), td.Kills, td.Bosses, td.PvP, bits, td.BestStreak, gxprog.CollectionBonus(td.Collected))
			me.queueAdmin(func(r *Session) { r.gmReply(card) })
		})
	default:
		return false
	}
	return true
}
