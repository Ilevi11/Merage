package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// GX per-window interface size. Every frame window can be enlarged or shrunk
// from its lower-right corner (100-200%, double-click the corner for 100%);
// the size is saved with the window layout. A window keeps laying itself out
// in its own fixed native space: drawing is mapped to the screen by the
// sprite batch and the pointer is mapped back while it is over the window.

const (
	winGrip     = 16
	winScaleMin = 1.0
	winScaleMax = 2.0
)

type winFrame struct {
	key                 string
	pos                 *ui.WindowPosition // holds the window's size factor
	x, y, width, height int                // native layout rectangle
	sx, sy              int                // screen origin of the scaled window
	k                   float64
}

func (f winFrame) screenW() int { return int(float64(f.width)*f.k + .5) }
func (f winFrame) screenH() int { return int(float64(f.height)*f.k + .5) }

func (f winFrame) contains(x, y int) bool {
	return x >= f.sx && x < f.sx+f.screenW() && y >= f.sy && y < f.sy+f.screenH()
}

func (f winFrame) onGrip(x, y int) bool {
	rx, ry := f.sx+f.screenW(), f.sy+f.screenH()
	return x >= rx-winGrip && x < rx && y >= ry-winGrip && y < ry
}

// toLayout maps a screen point into the window's native layout space.
func (f winFrame) toLayout(x, y int) (int, int) {
	return f.x + int(float64(x-f.sx)/f.k), f.y + int(float64(y-f.sy)/f.k)
}

type winScaleState struct {
	frames        []winFrame // last computed, topmost first
	pointer       string     // window under the pointer this frame
	pointerK      float64
	pressK        float64
	rawX, rawY    int
	resizing      *ui.WindowPosition
	resizeKey     string
	lastGripClick float64
	lastGripKey   string
}

// windowFrames lists the open frame windows, topmost first, in the order of
// updateWindowDrag (which matches the drawing order).
func (a *App) windowFrames(w, h int) []winFrame {
	if a.wv == nil || a.state == nil {
		return nil
	}
	var out []winFrame
	add := func(key string, pos *ui.WindowPosition, x, y, width, height int) {
		k := pos.K()
		f := winFrame{key: key, pos: pos, x: x, y: y, width: width, height: height, sx: x, sy: y, k: k}
		if k != 1 {
			// Keep the enlarged window on screen.
			f.sx = max(0, min(x, w-f.screenW()))
			f.sy = max(0, min(y, h-f.screenH()))
		}
		out = append(out, f)
	}
	if a.teleportStone.open && a.recordedPoints != nil {
		x, y := a.recordedPoints.Origin(w, h)
		add("recorded_points", &a.recordedPoints.Position, x, y, ui.RecordedPointsWidth, ui.RecordedPointsHeight)
	}
	if a.mall.open && a.mallUI != nil {
		x, y := a.mallUI.Origin(w, h)
		add("mall", &a.mallUI.Position, x, y, ui.MallWidth, ui.MallHeight)
	}
	if a.personalMarketOpen() {
		x, y := a.personalMarketUI.Origin(w, h)
		add("personal_market", &a.personalMarketUI.Position, x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	}
	// The personal windows follow their focus stack, front first.
	personal := map[uint8]func(){
		personalGuild: func() {
			if a.guild.open && a.guildUI != nil {
				x, y := a.guildUI.Origin(w, h)
				add("guild", &a.guildUI.Position, x, y, ui.GuildWidth, ui.GuildHeight)
			}
		},
		personalQuest: func() {
			if a.questLog.open && a.questUI != nil {
				x, y := a.questUI.Origin(w, h)
				add("quest", &a.questUI.Position, x, y, ui.QuestWidth, ui.QuestHeight)
			}
		},
		personalStatus: func() {
			if a.status.open && a.statusUI != nil {
				x, y := a.statusUI.Origin(w, h)
				width := ui.StatusWidth
				if a.statusUI.Expanded {
					width += 132
				}
				add("status", &a.statusUI.Position, x, y, width, ui.StatusHeight)
			}
		},
		personalSubActions: func() {
			if a.subActionsOpen && a.subActionsUI != nil {
				x, y := a.subActionsUI.Origin(w, h)
				add("sub_actions", &a.subActionsUI.Position, x, y, ui.SubActionWidth, ui.SubActionHeight)
			}
		},
		personalSkills: func() {
			if a.skills.open && a.skillBook != nil {
				x, y := a.skillBook.Origin(w, h)
				add("skills", &a.skillBook.Position, x, y, ui.SkillBookWidth, ui.SkillBookHeight)
			}
		},
		personalInventory: func() {
			if a.inventory.open && a.inventoryUI != nil {
				x, y := a.inventoryUI.Origin(w, h)
				add("inventory", &a.inventoryUI.Position, x, y, ui.InventoryWidth, ui.InventoryHeight)
			}
		},
	}
	order := a.personalStack()
	for i := len(order) - 1; i >= 0; i-- {
		if f := personal[order[i]]; f != nil {
			f()
		}
	}
	if a.inspect.open && a.inspectUI != nil {
		x, y := a.inspectUI.Origin(w, h)
		add("inspect", &a.inspectUI.Position, x, y, ui.InspectWidth, ui.InspectHeight)
	}
	if a.duelUI != nil && a.state.Duel.Phase == game.DuelWager {
		x, y := a.duelUI.Origin(w, h)
		add("duel", &a.duelUI.Position, x, y, ui.ExchangeWidth, ui.ExchangeHeight)
	}
	if a.exchangeUI != nil && a.state.Exchange.Active {
		x, y := a.exchangeUI.Origin(w, h)
		add("exchange", &a.exchangeUI.Position, x, y, ui.ExchangeWidth, ui.ExchangeHeight)
	}
	if e := a.state.Entities[a.shop.npcID]; e != nil {
		if e.NpcType == 4 && a.pvpRewardUI != nil {
			x, y := a.pvpRewardUI.Origin(w, h)
			add("pvp_rewards", &a.pvpRewardUI.Position, x, y, ui.PvPRewardWidth, ui.PvPRewardHeight)
		}
		if a.shop.talk && a.npcTalkUI != nil {
			x, y := a.npcTalkUI.Origin(w, h)
			add("npc_talk", &a.npcTalkUI.Position, x, y, ui.NPCTalkWidth, ui.NPCTalkHeight)
		}
		if a.npcQuestUI != nil && !a.shop.talk && (a.shop.questMode || e.NpcType != 1 && e.NpcType != 2 && e.NpcType != 3 && (e.NpcType != 4 || a.pvpRewardUI == nil) && e.NpcType != 6 && e.NpcType != 11) {
			x, y := a.npcQuestUI.Origin(w, h)
			height := 391
			if a.npcQuest.selected != 0 {
				height = 512
			}
			add("npc_quest", &a.npcQuestUI.Position, x, y, ui.NPCQuestWidth, height)
		}
		if e.NpcType == 2 && !a.shop.overlay() && a.gateUI != nil {
			x, y := a.gateUI.Origin(w, h)
			add("gatekeeper", &a.gateUI.Position, x, y, ui.GatekeeperWidth, ui.GatekeeperHeight)
		}
	}
	if a.guildHouseUI != nil && a.houseWindowOpenNow() {
		x, y := a.guildHouseUI.Origin(w, h)
		add("guild_house", &a.guildHouseUI.Position, x, y, ui.GuildHouseWidth, ui.GuildHouseHeight)
	}
	if a.appearanceEdit != nil && !a.appearanceEdit.confirming && a.appearanceUI != nil {
		x, y := a.appearanceUI.Origin(w, h)
		add("appearance", &a.appearanceUI.Position, x, y, ui.AppearanceWidth, ui.AppearanceHeight)
	}
	if a.emblemOpen() {
		x, y := a.emblemUI.Origin(w, h)
		add("emblem", &a.emblemUI.Position, x, y, ui.EmblemWidth, ui.EmblemHeight)
	}
	if a.blacksmithOpen() {
		x, y := a.blacksmithUI.Origin(w, h)
		bw, bh := a.blacksmithUI.Size()
		add("blacksmith", &a.blacksmithUI.Position, x, y, bw, bh)
	}
	if a.merchantOpen() {
		x, y := a.marketUI.Origin(w, h)
		add("merchant", &a.marketUI.Position, x, y, ui.MarketWidth, ui.MarketHeight)
	}
	if e := a.state.Entities[a.shop.npcID]; e != nil && e.NpcType == 11 && a.guildDirectoryUI != nil {
		x, y := a.guildDirectoryUI.Origin(w, h)
		add("guild_directory", &a.guildDirectoryUI.Position, x, y, ui.GuildDirectoryWidth, ui.GuildDirectoryHeight)
	}
	if a.warehouseOpen() {
		x, y := a.bankUI.Origin(w, h)
		add("warehouse", &a.bankUI.Position, x, y, ui.WarehouseWidth, ui.WarehouseHeight)
	}
	if a.questTracker.open && a.questTrackerUI != nil {
		x, y := a.questTrackerUI.Origin(w, h)
		add("quest_tracker", &a.questTrackerUI.Position, x, y, ui.QuestTrackerWidth, ui.QuestTrackerHeight)
	}
	return out
}

// windowScaleInput resizes windows from their corner grip and maps the
// pointer into the layout space of the scaled window under it.
func (a *App) windowScaleInput(in *platform.Input, w, h int) *platform.Input {
	ws := &a.winScale
	ws.frames = a.windowFrames(w, h)
	ws.rawX, ws.rawY = in.MouseX, in.MouseY
	ws.pointer, ws.pointerK = "", 1
	if ws.resizing != nil {
		for _, f := range ws.frames {
			if f.pos == ws.resizing {
				k := max(float64(in.MouseX-f.sx)/float64(f.width), float64(in.MouseY-f.sy)/float64(f.height))
				ws.resizing.Scale = min(winScaleMax, max(winScaleMin, float64(int(k*20+.5))/20))
			}
		}
		if !in.MouseDown {
			ws.resizing = nil
			a.saveUILayout()
		}
		out := *in
		out.Pressed, out.Clicked, out.MouseDown, out.Wheel = false, false, false, 0
		return &out
	}
	if a.windowDrag.position != nil {
		return in // a window being moved follows the raw pointer
	}
	for _, f := range ws.frames {
		if !f.contains(in.MouseX, in.MouseY) {
			continue
		}
		ws.pointer, ws.pointerK = f.key, f.k
		if in.Pressed && f.onGrip(in.MouseX, in.MouseY) && !a.inventory.dragging && !a.skills.drag.active {
			if ws.lastGripKey == f.key && a.clock-ws.lastGripClick < .35 {
				f.pos.Scale = 0 // double-click: back to the native size
				a.saveUILayout()
			} else {
				ws.resizing = f.pos
			}
			ws.lastGripKey, ws.lastGripClick = f.key, a.clock
			out := *in
			out.Pressed, out.Clicked, out.MouseDown = false, false, false
			return &out
		}
		if f.k == 1 {
			break
		}
		out := *in
		out.MouseX, out.MouseY = f.toLayout(in.MouseX, in.MouseY)
		out.MouseDX, out.MouseDY = in.MouseDX/f.k, in.MouseDY/f.k
		if in.Pressed {
			ws.pressK = f.k
		}
		return &out
	}
	if in.Pressed {
		ws.pressK = 1
	}
	return in
}

// dragTarget keeps a scaled window under the pointer while it is moved: the
// press offset was taken in the window's layout space.
func (a *App) dragPointer(in *platform.Input) (int, int) {
	d := &a.windowDrag
	if d.k == 0 {
		d.k = max(a.winScale.pressK, .01)
	}
	if d.k == 1 {
		return in.MouseX, in.MouseY
	}
	ws := &a.winScale
	return ws.rawX - int(float64(d.offsetX)*(d.k-1)), ws.rawY - int(float64(d.offsetY)*(d.k-1))
}

func (a *App) winFrame(key string) (winFrame, bool) {
	for _, f := range a.winScale.frames {
		if f.key == key {
			return f, true
		}
	}
	return winFrame{}, false
}

// inWindow draws one window inside its size mapping and adds its corner grip.
func (a *App) inWindow(key string, draw func()) {
	f, ok := a.winFrame(key)
	if !ok {
		draw()
		return
	}
	if f.k != 1 {
		restore := a.sprites.PushScale(float32(f.sx), float32(f.sy), float32(f.x), float32(f.y), float32(f.k))
		draw()
		restore()
	} else {
		draw()
	}
	a.drawWindowGrip(f)
}

// inPointerWindow draws pointer-following overlays (tooltips, dragged icons)
// in the mapping of the window under the pointer, so they stay on the cursor.
func (a *App) inPointerWindow(draw func()) {
	ws := &a.winScale
	if ws.pointer == "" || ws.pointerK == 1 || a.windowDrag.position != nil {
		draw()
		return
	}
	f, ok := a.winFrame(ws.pointer)
	if !ok {
		draw()
		return
	}
	restore := a.sprites.PushScale(float32(f.sx), float32(f.sy), float32(f.x), float32(f.y), float32(f.k))
	draw()
	restore()
}

func (a *App) drawWindowGrip(f winFrame) {
	ws := &a.winScale
	hover := ws.pointer == f.key || ws.resizing == f.pos
	if !hover || a.white == nil {
		return
	}
	rx, ry := f.sx+f.screenW(), f.sy+f.screenH()
	c := [4]float32{0.85, 0.68, 0.38, 0.55}
	if ws.resizing == f.pos || f.onGrip(ws.rawX, ws.rawY) {
		c = [4]float32{1, 0.82, 0.45, 1}
	}
	for i := 0; i < 3; i++ {
		d := float32(4 + i*4)
		a.sprites.DrawFlat(a.white, float32(rx)-d-1, float32(ry)-3, d, 2, c)
		a.sprites.DrawFlat(a.white, float32(rx)-3, float32(ry)-d-1, 2, d, c)
	}
	if ws.resizing == f.pos && a.font != nil {
		label := itoaPct(f.k)
		a.font.Draw(a.sprites, label, rx-a.font.Width(label)-8, ry-34, c, 0)
	}
}

func itoaPct(k float64) string {
	n := int(k*100 + .5)
	s := ""
	if n == 0 {
		s = "0"
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s + "%"
}
