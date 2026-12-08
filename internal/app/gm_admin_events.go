package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Admin console "Events" section: switch every GX engagement system on or
// off, start a golden hour, change the wanted monster and read the numbers.

var adminEventRows = []struct{ id, label, desc string }{
	{"golden", "Golden Hour", "Random 30 minutes of double Battle Pass XP every day"},
	{"wanted", "Wanted Monster", "Daily bounty on one monster for the first hunter"},
	{"challenge", "Weekly Challenge", "Server-wide kill goal with a shared reward"},
	{"wheel", "Lucky Wheel", "One free spin per player per day"},
	{"journey", "GX Journey", "Ten-step adventure path"},
	{"collections", "Collections", "Register items for permanent damage bonuses"},
	{"rare", "Rare Drop News", "World announcement for rare monster drops"},
}

func (a *App) adminEvents(g *adminGUI, x, y, W, H int) {
	p := &a.admin
	if a.clock-p.eventsAsked > 3 {
		p.eventsAsked = a.clock
		a.adminCommand("/gxevent")
	}
	var st struct {
		Off        map[string]bool `json:"off"`
		SpinsToday int             `json:"spinsToday"`
		Spins      int             `json:"spins"`
		Wanteds    int             `json:"wanteds"`
		WeekKills  int             `json:"weekKills"`
		Goal       int             `json:"goal"`
		Done       bool            `json:"done"`
		Golden     int64           `json:"golden"`
		GoldenAt   int64           `json:"goldenAt"`
		Wanted     string          `json:"wanted"`
		WantedBy   string          `json:"wantedBy"`
		WantedMob  int             `json:"wantedMob"`
		Now        int64           `json:"now"`
	}
	_ = json.Unmarshal([]byte(p.events), &st)
	now := st.Now + int64(a.clock-p.eventsAt)
	colW := W/2 - 10

	// Left: switches.
	g.header("Systems", x, y, colW)
	ry := y + 30
	for _, r := range adminEventRows {
		on := !st.Off[r.id]
		a.kRound(x, ry, colW, 54, 10, admGlass2)
		a.kBorder(x, ry, colW, 54, 10, admLine)
		g.text(r.label, x+14, ry+9, admText)
		g.text(r.desc, x+14, ry+29, admDim)
		label, cmd := "ON", "off"
		if !on {
			label, cmd = "OFF", "on"
		}
		if g.chip("ev-"+r.id, x+colW-96, ry+14, 82, 26, label, on) {
			a.adminCommand("/gxevent %s %s", cmd, r.id)
			p.eventsAsked = 0
		}
		ry += 62
	}

	// Right: controls and numbers.
	rx := x + colW + 20
	g.header("Golden Hour", rx, y, colW)
	gy := y + 30
	status := "Not running"
	if st.Golden > now {
		status = fmt.Sprintf("Running  •  %s left", fmtCountdown(st.Golden-now))
	} else if st.GoldenAt > now {
		status = "Today's draw: " + time.Unix(st.GoldenAt+int64(a.progress.snap.TZ), 0).UTC().Format("15:04") + " server time"
	}
	g.text(status, rx, gy+6, admText)
	gy += 32
	for i, m := range []int{15, 30, 60} {
		if g.button(fmt.Sprintf("ev-g%d", m), rx+i*110, gy, 100, 28, fmt.Sprintf("Start %d min", m)) {
			a.adminCommand("/gxevent golden %d", m)
			p.eventsAsked = 0
		}
	}
	if g.button("ev-gstop", rx+330, gy, 100, 28, "Stop") {
		a.adminCommand("/gxevent golden stop")
		p.eventsAsked = 0
	}
	gy += 50

	g.header("Wanted Monster", rx, gy, colW)
	gy += 30
	who := "open"
	if st.WantedBy != "" {
		who = "hunted by " + st.WantedBy
	}
	g.text(fmt.Sprintf("%s (id %d)  •  %s", st.Wanted, st.WantedMob, who), rx, gy+6, admText)
	gy += 32
	if g.button("ev-wnew", rx, gy, 150, 28, "Pick another") {
		a.adminCommand("/gxevent wanted")
		p.eventsAsked = 0
	}
	if m := a.adminSelectedMobID(); m > 0 && g.button("ev-wsel", rx+160, gy, 230, 28, fmt.Sprintf("Use catalog monster %d", m)) {
		a.adminCommand("/gxevent wanted %d", m)
		p.eventsAsked = 0
	}
	gy += 50

	g.header("Numbers", rx, gy, colW)
	gy += 30
	lines := []string{
		fmt.Sprintf("Weekly challenge: %s / %s kills%s", groupDigits(st.WeekKills), groupDigits(st.Goal), map[bool]string{true: "  •  COMPLETE", false: ""}[st.Done]),
		fmt.Sprintf("Lucky wheel spins: %d today, %d in total", st.SpinsToday, st.Spins),
		fmt.Sprintf("Wanted bounties collected: %d", st.Wanteds),
	}
	for _, l := range lines {
		g.text(l, rx, gy+6, admText)
		gy += 28
	}
	g.text(strings.TrimSpace("Values and rewards are provisional: docs/gx-content-registry.md"), rx, gy+16, admDim)
}

// adminSelectedMobID is the monster selected in the catalog, 0 for none.
func (a *App) adminSelectedMobID() int {
	p := &a.admin
	if p.mobSel >= 0 && p.mobSel < len(p.mobsView) {
		return int(p.mobsView[p.mobSel].id)
	}
	return 0
}
