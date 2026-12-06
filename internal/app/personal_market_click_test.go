package app

import (
	"bufio"
	"bytes"
	"math"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
)

func TestPersonalMarketOpensFromSellerAndNearbyGroundClicks(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conn, err := netx.Dial(listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	a := inputApp()
	a.world = session.NewWorld(conn)
	defer a.world.Close()
	peer, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	wire := bufio.NewReader(peer)

	arc, err := archive.OpenDirectory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	layout := &world.WLD{MapSize: 32, Heights: make([]uint16, 17*17)}
	for i := range layout.Heights {
		layout.Heights[i] = 10000
	}
	a.wv.world, err = scene.LoadWorldPhysics(&scene.Assets{Arc: arc}, layout)
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 512, 512
	const sellerID = 42
	seller := &game.Entity{ID: sellerID, Kind: game.KindUser, X: 16, Z: 20, Shape: &proto.UserShape{}, ShopTitle: "Potions"}
	a.state.Entities[sellerID], a.state.ShopSigns = seller, map[uint32]string{sellerID: seller.ShopTitle}
	a.scene3d = &render.Scene3D{
		View: render.LookAtLH(render.V3{16, 8, 13}, render.V3{16, 0, 20}, render.V3{0, 1, 0}),
		Proj: render.PerspectiveFovLH(math.Pi/4, 1, .1, 100),
	}
	clickAt := func(point render.V3) platform.Input {
		t.Helper()
		x, y, _, ok := projectLabel(point, a.scene3d.View.Mul(a.scene3d.Proj), w, h)
		if !ok {
			t.Fatal("test click outside viewport")
		}
		return platform.Input{Clicked: true, MouseX: x, MouseY: y}
	}
	expectMarketRequest := func() {
		t.Helper()
		if err := peer.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		got, err := netx.ReadFrame(wire)
		if want := proto.MyShopEnterPacket(sellerID); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("market packet = %x, want %x (%v)", got, want, err)
		}
		a.personalMarket.pending = 0
	}

	a.wv.pos = render.V3{16, 0, 15}
	direct := clickAt(render.V3{16, 1, 20})
	a.updateCombat(&direct, w, h)
	expectMarketRequest()
	if direct.Clicked || a.wv.travel {
		t.Fatal("a nearby seller click started another world action")
	}

	a.wv.pos = render.V3{16, 0, 3}
	ground := clickAt(render.V3{17.5, 0, 20})
	a.moveToGround(&ground, w, h)
	if ground.Clicked || !a.wv.travel || a.wv.approachTarget != sellerID || a.personalMarket.pending != 0 {
		t.Fatal("clicking beside a distant seller did not queue a shop approach")
	}
	a.wv.pos = a.wv.destination
	a.updateActionApproach(&platform.Input{})
	expectMarketRequest()
	if a.wv.travel || a.wv.approachTarget != 0 {
		t.Fatal("seller approach kept moving after opening the shop")
	}

	a.wv.pos = render.V3{16, 0, 3}
	direct = clickAt(render.V3{16, 1, 20})
	a.updateCombat(&direct, w, h)
	seller.ShopTitle = ""
	a.updateActionApproach(&platform.Input{})
	if a.wv.travel || a.wv.approachTarget != 0 || a.personalMarket.pending != 0 {
		t.Fatal("closing the shop did not cancel its queued approach")
	}
}
