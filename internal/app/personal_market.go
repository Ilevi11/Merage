package app

import (
	"fmt"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/itemtype"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type marketDialog struct {
	op     proto.Opcode
	index  uint8
	item   proto.InventoryItem
	price  uint32
	seller uint32
}

type personalMarketView struct {
	selected int
	title    ui.TextField
	caret    ui.ChatCaret
	editing  bool
	dialog   marketDialog
	pending  proto.Opcode
	deadline float64
	purchase marketDialog
	// held is the buyer's listing picked up from the window (0x4ed35f),
	// confirming the purchase dialog after the quantity (0x4ed1ba).
	held       int
	confirming bool
}

func (v *personalMarketView) modal() bool { return v.editing || v.dialog.op != 0 }

func (a *App) personalMarketOpen() bool {
	return a.personalMarketUI != nil && a.state != nil && (a.state.MyShop.Phase != proto.MyShopInactive || a.state.ShopView.Open)
}

func (a *App) sendPersonalMarket(p []byte) {
	if a.world == nil || a.personalMarket.pending != 0 {
		return
	}
	if err := a.world.Send(p); err != nil {
		a.backToLoginID(12160)
		return
	}
	a.personalMarket.pending, a.personalMarket.deadline = proto.Op(p), a.clock+8
}

func (a *App) setupPersonalMarket() {
	if a.personalMarketUI == nil || a.state.Exchange.Active || a.state.ShopView.Open {
		return
	}
	if a.state.MyShop.Phase == proto.MyShopInactive {
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopBegin).Bytes())
	} else {
		a.inventory.open = true
	}
}

func (a *App) viewPersonalMarket(id uint32) {
	if a.canViewPersonalMarket(id) {
		a.sendPersonalMarket(proto.MyShopEnterPacket(id))
	}
}

func (a *App) personalMarketSeller(id uint32) *game.Entity {
	if a.state.Self.Dead || a.state.Exchange.Active || a.state.MyShop.Phase != proto.MyShopInactive || id == a.state.SelfID {
		return nil
	}
	e := a.state.Entities[id]
	if e == nil || e.Kind != game.KindUser || e.Dead || e.ShopTitle == "" {
		return nil
	}
	if a.state.MapID != 42 && e.Shape != nil && e.Shape.Faction <= 1 && e.Shape.Faction != a.state.Faction.Faction {
		return nil
	}
	return e
}

func (a *App) canViewPersonalMarket(id uint32) bool {
	e := a.personalMarketSeller(id)
	if e == nil {
		return false
	}
	x, z := a.state.Self.X, a.state.Self.Z
	if a.wv != nil {
		x, z = a.wv.pos[0], a.wv.pos[2]
	}
	dx, dz := x-e.X, z-e.Z
	return dx*dx+dz*dz <= proto.MyShopReach*proto.MyShopReach
}

func (a *App) interactPersonalMarket(id uint32) bool {
	if a.world == nil || a.wv == nil || a.personalMarketSeller(id) == nil {
		return false
	}
	if a.personalMarket.pending != 0 || a.state.ShopView.Open && a.state.ShopView.Seller == id {
		return true
	}
	inReach := a.canViewPersonalMarket(id)
	v := a.wv
	if !inReach && (a.state.CompulsionSource != 0 || a.state.Self.Sitting || v.sitPending) {
		return true
	}
	if !a.abandonAttack() {
		return true
	}
	v.travel, v.autoRun, v.travelEffect = false, false, nil
	v.approachTarget, v.approachSkill = 0, nil
	v.approachInteract, v.approachLoot = false, false
	if inReach {
		a.viewPersonalMarket(id)
	} else {
		v.approachTarget, v.approachInteract = id, true
		a.updateActionApproach(&platform.Input{})
	}
	return true
}

// A destination click beside a seller counts as a shop interaction.
func (a *App) personalMarketAt(point render.V3) uint32 {
	const clickRadius = 2
	best, seller := float32(clickRadius*clickRadius), uint32(0)
	for id := range a.state.ShopSigns {
		e := a.personalMarketSeller(id)
		if e == nil {
			continue
		}
		pos := a.visualEntityPosition(e)
		delta := pos.Sub(point)
		dist := delta.Dot(delta)
		if (dist < best || dist == best && (seller == 0 || id < seller)) &&
			a.wv.world.SegmentVisible(point.Add(render.V3{0, .5, 0}), pos.Add(render.V3{0, .5, 0})) {
			best, seller = dist, id
		}
	}
	return seller
}

func (a *App) personalMarketNotice(id int, args map[string]string) {
	a.systemMessage(7, id, args)
}

func (a *App) confirmedPersonalMarket(op proto.Opcode) {
	v := &a.personalMarket
	if op == v.pending {
		v.pending = 0
	}
	s, buyer := a.state.MyShop, a.state.ShopView
	switch op {
	case proto.MyShopBegin:
		switch s.BeginResult {
		case proto.MyShopBeginOK:
			*v = personalMarketView{selected: -1, held: -1, title: ui.TextField{Max: proto.MyShopTitleBytes}}
			a.inventory.open = true
			if a.personalMarketUI != nil {
				a.personalMarketUI.CancelHeld()
			}
		case proto.MyShopBeginWrongMap:
			a.personalMarketNotice(12403, nil)
		default:
			a.personalMarketNotice(12162, nil)
		}
	case proto.MyShopOpen:
		v.editing = false
		a.personalMarketNotice(409, nil)
	case proto.MyShopStop:
		a.personalMarketNotice(410, nil)
	case proto.MyShopCancel:
		*v = personalMarketView{selected: -1, held: -1}
		a.personalMarketNotice(410, nil)
	case proto.MyShopEnter:
		if buyer.EnterResult == proto.MyShopEnterOK {
			*v = personalMarketView{selected: -1, held: -1}
			a.inventory.open = true
			if a.personalMarketUI != nil {
				a.personalMarketUI.CancelHeld()
			}
		} else if buyer.EnterResult == proto.MyShopEnterFull {
			a.personalMarketNotice(12163, nil)
		} else {
			a.personalMarketNotice(12164, nil)
		}
	case proto.MyShopSold:
		name := a.personalMarketItemName(s.SoldItem)
		gold := fmt.Sprint(s.SoldGold)
		a.personalMarketNotice(412, map[string]string{"p": fmt.Sprintf("%d × %s", s.SoldCount, name), "b": gold})
	case proto.MyShopBuy:
		buy := v.purchase
		v.purchase = marketDialog{}
		switch buyer.BuyResult {
		case proto.MyShopBuyOK:
			name := a.personalMarketItemName(buy.item)
			gold := fmt.Sprint(uint64(buy.price) * uint64(buy.item.Count))
			a.personalMarketNotice(415, map[string]string{"p": fmt.Sprintf("%d × %s", buy.item.Count, name), "b": gold})
		case proto.MyShopBuyNoMoney:
			a.personalMarketNotice(12165, nil)
		case proto.MyShopBuySellerCap:
			a.personalMarketNotice(469, nil)
		case proto.MyShopBuyNoRoom:
			a.personalMarketNotice(406, nil)
		default:
			a.personalMarketNotice(413, nil)
		}
	case proto.MyShopClosed:
		*v = personalMarketView{selected: -1, held: -1}
		a.personalMarketNotice(447, nil)
	case proto.MyShopLeave:
		*v = personalMarketView{selected: -1, held: -1}
	}
	if v.selected >= 0 && (op == proto.MyShopRemove && !s.Slots[v.selected].Used || op == proto.MyShopStock && !buyer.Present[v.selected]) {
		v.selected = -1
	}
}

func (a *App) personalMarketItemName(item proto.InventoryItem) string {
	if item.Type != 0 && (a.arc != nil || a.items != nil) {
		if d := a.itemsItem(item.Type, item.TypeID); d != nil {
			return d.Name
		}
	}
	return a.tr(5289)
}

func (a *App) personalMarketTimeout() bool {
	v := &a.personalMarket
	if v.pending == 0 || a.clock < v.deadline {
		return false
	}
	if v.pending == proto.MyShopBuy {
		a.backToLoginID(12161)
		return true
	}
	v.pending = 0
	a.personalMarketNotice(12166, nil)
	return false
}

func (a *App) updatePersonalMarket(in *platform.Input, w, h int) bool {
	if !a.personalMarketOpen() {
		return false
	}
	v := &a.personalMarket
	if a.state.ShopView.Open {
		return a.updatePersonalMarketBuyer(in, w, h)
	}
	x, y := a.personalMarketUI.Origin(w, h)
	capture := panelPointer(in, x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	if v.pending != 0 {
		return capture
	}
	if in.RightPressed && a.state.MyShop.Phase == proto.MyShopSetup {
		if i := ui.PersonalMarketCellAt(in.MouseX-x, in.MouseY-y); i >= 0 && a.state.MyShop.Slots[i].Used {
			a.sendPersonalMarket(proto.MyShopRemovePacket(uint8(i)))
			return true
		}
	}
	selling := a.state.MyShop.Phase == proto.MyShopSelling
	switch action := a.personalMarketUI.Update(in, w, h, selling, false); {
	case action == ui.PersonalMarketClose:
		// 0x4ec6a1: the close button stops the sale and ends the market.
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopCancel).Bytes())
		return true
	case action == ui.PersonalMarketCancel:
		// 0x59bee0: Cancel stops selling and returns to setup.
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopStop).Bytes())
		return true
	case selling:
		return capture
	default:
		return a.personalMarketSetupAction(action, w, h) || capture
	}
}

func (a *App) personalMarketSetupAction(action, w, h int) bool {
	v := &a.personalMarket
	switch action {
	case ui.PersonalMarketMessage:
		v.caret.End(v.title.Text)
		v.editing = true
	case ui.PersonalMarketToggle:
		if strings.TrimSpace(v.title.Text) == "" {
			a.personalMarketNotice(10001, nil)
			return true
		}
		for _, item := range a.state.MyShop.Slots {
			if item.Used {
				a.sendPersonalMarket(proto.MyShopOpenPacket(strings.TrimSpace(v.title.Text)))
				return true
			}
		}
		a.personalMarketNotice(10002, nil)
	default:
		if action < 0 || action >= proto.MyShopSlots || !a.state.MyShop.Slots[action].Used {
			return false
		}
		entry := a.state.MyShop.Slots[action]
		v.selected = action
		v.dialog = marketDialog{op: proto.MyShopPrice, index: uint8(action), item: entry.Item}
		a.marketPrice.Open(w, h, entry.Price)
	}
	return true
}

func (a *App) dropPersonalMarketItem(in *platform.Input, w, h int) bool {
	if a.personalMarketUI == nil || a.state.MyShop.Phase != proto.MyShopSetup || !in.Clicked || !(a.inventory.dragging || a.inventory.selected) {
		return false
	}
	x, y := a.personalMarketUI.Origin(w, h)
	index := ui.PersonalMarketCellAt(in.MouseX-x, in.MouseY-y)
	if index < 0 {
		return false
	}
	key := a.inventory.source
	a.inventory.cancelItemPointer()
	v := &a.personalMarket
	if v.pending != 0 || a.inventory.pending {
		return true
	}
	item, ok := a.state.Inventory[key]
	if key[0] == 0 {
		a.personalMarketNotice(444, nil)
	} else if !ok || item.Count == 0 || itemtype.Real(item.Type) == 27 {
		a.personalMarketNotice(443, nil)
	} else if a.state.MyShop.Slots[index].Used {
		a.personalMarketNotice(445, nil)
	} else {
		for _, listed := range a.state.MyShop.Slots {
			if listed.Used && key == [2]uint8{listed.Bag, listed.Slot} {
				a.personalMarketNotice(446, nil)
				return true
			}
		}
		item.Bag, item.Slot = key[0], key[1]
		v.dialog = marketDialog{op: proto.MyShopAdd, index: uint8(index), item: item}
		a.marketPrice.OpenEmpty(w, h)
	}
	return true
}

func (a *App) updatePersonalMarketModal(in *platform.Input, w, h int) bool {
	v := &a.personalMarket
	if !a.personalMarketOpen() || a.state.Self.Dead {
		v.editing, v.dialog = false, marketDialog{}
		return false
	}
	if v.editing {
		x, y := a.personalMarketUI.Origin(w, h)
		if in.Pressed && !pointInside(in, x+16, y+62, 158, 57) {
			v.editing = false
			return false
		}
		if in.HasKey(platform.KeyEnter) || in.HasKey(platform.KeyEscape) {
			v.editing = false
			return true
		}
		v.title.EditAt(in, &v.caret)
		runes := []rune(v.title.Text)
		if len(runes) > proto.MyShopTitleMax {
			v.title.Text = string(runes[:proto.MyShopTitleMax])
			v.caret.End(v.title.Text)
		}
		return true
	}
	d := v.dialog
	switch d.op {
	case proto.MyShopBuy:
		b := &a.state.ShopView
		entry := b.Items[d.index]
		if !b.Open || b.Seller != d.seller || !b.Present[d.index] || entry.Price != d.price || entry.Item.Type != d.item.Type || entry.Item.TypeID != d.item.TypeID {
			v.dialog, v.confirming = marketDialog{}, false
			a.marketConfirm.Visible = false
			a.personalMarketNotice(413, nil)
			return true
		}
		limit := personalMarketBuyLimit(entry.Item.Count, entry.Price, a.state.Details.Money)
		if limit == 0 || v.confirming && int(d.item.Count) > limit {
			notice := 12165
			if entry.Item.Count == 0 || v.confirming && d.item.Count > entry.Item.Count {
				notice = 413
			}
			v.dialog, v.confirming = marketDialog{}, false
			a.marketConfirm.Visible = false
			a.personalMarketNotice(notice, nil)
			return true
		}
		if v.confirming {
			result := a.marketConfirm.Update(in, w, h)
			if result == ui.MessageNone {
				return true
			}
			v.dialog, v.confirming = marketDialog{}, false
			if result == ui.MessageOK {
				v.purchase = d
				a.sendPersonalMarket(proto.MyShopBuyPacket(d.index, uint8(d.item.Count)))
			}
			return true
		}
		a.quantityUI.SetLimit(limit)
		count := a.quantityUI.Update(in)
		if count == 0 {
			return true
		}
		if count < 0 {
			v.dialog = marketDialog{}
			return true
		}
		v.dialog.item.Count = uint16(count)
		a.confirmPersonalMarketPurchase()
	case proto.MyShopAdd, proto.MyShopPrice:
		price, done, cancel := a.marketPrice.Update(in)
		if !done {
			return true
		}
		if !cancel && price > proto.MyShopPriceMax {
			a.personalMarketNotice(468, nil) // 0x51224a
			return true
		}
		if !cancel && price == 0 {
			a.personalMarketNotice(12167, nil)
			return true
		}
		v.dialog = marketDialog{}
		if cancel || a.state.MyShop.Phase != proto.MyShopSetup {
			return true
		}
		listing := a.state.MyShop.Slots[d.index]
		if d.op == proto.MyShopAdd {
			if !listing.Used && a.state.Inventory[[2]uint8{d.item.Bag, d.item.Slot}] == d.item {
				a.sendPersonalMarket(proto.MyShopAddPacket(d.index, d.item.Bag, d.item.Slot, uint32(price)))
			}
		} else if listing.Used && listing.Item == d.item {
			a.sendPersonalMarket(proto.MyShopPricePacket(d.index, uint32(price)))
		}
	}
	return d.op != 0
}

// Buyers use the market window without Open Market (0x4ec0d0, 0x4ecf70):
// an item is picked up from its cell and dropped on the inventory; stacks
// ask for a quantity (0x426b30) and every purchase asks for confirmation
// with SysMsg 839 before 0x230d.
func (a *App) updatePersonalMarketBuyer(in *platform.Input, w, h int) bool {
	v := &a.personalMarket
	x, y := a.personalMarketUI.Origin(w, h)
	capture := panelPointer(in, x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	if v.pending != 0 {
		return capture
	}
	switch a.personalMarketUI.Update(in, w, h, true, true) {
	case ui.PersonalMarketClose, ui.PersonalMarketCancel:
		v.held = -1
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopLeave).Bytes())
		return true
	}
	b := &a.state.ShopView
	if in.Pressed && v.held < 0 {
		if cell := ui.PersonalMarketCellAt(in.MouseX-x, in.MouseY-y); cell >= 0 && b.Present[cell] {
			v.held = cell
			return true
		}
	}
	if v.held >= 0 && in.Clicked {
		cell := v.held
		v.held = -1
		ix, iy := a.inventoryUI.Origin(w, h)
		if a.inventory.open && pointInside(in, ix, iy, ui.InventoryWidth, ui.InventoryHeight) && b.Present[cell] {
			entry := b.Items[cell]
			limit := personalMarketBuyLimit(entry.Item.Count, entry.Price, a.state.Details.Money)
			if limit == 0 {
				a.personalMarketNotice(12165, nil)
				return true
			}
			v.selected = cell
			v.dialog = marketDialog{op: proto.MyShopBuy, index: entry.Index, price: entry.Price, item: entry.Item, seller: b.Seller}
			if entry.Item.Count > 1 {
				a.quantityUI.OpenWithValue(in.MouseX, in.MouseY, w, h, limit, 1)
			} else {
				a.confirmPersonalMarketPurchase()
			}
		}
		return true
	}
	return capture || v.held >= 0
}

func personalMarketBuyLimit(stock uint16, price, balance uint32) int {
	if price == 0 {
		return 0
	}
	return int(min(uint32(stock), min(balance, proto.MoneyCap)/price))
}

// confirmPersonalMarketPurchase shows the total for the selected units.
func (a *App) confirmPersonalMarketPurchase() {
	v := &a.personalMarket
	d := v.dialog
	name := a.personalMarketItemName(d.item)
	total := ui.GoldAmountText(uint64(d.price) * uint64(d.item.Count))
	text := a.msg.Format(12406, map[string]string{"v": fmt.Sprint(d.item.Count), "i": name, "b": total})
	v.confirming = true
	a.marketConfirm.OpenMarkup(strings.ReplaceAll(text, `\n`, "\n"), true, a.font)
}
