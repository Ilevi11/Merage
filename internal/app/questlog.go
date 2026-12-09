package app

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/npcquest"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type questLogView struct {
	open     bool
	selected uint16
	offset   int
	confirm  uint16
}

// Rapture sends whole remaining minutes, rounded down. Keep an upper bound
// rather than displaying a fabricated seconds-accurate countdown.
func (a *App) questTimeHint(def sdata.Quest, q proto.ActiveQuest) string {
	limit := npcquest.Deadline(def.MaxMinutes, def.TickKeep)
	if limit == 0 {
		return ""
	}
	var seconds float64
	if at, ok := a.questStartedAt[q.ID]; ok {
		seconds = limit.Seconds() - time.Since(at).Seconds()
	} else if at, ok := a.questSnapshotAt[q.ID]; ok {
		seconds = float64(uint32(q.MinutesLeft)+1)*60 - time.Since(at).Seconds()
	} else {
		return ""
	}
	if seconds <= 0 {
		return a.tr(12380)
	}
	return a.msg.Format(12310, map[string]string{"v": fmt.Sprint(int(math.Ceil(seconds / 60)))})
}

func (a *App) questIDs() []uint16 {
	ids := make([]uint16, 0, len(a.state.Quests))
	for id := range a.state.Quests {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
func (a *App) toggleQuestLog() {
	a.playUISound("ui_window.ogg")
	v := &a.questLog
	v.open = !v.open
	if !v.open {
		return
	}
	if err := a.loadQuests(); err != nil {
		v.open = false
		a.questMessageID(12150)
		return
	}
	a.raisePersonal(personalQuest)
}

func (a *App) updateQuestLog(in *platform.Input, w, h int) bool {
	if a.questUI == nil || a.questConfirm == nil {
		return false
	}
	v := &a.questLog
	if a.questItemOffer.id != 0 {
		a.updateItemQuest(in, w, h)
		return true
	}
	if a.questConfirm.Visible {
		result := a.questConfirm.Update(in, w, h)
		if result == ui.MessageOK {
			if _, ok := a.state.Quests[v.confirm]; ok {
				if err := a.world.Send(proto.QuestAbandonPacket(v.confirm)); err != nil {
					a.backToLoginID(12174)
				}
			}
		}
		return true
	}
	for _, r := range in.Chars {
		if (r == 'u' || r == 'U') && !(a.inventory.open && a.inventory.selected) {
			a.toggleQuestLog()
			return true
		}
	}
	if !v.open {
		return false
	}
	if in.CloseOnEscape() {
		v.open = false
		return true
	}
	ids := a.questIDs()
	previous := v.selected
	v.offset = min(v.offset, max(0, len(ids)-ui.QuestRows))
	if _, ok := a.state.Quests[v.selected]; !ok {
		v.selected = 0
		if len(ids) > 0 {
			v.selected = ids[0]
		}
	}
	row, offset, close, quit := a.questUI.Update(in, w, h, len(ids), v.offset, v.selected != 0)
	v.offset = offset
	if row >= 0 {
		v.selected = ids[row]
		a.showQuestTracker(v.selected, w, h)
		a.playUI() // 0x4ffb00 plays sound 0x1e (ui_button001) on a row press
	}
	if previous != v.selected {
		a.questUI.ResetDescriptionScroll()
	}
	if close {
		v.open = false
		return true
	}
	if quit && v.selected != 0 {
		v.confirm = v.selected
		a.questItemOffer = itemQuestOffer{}
		a.questConfirm.Open(a.msg.Format(12381, map[string]string{"v": a.questName(v.selected)}), true)
		return true
	}
	x, y := a.questUI.Origin(w, h)
	return panelPointer(in, x, y, ui.QuestWidth, ui.QuestHeight)
}
func questText(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '{' {
			inTag = true
			continue
		}
		if r == '}' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteRune(r)
		}
	}
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(b.String(), "\r\n", "\n"), "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" || len(lines) > 0 && lines[len(lines)-1] != "" {
			lines = append(lines, line)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// Item hand-in checks current bag contents; the server's counters track
// pickups and may be larger after an item is spent or moved to storage.
func (a *App) questObjective(def sdata.Quest, q proto.ActiveQuest) string {
	var lines []string
	switch def.EndType {
	case 1:
		for i, item := range def.FarmItems {
			if item.Type == 0 || item.Count == 0 {
				continue
			}
			name := a.msg.Format(12299, map[string]string{"v": fmt.Sprint(item.Type), "v2": fmt.Sprint(item.ID)})
			if a.arc != nil || a.items != nil {
				if d := a.itemsItem(item.Type, item.ID); d != nil {
					name = d.Name
				}
			}
			count := int(q.Counters[i])
			label := "collected"
			if a.state.InventoryReady {
				count = 0
				label = "in bags"
				for key, it := range a.state.Inventory {
					if key[0] >= 1 && key[0] <= 5 && it.Type == item.Type && it.TypeID == item.ID {
						count += int(it.Count)
					}
				}
			}
			lines = append(lines, fmt.Sprintf("%s: %d / %d (%s)", name, count, item.Count, label))
		}
	case 2:
		for i, id := range def.MobIDs {
			if id == 0 || def.MobCounts[i] == 0 {
				continue
			}
			name := a.msg.Format(12311, map[string]string{"v": fmt.Sprint(id)})
			if a.assets != nil {
				if m, err := a.assets.MonsterDefinition(id); err == nil && m.Name != "" {
					name = m.Name
				}
			}
			lines = append(lines, fmt.Sprintf("%s: %d / %d", name, q.Counters[i], def.MobCounts[i]))
		}
	case 3:
		lines = append(lines, a.msg.Format(12312, map[string]string{"v": fmt.Sprint(q.Counters[0]), "v2": fmt.Sprint(def.PVPKills)}))
	}
	if def.EndNPCType != 0 {
		name := a.npcDefs[sdata.NPCKey{Type: def.EndNPCType, ID: def.EndNPCID}].Name
		if name == "" {
			name = a.msg.Format(12313, map[string]string{"v": fmt.Sprint(def.EndNPCType), "v2": fmt.Sprint(def.EndNPCID)})
		}
		if def.EndType == 0 {
			lines = append(lines, "Speak with "+name)
		} else {
			lines = append(lines, "Return to "+name)
		}
	}
	if len(lines) == 0 {
		return fmt.Sprintf("Progress: %d / %d / %d", q.Counters[0], q.Counters[1], q.Counters[2])
	}
	return strings.Join(lines, "\n")
}
func (a *App) drawQuestLog(w, h int) {
	if a.questUI == nil || !a.questLog.open {
		return
	}
	x, y := a.questUI.Origin(w, h)
	a.clearTooltipUnderPanel(x, y, ui.QuestWidth, ui.QuestHeight)
	ids := a.questIDs()
	names := make([]string, len(ids))
	a.questUI.Ready = make([]bool, len(ids))
	selected := -1
	for i, id := range ids {
		names[i] = a.questName(id)
		if id > 0 && int(id) <= len(a.questDefs) {
			a.questUI.Ready[i] = a.questObjectivesReady(a.questDefs[id-1], a.state.Quests[id])
		}
		if id == a.questLog.selected {
			selected = i
		}
	}
	var title, description, objective string
	a.questUI.ObjectiveItems = nil
	if selected >= 0 {
		id := ids[selected]
		title = a.questName(id)
		q := a.state.Quests[id]
		objective = fmt.Sprintf("Progress: %d / %d / %d", q.Counters[0], q.Counters[1], q.Counters[2])
		if int(id) <= len(a.questDefs) {
			def := a.questDefs[id-1]
			description = questText(def.Summary)
			if description == "" {
				description = questText(def.Descriptions[0])
			}
			objective = a.questObjective(def, q)
			first := 0
			if hint := a.questTimeHint(def, q); hint != "" {
				objective = hint + "\n" + objective
				first = 1
			}
			a.setObjectiveItems(def, first)
		}
	}
	if a.questUI.GX {
		a.drawQuestFrame(w, h, len(names), a.questLog.offset, selected, a.questUI.Ready)
	}
	a.questUI.Draw(a.sprites, a.font, w, h, names, a.questLog.offset, selected, title, description, objective)
	if i := a.questUI.ObjectiveHover(); i >= 0 && selected >= 0 && int(ids[selected]) <= len(a.questDefs) {
		item := a.questDefs[ids[selected]-1].FarmItems[i]
		if d := a.itemsItem(item.Type, item.ID); d != nil {
			a.drawItemDetails(d, nil, uint16(item.Count), 0, 0, w, h, "")
		}
	}
}

// setObjectiveItems marks the "required item" objective lines (EndType 1)
// so the journal draws each item's icon beside it, with its tooltip on hover.
// first is the line of the first objective after an optional time hint.
func (a *App) setObjectiveItems(def sdata.Quest, first int) {
	if def.EndType != 1 {
		return
	}
	a.questUI.ObjectiveItems = map[int]int{}
	line := first
	for i, item := range def.FarmItems {
		if item.Type == 0 || item.Count == 0 {
			continue
		}
		if a.itemsItem(item.Type, item.ID) != nil {
			a.questUI.ObjectiveItems[line] = i
		}
		line++
	}
	a.questUI.DrawObjectiveIcon = func(i, x, y int) {
		if i < len(def.FarmItems) {
			if d := a.itemsItem(def.FarmItems[i].Type, def.FarmItems[i].ID); d != nil {
				a.drawItemIcon(d, x, y, 16, [4]float32{1, 1, 1, 1})
			}
		}
	}
}

// This changes only the journal icon. Hand-in and rewards stay server-owned.
func (a *App) questObjectivesReady(def sdata.Quest, q proto.ActiveQuest) bool {
	switch def.EndType {
	case 0:
		return true
	case 1:
		for i, item := range def.FarmItems {
			if item.Type == 0 || item.Count == 0 {
				continue
			}
			count := int(q.Counters[i])
			if a.state.InventoryReady {
				count = 0
				for key, it := range a.state.Inventory {
					if key[0] >= 1 && key[0] <= 5 && it.Type == item.Type && it.TypeID == item.ID {
						count += int(it.Count)
					}
				}
			}
			if count < int(item.Count) {
				return false
			}
		}
		return true
	case 2:
		for i, id := range def.MobIDs {
			if id != 0 && q.Counters[i] < def.MobCounts[i] {
				return false
			}
		}
		return true
	case 3:
		return q.Counters[0] >= def.PVPKills
	}
	return false
}
