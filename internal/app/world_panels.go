package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func (a *App) playWindowSound() {
	a.playUISound("ui_window.ogg") // Game.exe sound bank 0x20.
}

func (a *App) toggleInventory() {
	a.playWindowSound()
	a.inventory.open = !a.inventory.open
	if a.inventory.open {
		a.raisePersonal(personalInventory)
		a.inventory.servicePosition = ui.WindowPosition{}
		a.skills.assign = nil
	} else {
		a.inventory.cancelItemPointer()
	}
}

// The warehouse uses a temporary inventory position for the visit.
func (a *App) inventoryDockOrigin(w, h int) (x, y int, active bool) {
	if a.state == nil {
		return 0, 0, false
	}
	if !a.warehouseOpen() {
		return 0, 0, false
	}
	x, y = a.bankUI.Origin(w, h)
	x, y = a.inventory.servicePosition.Origin(w, h, ui.InventoryWidth, ui.InventoryHeight, x-ui.InventoryWidth, y)
	return x, y, true
}

func (a *App) toggleSkills(assign bool) {
	a.playUISound("ui_window.ogg")
	v := &a.skills
	v.open = !v.open || v.assignMode != assign
	if v.open {
		a.raisePersonal(personalSkills)
	}
	v.assignMode = assign
	v.offset, v.assign = 0, nil
}

func (a *App) updateBottom(in *platform.Input, w, h int) bool {
	if a.bottom == nil {
		return false
	}
	a.bottom.QuestOpen, a.bottom.GuildOpen = a.questLog.open, a.guild.open
	action, captured := a.bottom.Update(in, w, h, a.inventory.open, a.skills.open, a.status.open, a.subActionsOpen)
	switch action {
	case ui.BottomInventory:
		a.toggleInventory()
	case ui.BottomSkills:
		a.toggleSkills(false)
	case ui.BottomSubActions:
		a.toggleSubActions()
	case ui.BottomStatus:
		a.toggleStatus()
	case ui.BottomGuild:
		a.toggleGuild()
	case ui.BottomQuests:
		a.toggleQuestLog()
	case ui.BottomMall:
		a.openMall()
	case ui.BottomOptions:
		switch {
		case a.menuOpen:
			a.closeGameMenu(in)
		case a.gxMenu.open:
			a.gxMenu.open = false
		default:
			a.openGXSettings()
		}
	}
	switch action {
	case ui.BottomNone, ui.BottomInventory, ui.BottomSkills, ui.BottomSubActions, ui.BottomStatus, ui.BottomGuild, ui.BottomQuests:
		// the window toggles play ui_window themselves
	default:
		a.playUI()
	}
	return captured
}

func (a *App) updateHUDPointer(in *platform.Input, w, h int) bool {
	x, y := 8, 8
	tx, ty := 256, 0
	if a.hud != nil {
		x, y = a.hud.Origin(w, h)
		tx, ty = a.hud.TargetOrigin(w, h)
	}
	// Native status window 0x509f10; target window 0x50a2e0.
	if in.Clicked && in.MouseX >= x+17 && in.MouseX < x+72 && in.MouseY >= y+26 && in.MouseY < y+79 {
		a.selectSelf()
	}
	return panelPointer(in, x, y, 213, 114) || a.targetFrameShown() && panelPointer(in, tx, ty, 256, 64)
}

func (a *App) personalPanelMask() uint8 {
	var mask uint8
	for i, open := range []bool{a.inventory.open, a.skills.open, a.subActionsOpen, a.status.open} {
		if open {
			mask |= 1 << i
		}
	}
	return mask
}

// Windows sharing one stacking order. The first four are the personal
// windows in personalPanelMask order; entries before layerHUD cover the
// screen pieces behind them. From layerHUD on they are the movable
// screen pieces, which Game.exe keeps in the same window list (UI manager
// +0x17c status frame, +0x180 target, +0x188/+0x18c skill bars, +0x198
// minimap, +0x194 quick potions).
const (
	personalInventory = iota
	personalSkills
	personalSubActions
	personalStatus
	personalQuest
	personalGuild
	personalOptions  // UI manager +0x178
	personalParty    // party list, or the raid's side list (+0x36c, +0x370)
	personalRaidGrid // the raid grid
	personalUnion    // the 30-member union window (+0x368)
	layerHUD
	layerTarget
	layerMinimap
	layerQuickPotions
	layerRevolver
	layerBar0
	layerBar1
	layerBar2
	stackedWindows
)

// barLayer is the stack entry of an action bar.
func barLayer(bar int) int { return layerBar0 + bar }

type personalFrame struct {
	position      *ui.WindowPosition
	origin        func(int, int) (int, int)
	width, height int
}

func (a *App) personalFrames() [4]personalFrame {
	var frames [4]personalFrame
	if a.inventoryUI != nil {
		frames[personalInventory] = personalFrame{&a.inventoryUI.Position, a.inventoryUI.Origin, ui.InventoryWidth, ui.InventoryHeight}
	}
	if a.skillBook != nil {
		frames[personalSkills] = personalFrame{&a.skillBook.Position, a.skillBook.Origin, ui.SkillBookWidth, ui.SkillBookHeight}
	}
	if a.subActionsUI != nil {
		frames[personalSubActions] = personalFrame{&a.subActionsUI.Position, a.subActionsUI.Origin, ui.SubActionWidth, ui.SubActionHeight}
	}
	if a.statusUI != nil {
		width := ui.StatusWidth
		if a.statusUI.Expanded {
			width += 132
		}
		frames[personalStatus] = personalFrame{&a.statusUI.Position, a.statusUI.Origin, width, ui.StatusHeight}
	}
	return frames
}

// stackedFrames adds the quest journal and guild windows to personalFrames;
// a window that is closed has no position.
func (a *App) stackedFrames(w, h int) [stackedWindows]personalFrame {
	var frames [stackedWindows]personalFrame
	personal := a.personalFrames()
	mask := a.personalPanelMask()
	for i, f := range personal {
		if mask&(1<<i) != 0 {
			frames[i] = f
		}
	}
	if a.questLog.open && a.questUI != nil {
		frames[personalQuest] = personalFrame{&a.questUI.Position, a.questUI.Origin, ui.QuestWidth, ui.QuestHeight}
	}
	if a.guild.open && a.guildUI != nil {
		frames[personalGuild] = personalFrame{&a.guildUI.Position, a.guildUI.Origin, ui.GuildWidth, ui.GuildHeight}
	}
	if a.menuOpen && a.gameMenu != nil && a.screen == screenWorld {
		width, height := a.gameMenu.Size()
		frames[personalOptions] = personalFrame{&a.gameMenu.Position, a.gameMenu.Origin, width, height}
	}
	if a.state == nil || a.wv == nil || a.worldUIHidden() {
		return frames
	}
	if a.partyUI != nil {
		if p := &a.state.Party; p.Raid {
			height := 6 * ui.PartyRowHeight
			if a.partyUI.RaidCompactGroups() {
				height += 24
			}
			frames[personalParty] = personalFrame{&a.partyUI.RaidCompactPosition, a.partyUI.RaidCompactOrigin, ui.RaidCompactWidth, height}
		} else if n := len(p.Members); n > 0 {
			frames[personalParty] = personalFrame{&a.partyUI.Position, func(w, h int) (int, int) { return a.partyUI.Origin(w, h, n) }, ui.PartyWidth, n * ui.PartyRowHeight}
		}
		if a.raidGridShown() {
			frames[personalRaidGrid] = personalFrame{&a.partyUI.RaidGridPosition, a.partyUI.RaidGridOrigin, ui.RaidWindowWidth, ui.RaidGridHeight}
		}
		if a.unionConfigOpen() {
			frames[personalUnion] = personalFrame{&a.partyUI.RaidPosition, a.partyUI.RaidOrigin, ui.RaidWidth, ui.RaidHeight}
		}
	}
	if a.hud != nil {
		frames[layerHUD] = personalFrame{&a.hud.Position, a.hud.Origin, 213, 114}
		if a.targetFrameShown() {
			frames[layerTarget] = personalFrame{&a.hud.TargetPosition, a.hud.TargetOrigin, 256, 64}
		}
	}
	if a.minimap != nil && !a.wv.mapView.compactHidden {
		frames[layerMinimap] = personalFrame{&a.minimap.Position, a.minimap.Origin, ui.MinimapWidth, ui.MinimapHeight}
	}
	frames[layerQuickPotions] = personalFrame{&a.quickPotions.Position, func(w, h int) (int, int) {
		return ui.QuickPotionOrigin(a.quickPotions.Position, w, h)
	}, ui.QuickPotionWidth, ui.QuickPotionHeight}
	if a.arc != nil {
		box := a.revolverBounds(w, h)
		frames[layerRevolver] = personalFrame{&a.revolver.Position, func(int, int) (int, int) { return box.X, box.Y }, box.W, box.H}
	}
	if a.actionBar != nil {
		for bar := range ui.ActionBars {
			if !a.actionBar.Visible(bar) {
				continue
			}
			width, height := a.actionBar.Size(bar)
			frames[barLayer(bar)] = personalFrame{&a.actionBar.Position[bar], func(w, h int) (int, int) {
				return a.actionBar.Origin(bar, w, h)
			}, width, height}
		}
	}
	return frames
}

// revolverBounds is the revolver panel, with its editor when expanded.
func (a *App) revolverBounds(w, h int) ui.RevolverBox {
	layout := a.revolverLayout(w, h)
	box := layout.Panel
	if a.revolverState().Expanded {
		e := layout.Editor
		x0, y0 := min(box.X, e.X), min(box.Y, e.Y)
		x1, y1 := max(box.X+box.W, e.X+e.W), max(box.Y+box.H, e.Y+e.H)
		box = ui.RevolverBox{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	return box
}

// personalStack is the stacked windows from bottom to top. Native keeps one
// window list with the front at index 0 (UI manager +0x1a8, filled at
// 0x424386); the mouse dispatcher walks it from the front (0x48e792), so the
// front window takes the pointer where windows overlap.
func (a *App) personalStack() *[stackedWindows]uint8 {
	if !a.personalOrderSet {
		// Screen pieces start behind every window, as in Game.exe's list.
		// The party windows sit behind the minimap there, options behind
		// the other windows.
		a.personalOrder = [stackedWindows]uint8{layerQuickPotions, layerRevolver, personalRaidGrid, personalParty, personalUnion, layerMinimap, layerTarget, layerHUD, layerBar2, layerBar1, layerBar0, personalOptions, personalInventory, personalSkills, personalSubActions, personalStatus, personalQuest, personalGuild}
		a.personalOrderSet = true
	}
	return &a.personalOrder
}

// raisePersonal moves an opened window to the front and shifts the others
// back one place (native 0x48c040, called whenever a window opens).
func (a *App) raisePersonal(window uint8) {
	order := a.personalStack()
	at := -1
	for i, id := range order {
		if id == window {
			at = i
		}
	}
	if at < 0 {
		return
	}
	copy(order[at:], order[at+1:])
	order[len(order)-1] = window
}

// focusPersonal brings a pressed window or screen piece to the front. While
// the button is held Game.exe swaps it one place forward per pass
// (0x49355a..0x4935b3) until it is in front, so a grab ends like an opening.
func (a *App) focusPersonal(window uint8) {
	a.raisePersonal(window)
}

// focusDragged raises the stacked window whose frame a drag just picked up.
func (a *App) focusDragged(w, h int) {
	if a.windowDrag.position == nil {
		return
	}
	for id, f := range a.stackedFrames(w, h) {
		if f.position == a.windowDrag.position {
			a.focusPersonal(uint8(id))
			return
		}
	}
}

// topPersonalAt returns the frontmost open stacked window under the
// pointer, or -1.
func (a *App) topPersonalAt(x, y, w, h int) int {
	frames := a.stackedFrames(w, h)
	order := a.personalStack()
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		f := frames[id]
		if f.position == nil {
			continue
		}
		if id == layerMinimap {
			if a.minimap.Contains(x, y, w, h) {
				return int(id)
			}
			continue
		}
		fx, fy := f.origin(w, h)
		if x >= fx && x < fx+f.width && y >= fy && y < fy+f.height {
			return int(id)
		}
	}
	return -1
}

// Keep independently opened frames visible beside existing ones where space
// permits. Player-positioned frames retain their saved positions.
func (a *App) placeNewPersonalPanels(previous uint8, w, h int) {
	mask := a.personalPanelMask()
	if mask&^previous == 0 {
		return
	}
	frames := a.personalFrames()
	_, _, inventoryDocked := a.inventoryDockOrigin(w, h)
	keepInventoryPosition := inventoryDocked || a.merchantOpen()
	for i, f := range frames {
		if mask&^previous&(1<<i) == 0 || f.position == nil || f.position.Moved || i == 0 && keepInventoryPosition {
			continue
		}
		x, y := f.origin(w, h)
		candidates := []int{x}
		for j, other := range frames {
			if j == i || mask&(1<<j) == 0 || other.position == nil {
				continue
			}
			ox, _ := other.origin(w, h)
			candidates = append(candidates, ox-f.width-8, ox+other.width+8)
		}
		for _, cx := range candidates {
			if cx < 0 || cx+f.width > w {
				continue
			}
			free := true
			for j, other := range frames {
				if j == i || mask&(1<<j) == 0 || other.position == nil {
					continue
				}
				ox, oy := other.origin(w, h)
				if cx < ox+other.width && cx+f.width > ox && y < oy+other.height && y+f.height > oy {
					free = false
					break
				}
			}
			if free {
				if cx != x {
					f.position.Move(cx, y, w, h, f.width, f.height)
				}
				break
			}
		}
	}
}

// drawStacked draws the windows and screen pieces from back to front, as
// Game.exe draws its window list from the last entry to the first (0x48c1de).
func (a *App) drawStacked(w, h int) {
	var slots [ui.TotalActionSlots]ui.ActionSlot
	if a.actionBar != nil {
		slots = a.actionBarSlots()
	}
	if a.partyUI != nil {
		a.prepareMemberBuffs()
		defer a.drawMemberBuffTooltip()
	}
	for _, window := range a.personalStack() {
		switch window {
		case personalInventory:
			a.inWindow("inventory", func() { a.drawInventory(w, h) })
		case personalSkills:
			a.inWindow("skills", func() { a.drawSkills(w, h) })
		case personalSubActions:
			if a.subActionsOpen && a.subActionsUI != nil {
				walking, autoRun := false, false
				if a.wv != nil {
					walking, autoRun = a.wv.walking, a.wv.autoRun
				}
				a.inWindow("sub_actions", func() { a.subActionsUI.Draw(a.sprites, w, h, walking, autoRun) })
			}
		case personalStatus:
			a.inWindow("status", func() { a.drawStatus(w, h) })
		case personalQuest:
			a.inWindow("quest", func() { a.drawQuestLog(w, h) })
		case personalGuild:
			a.inWindow("guild", func() { a.drawGuild(w, h) })
		case personalOptions:
			if a.menuOpen && a.gameMenu != nil {
				a.gameMenu.Draw(a.sprites, a.font, w, h, a.white)
				a.menuDrawn = true
			}
		case personalParty, personalRaidGrid, personalUnion:
			a.drawPartyPart(window, w, h)
		case layerHUD:
			if a.hud != nil {
				a.hud.DrawPlayer(a.sprites, a.font, a.hudView)
			}
		case layerTarget:
			if !a.targetFrameShown() {
				continue
			}
			if a.hud != nil {
				a.hud.DrawTarget(a.sprites, a.font, a.hudView)
			}
			a.drawTargetEffects(w, h)
		case layerMinimap:
			a.drawMinimap(w, h, false)
		case layerQuickPotions:
			a.drawQuickPotions(w, h)
		case layerRevolver:
			a.drawRevolver(w, h)
		case layerBar0, layerBar1, layerBar2:
			if a.actionBar != nil {
				a.drawActionBarAt(int(window)-layerBar0, &slots, w, h)
			}
		}
	}
	if a.actionBar != nil {
		a.queueActionTooltip(w, h)
	}
}

// stackInput is the input for one stacked window of an update that handles
// several: where another stacked entry is in front, the pointer is moved
// away so the press goes to that one.
func (a *App) stackInput(in *platform.Input, window uint8, w, h int) *platform.Input {
	if top := a.topPersonalAt(in.MouseX, in.MouseY, w, h); top < 0 || top == int(window) {
		return in
	}
	hidden := *in
	hidden.MouseX, hidden.MouseY = -1<<20, -1<<20
	return &hidden
}
