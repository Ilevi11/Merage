package world

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/gxprog"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// The battle pass season (name, end, price, tier XP, banner and the reward
// of every tier) is one document that GMs edit from the admin panel with
// "/gxseason ...". Every change is saved and pushed to all players.

var gxSeasonState struct {
	sync.RWMutex
	cfg    gxprog.SeasonConfig
	loaded bool
}

// gxSeason returns the current season. Callers must not modify its slices.
func gxSeason() gxprog.SeasonConfig {
	gxSeasonState.RLock()
	if gxSeasonState.loaded {
		cfg := gxSeasonState.cfg
		gxSeasonState.RUnlock()
		return cfg
	}
	gxSeasonState.RUnlock()
	gxSeasonState.Lock()
	defer gxSeasonState.Unlock()
	if !gxSeasonState.loaded {
		cfg := gxprog.DefaultSeason()
		if raw, err := db.LoadGXSeason(); err == nil && raw != "" {
			if c, ok := gxprog.DecodeSeason(raw); ok {
				cfg = c
			}
		}
		cfg.Normalize()
		gxSeasonState.cfg, gxSeasonState.loaded = cfg, true
	}
	return gxSeasonState.cfg
}

// gxUpdateSeason applies a change to a copy of the season, saves it and
// sends it to every player.
func gxUpdateSeason(change func(*gxprog.SeasonConfig) error) error {
	cur := gxSeason()
	next, ok := gxprog.DecodeSeason(cur.Encode()) // deep copy
	if !ok {
		return errors.New("season copy failed")
	}
	if err := change(&next); err != nil {
		return err
	}
	next.Normalize()
	if err := db.SaveGXSeason(next.Encode()); err != nil {
		return err
	}
	gxSeasonState.Lock()
	gxSeasonState.cfg, gxSeasonState.loaded = next, true
	gxSeasonState.Unlock()
	for _, p := range AllPlayers() {
		p.queueAdmin(func(t *Session) {
			t.sendGXSeason()
			t.gxp.syncDue = true
		})
	}
	return nil
}

func (s *Session) sendGXSeason() {
	s.gmReply("GXP|cfg|" + gxSeason().Encode())
}

// handleGXSeasonCommand serves the admin panel's season editor:
//
//	/gxseason name <text> | sub <text> | tiers <n> | xp <n> | price <n>
//	/gxseason days <n> | ends <unix> | banner <file> | new | default
//	/gxseason tier <n> f|p <gold> <points> <type:id:count,...|->
func (s *Session) handleGXSeasonCommand(text string) bool {
	f := strings.Fields(text)
	if len(f) == 0 || !strings.EqualFold(f[0], "/gxseason") {
		return false
	}
	if s.char == nil {
		return true
	}
	if !s.isAdmin {
		s.gxToast("warn", "Season", "Only game masters can edit the season.")
		return true
	}
	if len(f) < 2 {
		s.sendGXSeason()
		return true
	}
	rest := func(from int) string {
		if len(f) <= from {
			return ""
		}
		return strings.Join(f[from:], " ")
	}
	num := func(i int) (int64, bool) {
		if len(f) <= i {
			return 0, false
		}
		n, err := strconv.ParseInt(f[i], 10, 64)
		return n, err == nil && n >= 0
	}
	var change func(*gxprog.SeasonConfig) error
	what := strings.ToLower(f[1])
	switch what {
	case "get":
		s.sendGXSeason()
		return true
	case "name":
		change = func(c *gxprog.SeasonConfig) error { c.Name = rest(2); return nil }
	case "sub":
		change = func(c *gxprog.SeasonConfig) error { c.Subtitle = rest(2); return nil }
	case "banner":
		name := rest(2)
		if strings.ContainsAny(name, `/\:`) || strings.Contains(name, "..") {
			s.gxToast("warn", "Season", "Invalid banner file name.")
			return true
		}
		change = func(c *gxprog.SeasonConfig) error { c.Banner = name; return nil }
	case "tiers", "xp", "price", "days", "ends":
		n, ok := num(2)
		if !ok {
			s.gxToast("warn", "Season", "Enter a valid number.")
			return true
		}
		change = func(c *gxprog.SeasonConfig) error {
			switch what {
			case "tiers":
				n = min(max(n, 1), gxprog.MaxTiers)
				for len(c.Tiers) < int(n) {
					c.Tiers = append(c.Tiers, gxprog.PassTier{Free: gxprog.Reward{Money: uint32(3000 * (len(c.Tiers) + 1))}})
				}
				c.Tiers = c.Tiers[:n]
			case "xp":
				c.TierXP = uint32(n)
			case "price":
				c.PremiumCost = uint32(n)
			case "days":
				if n == 0 {
					c.EndsAt = 0
				} else {
					c.EndsAt = time.Now().Add(time.Duration(n) * 24 * time.Hour).Unix()
				}
			case "ends":
				c.EndsAt = n
			}
			return nil
		}
	case "new":
		change = func(c *gxprog.SeasonConfig) error { c.Season++; return nil }
	case "default":
		change = func(c *gxprog.SeasonConfig) error {
			season := c.Season
			*c = gxprog.DefaultSeason()
			c.Season = season
			return nil
		}
	case "tier":
		// tier <n> f|p <gold> <points> <items>
		t, ok1 := num(2)
		g, ok2 := num(4)
		p, ok3 := num(5)
		items, ok4 := gxprog.ParseItems(rest(6))
		track := ""
		if len(f) > 3 {
			track = strings.ToLower(f[3])
		}
		if !ok1 || !ok2 || !ok3 || !ok4 || (track != "f" && track != "p") {
			s.gxToast("warn", "Season", "Usage: tier <n> f|p <gold> <points> <type:id:count,...>")
			return true
		}
		for _, it := range items {
			if db.MustDefs().Item(it.Type, it.ID) == nil {
				s.gxToast("warn", "Season", fmt.Sprintf("Item %d-%d does not exist.", it.Type, it.ID))
				return true
			}
		}
		change = func(c *gxprog.SeasonConfig) error {
			if t < 1 || int(t) > len(c.Tiers) {
				return fmt.Errorf("tier %d is outside the season (1-%d)", t, len(c.Tiers))
			}
			r := gxprog.Reward{Money: uint32(min(g, 2_000_000_000)), Points: uint32(min(p, 1_000_000)), Items: items}
			if track == "f" {
				c.Tiers[t-1].Free = r
			} else {
				c.Tiers[t-1].Premium = r
			}
			return nil
		}
	default:
		s.gxToast("warn", "Season", "Unknown season command.")
		return true
	}
	if err := gxUpdateSeason(change); err != nil {
		s.log.Printf("GX season %q: %v", text, err)
		s.gxToast("warn", "Season", err.Error())
		return true
	}
	s.log.Printf("GX season changed by %s: %s", s.char.Name, text)
	if what == "new" {
		gxNews(fmt.Sprintf("Season %d has begun! Open the Battle Pass (Y) to see the new rewards.", gxSeason().Season))
	} else {
		s.gxToast("info", "Season saved", "The battle pass was updated for every player.")
	}
	return true
}
