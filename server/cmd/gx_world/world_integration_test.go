//go:build integration

// Run with: go test -tags integration ./cmd/gx_world
// Uses a disposable SQLite runtime copy. Plays a synthetic client on
// test account 10: faction, create, select, map load, move, /town, logout,
// delete. The character it creates is removed at the end.
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/config"
	"github.com/Spelunkern/Shaiya-GX/server/internal/crypto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/logx"
	"github.com/Spelunkern/Shaiya-GX/server/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
	"github.com/Spelunkern/Shaiya-GX/server/internal/session"
	"github.com/Spelunkern/Shaiya-GX/server/internal/world"
)

var testRunRoot string
var shutdownWorld func()

// Integration tests always run on a private database/filesystem snapshot.
func TestMain(m *testing.M) {
	root, err := filepath.Abs("../..")
	if err != nil {
		panic(err)
	}
	testRunRoot, err = os.MkdirTemp("", "rapture-world-tests-")
	if err != nil {
		panic(err)
	}
	os.Setenv("RAPTURE_DB_PATH", filepath.Join(testRunRoot, "rapture.sqlite"))
	os.Setenv("RAPTURE_DB_SEED", filepath.Join(root, "data", "rapture.sqlite"))
	os.Setenv("RAPTURE_DATA_DIR", filepath.Join(root, "data"))
	code := m.Run()
	if shutdownWorld != nil {
		shutdownWorld()
	}
	db.Close()
	os.RemoveAll(testRunRoot)
	os.Exit(code)
}

const testAccount = 10

type client struct {
	t        *testing.T
	conn     net.Conn
	send     *crypto.AESCTR
	recv     *crypto.AESCTR
	expanded bool
}

func (c *client) write(payload []byte) {
	c.t.Helper()
	frame := append([]byte{byte(len(payload) + 2), byte((len(payload) + 2) >> 8)}, c.send.Transform(payload)...)
	if _, err := c.conn.Write(frame); err != nil {
		c.t.Fatal(err)
	}
}

// read returns the next decoded payload, or nil after the timeout.
func (c *client) read(timeout time.Duration) []byte {
	c.conn.SetReadDeadline(time.Now().Add(timeout))
	head := make([]byte, 2)
	if _, err := io.ReadFull(c.conn, head); err != nil {
		return nil
	}
	frame := make([]byte, int(head[0])|int(head[1])<<8)
	if _, err := io.ReadFull(c.conn, frame[2:]); err != nil {
		c.t.Fatal(err)
	}
	if c.expanded {
		return crypto.ExpandedXOR(frame[2:])
	}
	return c.recv.Transform(frame[2:])
}

func op(p []byte) packet.Opcode { v, _ := packet.U16(p); return packet.BaseOpcode(v) }

// until reads payloads until one has the wanted opcode.
func (c *client) until(want packet.Opcode, seen map[packet.Opcode]int) []byte {
	c.t.Helper()
	return c.untilWithin(want, seen, 10*time.Second)
}

func (c *client) untilWithin(want packet.Opcode, seen map[packet.Opcode]int, timeout time.Duration) []byte {
	c.t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		p := c.read(time.Until(deadline))
		if p == nil {
			c.t.Fatalf("timed out waiting for 0x%04X (seen %v)", uint16(want), seen)
		}
		seen[op(p)]++
		if op(p) == want {
			return p
		}
	}
}

func msg(o packet.Opcode, body ...byte) []byte {
	return append([]byte{byte(o), byte(o >> 8)}, body...)
}

var (
	setupOnce sync.Once
	worldAddr string
)

// setupWorld starts one in-process world server for all tests.
func setupWorld(t *testing.T) string {
	t.Helper()
	setupOnce.Do(func() {
		os.Chdir(testRunRoot)
		config.LoadRuntimeEnv()
		logger, err := logx.New("gx_world_test")
		if err != nil {
			panic(err)
		}
		if err := db.Open(db.UserData, db.GameData, db.GameDefs); err != nil {
			panic(err)
		}
		if _, err := db.Definitions(); err != nil {
			panic(err)
		}
		if err := world.LoadGameConfig(logger); err != nil {
			panic(err)
		}
		if err := world.LoadGuilds(logger); err != nil {
			panic(err)
		}
		if err := world.LoadSvmaps(logger); err != nil {
			panic(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		engine := world.StartSweeps(ctx, logger, cancel)
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			panic(err)
		}
		done := make(chan struct{})
		policy, err := config.Network("world")
		if err != nil {
			panic(err)
		}
		go func() {
			defer close(done)
			netx.Serve(ctx, listener, policy.Connections, policy.PerIP, func(conn net.Conn) { world.Serve(ctx, conn, logger, logger.Tagged("test")) }, netx.NewRateLimiter(4096, policy.Establishments, time.Minute))
		}()
		shutdownWorld = func() { cancel(); <-done; engine.Close(); logger.Close() }

		worldAddr = listener.Addr().String()
	})
	if worldAddr == "" {
		t.Fatal("world setup failed")
	}
	return worldAddr
}

// connect performs the handshake for an account.
func connect(t *testing.T, account uint32) *client {
	t.Helper()
	// A previous test's session for the account may still be closing.
	time.Sleep(time.Second)
	return connectWorld(t, account)
}

func connectWorld(t *testing.T, account uint32) *client {
	t.Helper()
	var material [32]byte
	rand.Read(material[:])
	address := setupWorld(t)
	identity := session.NewIdentity()
	if err := session.Save(session.Handoff{Identity: identity, AESMaterial: material, UserUID: account, SessionID: session.NewSessionID()}); err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	var key, loginIV [16]byte
	copy(key[:], material[:16])
	copy(loginIV[:], material[16:])
	iv := crypto.DeriveWorldAESIV(loginIV)
	c := &client{t: t, conn: conn, send: crypto.NewAESCTR(key, iv), recv: crypto.NewAESCTR(key, iv)}
	hs := packet.New(packet.GameHandshake)
	hs.U32(account)
	hs.Bytes(identity[:])
	conn.Write(hs.MustFinish())
	return c
}

func TestWorldSessionAgainstSQLite(t *testing.T) {
	c := connect(t, testAccount)
	seen := map[packet.Opcode]int{}
	c.until(packet.GameHandshake, seen)
	c.until(packet.AccountFaction, seen)

	c.write(msg(packet.AccountFaction, 0))
	c.until(packet.AccountFaction, seen)

	name := fmt.Sprintf("GoTest%04d", time.Now().UnixNano()%10000)
	create := msg(packet.CreateCharacter, 4, 0, 1, 1, 1, 1, 0, 0) // slot 4, human fighter
	create = append(create, make([]byte, 19)...)
	copy(create[10:], name)
	c.write(create)
	if r := c.until(packet.CreateCharacter, seen); r[2] != 0 {
		t.Fatalf("create rejected (%d)", r[2])
	}
	c.until(packet.AccountFaction, seen) // end of the refreshed character list
	charID, _, found, err := db.CharacterByName(name)
	if err != nil || !found {
		t.Fatalf("created character not found: %v", err)
	}
	items, _ := db.CharacterItems(charID)
	detail, _ := db.CharacterDetail(testAccount, charID)
	t.Logf("starter items=%d start map=%d pos=(%.1f, %.1f, %.1f)", len(items), detail.MapID, detail.PosX, detail.PosY, detail.PosZ)
	t.Logf("created %s id=%d", name, charID)
	defer func() {
		if ok, err := db.DeleteCharacter(testAccount, charID); !ok || err != nil {
			t.Errorf("cleanup delete failed: %v", err)
		}
		// Remove the rows too, so test runs do not pile up pending deletions.
		pool, _ := db.Pool(db.GameData)
		if _, err := pool.Exec(`DELETE FROM PS_GameData_CharItems WHERE CharID = ?1; DELETE FROM PS_GameData_CharSkills WHERE CharID = ?1;
			DELETE FROM PS_GameData__DeletedChars WHERE CharID = ?1; DELETE FROM PS_GameData_Chars WHERE CharID = ?1`, int32(charID)); err != nil {
			t.Errorf("cleanup purge failed: %v", err)
		}
	}()

	sel := msg(packet.SelectCharacter, 0, 0, 0, 0)
	sel[2], sel[3], sel[4], sel[5] = byte(charID), byte(charID>>8), byte(charID>>16), byte(charID>>24)
	c.write(sel)
	if r := c.until(packet.SelectCharacter, seen); r[2] != 0 {
		t.Fatalf("select failed")
	}
	c.until(packet.CharacterSkillBar, seen)
	c.expanded = true
	c.until(packet.PointStoredItemList, seen)

	c.write(msg(packet.CharacterEnteredMap))
	c.until(packet.CharacterMapTeleport, seen)
	c.until(packet.CharacterMove, seen)

	move := packet.New(packet.CharacterMove)
	move.U8(1)
	move.U16(90)
	move.F32(510)
	move.F32(50)
	move.F32(510)
	m := move.MustFinish()
	c.write(m[2:])

	town := msg(packet.ChatNormal, 6)
	town = append(town, []byte("/town\x00")...)
	started := time.Now()
	c.write(town)
	c.untilWithin(packet.CharacterMapTeleport, seen, 15*time.Second)
	if elapsed := time.Since(started); elapsed < 10*time.Second {
		t.Fatalf("/town teleported before the return timer elapsed: %v", elapsed)
	}

	c.write(msg(packet.Ping))
	c.until(packet.Ping, seen)

	c.write(msg(packet.Logout))
	c.until(packet.Logout, seen)
	c.expanded = false
	c.until(packet.AccountFaction, seen)

	ch, err := db.CharacterDetail(testAccount, charID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("saved position map=%d (%.1f, %.1f, %.1f); opcodes seen: %v", ch.MapID, ch.PosX, ch.PosY, ch.PosZ, seen)
}

// keepItemQuality restores the character's equipped item qualities when
// the test ends: combat wears them (CUser::QualityDec) and saves the change.
func keepItemQuality(t *testing.T, charID uint32) {
	pool, err := db.Pool(db.GameData)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := pool.Query(`SELECT ItemUID, Quality FROM PS_GameData_CharItems WHERE CharID = ?1 AND Bag = 0`, int32(charID))
	if err != nil {
		t.Fatal(err)
	}
	saved := map[int64]int64{}
	for rows.Next() {
		var uid, q int64
		if rows.Scan(&uid, &q) == nil {
			saved[uid] = q
		}
	}
	rows.Close()
	t.Cleanup(func() {
		for uid, q := range saved {
			pool.Exec(`UPDATE PS_GameData_CharItems SET Quality = ?2 WHERE ItemUID = ?1`, uid, q)
		}
	})
}

func TestWorldTransportDisconnectKeepsCharacterForTenSeconds(t *testing.T) {
	id, uid := newProtocolCharacter(t, 0)
	c, _ := selectProtocolCharacter(t, id, uid)
	player := world.FindPlayerByID(id)
	if player == nil {
		t.Fatal("character is not registered")
	}
	start := time.Now()
	if err := c.conn.Close(); err != nil {
		t.Fatal(err)
	}
	// The player continues to receive queued gameplay updates while disconnected.
	player.QueueGold(19)
	for elapsed := time.Since(start); elapsed < 10*time.Second; elapsed = time.Since(start) {
		if world.FindPlayerByID(id) != player {
			if elapsed < 9900*time.Millisecond {
				t.Fatalf("character left early after %s", elapsed)
			}
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	for world.FindPlayerByID(id) == player && time.Since(start) < 12*time.Second {
		time.Sleep(25 * time.Millisecond)
	}
	if world.FindPlayerByID(id) != nil {
		t.Fatal("character remained registered after the disconnect grace period")
	}
	ch, err := db.CharacterDetail(uid, id)
	if err != nil || ch.Money != 1019 {
		t.Fatalf("character did not save the reward queued during disconnect: gold=%d, err=%v", ch.Money, err)
	}
}
