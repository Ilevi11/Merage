package app

import (
	"strings"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Pressing a market control must reach the control; only blank frame drags.
func TestPersonalMarketControlsNeverStartAWindowDrag(t *testing.T) {
	const w, h = 1024, 768
	for _, buyer := range []bool{false, true} {
		a := inputApp()
		a.personalMarketUI, _ = ui.NewPersonalMarket(inputTextures{})
		if buyer {
			a.state.ShopView.Open, a.state.ShopView.Seller = true, 42
		} else {
			a.state.MyShop.Phase = proto.MyShopSetup
		}
		// A previous frame placed the buttons.
		a.personalMarketUI.Update(&platform.Input{}, w, h, false, buyer)
		x, y := a.personalMarketUI.Origin(w, h)
		cx, cy := ui.PersonalMarketCell(5)
		controls := [][2]int{{cx + 4, cy + 4}, {130, 360}, {170, 10}} // a cell, Cancel, close
		if !buyer {
			controls = append(controls, [2]int{30, 73}, [2]int{30, 360}) // message, Open Market
		}
		for _, c := range controls {
			a.finishWindowDrag()
			a.updateWindowDrag(&platform.Input{MouseX: x + c[0], MouseY: y + c[1], Pressed: true, MouseDown: true}, w, h)
			if a.windowDrag.position != nil {
				t.Fatalf("buyer=%v: control at (%d,%d) started a window drag", buyer, c[0], c[1])
			}
		}
		a.updateWindowDrag(&platform.Input{MouseX: x + 100, MouseY: y + 33, Pressed: true, MouseDown: true}, w, h)
		if a.windowDrag.position != &a.personalMarketUI.Position {
			t.Fatalf("buyer=%v: the blank frame did not drag the market window", buyer)
		}
	}
}

func TestPersonalMarketShowsExactStackTotalAndLimitsPurchaseQuantity(t *testing.T) {
	const w, h = 1024, 768
	const unit, stock = 2_000_000_000, 200
	def := &sdata.Item{Type: 25, TypeID: 1, Name: "Potion"}
	rows := itemDetailLines(def, nil, stock, "Market:2000000000", nil)
	var unitShown, stackShown bool
	for _, row := range rows {
		unitShown = unitShown || row.text == "Price per unit : 2,000,000,000"
		stackShown = stackShown || row.text == "Stack total (200) : 400,000,000,000"
	}
	if !unitShown || !stackShown {
		t.Fatalf("listing omitted exact prices: %v", rows)
	}

	a := inputApp()
	a.personalMarketUI, _ = ui.NewPersonalMarket(inputTextures{})
	a.marketConfirm, _ = ui.NewMessage(inputTextures{})
	a.items = map[sdata.ItemKey]*sdata.Item{{Type: 25, TypeID: 1}: def}
	a.inventory.open = true
	a.personalMarket.held = 0
	a.state.Details.Money = proto.MoneyCap
	a.state.ShopView.Open, a.state.ShopView.Seller = true, 42
	a.state.ShopView.Present[0] = true
	a.state.ShopView.Items[0] = proto.MyShopItem{Price: unit, Item: proto.InventoryItem{Type: 25, TypeID: 1, Count: stock}}
	ix, iy := a.inventoryUI.Origin(w, h)
	a.updatePersonalMarketBuyer(&platform.Input{Clicked: true, MouseX: ix + 15, MouseY: iy + 35}, w, h)
	if a.quantityUI.Value() != 1 || a.personalMarket.confirming {
		t.Fatal("purchase did not start at one unit")
	}
	q := a.quantityUI
	a.updatePersonalMarketModal(&platform.Input{Pressed: true, MouseX: q.X + 40, MouseY: q.Y + 40, Chars: []rune("200")}, w, h)
	if q.Value() != 2 {
		t.Fatalf("quantity = %d, want 2 at the gold cap", q.Value())
	}
	ok := platform.Input{Pressed: true, MouseX: q.X + 35, MouseY: q.Y + 74}
	a.updatePersonalMarketModal(&ok, w, h)
	ok.Pressed, ok.Clicked = false, true
	a.updatePersonalMarketModal(&ok, w, h)
	if !a.personalMarket.confirming || !strings.Contains(a.marketConfirm.Text, "Buy 2 × Potion?") ||
		!strings.Contains(a.marketConfirm.Text, "Total to pay: {c3}4,000,000,000{/c} gold") {
		t.Fatalf("incorrect confirmation: %q", a.marketConfirm.Text)
	}
	a.state.Details.Money--
	a.updatePersonalMarketModal(&platform.Input{}, w, h)
	if a.marketConfirm.Visible || a.personalMarket.dialog.op != 0 {
		t.Fatal("confirmation retained an unaffordable quantity after the balance changed")
	}
}
