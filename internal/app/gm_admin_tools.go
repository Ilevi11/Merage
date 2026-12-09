package app

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Admin console "World Tools" section: one-click GM actions on yourself,
// monsters, the weather, announcements and travel.

var adminNoticePresets = []string{
	"Server restart in 5 minutes. Please find a safe place.",
	"A world boss event is starting now!",
	"Golden Hour is live: double Battle Pass XP!",
	"Thank you for playing Shaiya GX.",
}

func (a *App) adminTools(g *adminGUI, x, y, W, H int) {
	p := &a.admin
	colW := (W - 40) / 3
	btn := func(id string, bx, by, bw int, label, cmd string, args ...any) {
		if g.button(id, bx, by, bw, 30, label) {
			a.adminCommand(cmd, args...)
		}
	}

	// Column 1: myself.
	cx, cy := x, y
	g.header("Myself", cx, cy, colW)
	cy += 34
	half := (colW - 10) / 2
	btn("t-turbo", cx, cy, half, "Turbo / fly", "/turbo")
	btn("t-cure", cx+half+10, cy, half, "Full heal", "/cure")
	cy += 38
	btn("t-hide", cx, cy, half, "Hide (GM)", "/char off")
	btn("t-show", cx+half+10, cy, half, "Show", "/char on")
	cy += 38
	btn("t-imm", cx, cy, half, "Immune", "/attack off")
	btn("t-vul", cx+half+10, cy, half, "Can be hit", "/attack on")
	cy += 38
	btn("t-bless", cx, cy, half, "Bless", "/bless")
	if g.button("t-iclear", cx+half+10, cy, half, 30, map[bool]string{true: "Click again", false: "Empty my bags"}[p.toolArm == "iclear"]) {
		if p.toolArm == "iclear" {
			a.adminCommand("/iclear")
			p.toolArm = ""
		} else {
			p.toolArm = "iclear"
		}
	}
	cy += 52
	g.header("Selected player", cx, cy, colW)
	cy += 34
	name := p.selName
	if name == "" {
		g.text("Select a player on the Dashboard", cx, cy+6, admDim)
		cy += 30
	} else {
		g.text(name, cx, cy+6, admGlow)
		cy += 30
		btn("t-goto", cx, cy, half, "Go to", "/amove %s", name)
		btn("t-bring", cx+half+10, cy, half, "Summon here", "/asummon %s", name)
		cy += 38
		btn("t-info", cx, cy, half, "Inspect", "/pinfo %s", name)
		btn("t-kick", cx+half+10, cy, half, "Kick", "/kick %s", name)
		cy += 38
		btn("t-p100", cx, cy, half, "+100 points", "/points %s 100", name)
		btn("t-m1m", cx+half+10, cy, half, "+1M gold", "/money %s 1000000", name)
	}

	// Column 2: monsters and world.
	cx, cy = x+colW+20, y
	g.header("Monsters", cx, cy, colW)
	cy += 34
	btn("t-mera30", cx, cy, half, "Erase within 30", "/mera 30")
	btn("t-mera100", cx+half+10, cy, half, "Erase within 100", "/mera 100")
	cy += 38
	if a.state != nil && a.state.Target != 0 {
		btn("t-kill", cx, cy, half, "Kill my target", "/kill #%d", a.state.Target)
		btn("t-nera", cx+half+10, cy, half, "Remove NPC target", "/nera #%d", a.state.Target)
	} else {
		g.text("Target something for kill / remove", cx, cy+6, admDim)
	}
	cy += 38
	if m := a.adminSelectedMobID(); m > 0 {
		g.text(fmt.Sprintf("Catalog monster %d:", m), cx, cy+6, admText)
		cy += 28
		btn("t-mk1", cx, cy, (colW-20)/3, "Spawn 1", "/mmake %d 1", m)
		btn("t-mk5", cx+(colW-20)/3+10, cy, (colW-20)/3, "Spawn 5", "/mmake %d 5", m)
		btn("t-mk20", cx+2*((colW-20)/3+10), cy, (colW-20)/3, "Spawn 20", "/mmake %d 20", m)
	} else {
		g.text("Pick a monster on the Dashboard to spawn it", cx, cy+6, admDim)
	}
	cy += 38
	btn("t-boss", cx, cy, colW, "Start a world boss event", "/bossevent")
	cy += 52
	g.header("Weather", cx, cy, colW)
	cy += 34
	third := (colW - 20) / 3
	btn("t-wc", cx, cy, third, "Clear", "/weather clear")
	btn("t-wr", cx+third+10, cy, third, "Rain", "/weather rain")
	btn("t-ws", cx+2*(third+10), cy, third, "Snow", "/weather snow")

	// Column 3: announcements and travel.
	cx, cy = x+2*(colW+20), y
	g.header("Announcements", cx, cy, colW)
	cy += 34
	for i, n := range adminNoticePresets {
		if g.button(fmt.Sprintf("t-n%d", i), cx, cy, colW, 30, g.fit(n, colW-12)) {
			a.adminCommand("/notice %s", n)
		}
		cy += 36
	}
	cy += 16
	g.header("Travel", cx, cy, colW)
	cy += 34
	n := 0
	for id := 0; id <= 120 && cy+30 < y+H; id++ {
		name := ""
		if a.msg != nil {
			name = ui.MapName(a.msg, uint16(id))
		}
		if name == "" {
			continue
		}
		bx := cx + (n%2)*(half+10)
		if g.button(fmt.Sprintf("t-map%d", id), bx, cy, half, 28, g.fit(fmt.Sprintf("%d  %s", id, name), half-10)) {
			a.adminCommand("/cmove %d", id)
		}
		n++
		if n%2 == 0 {
			cy += 34
		}
	}
}
