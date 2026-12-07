package world

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// GX GM panel commands. Actions on another character run inside that
// character's own session (its tick drains the admin mailbox), so inventory,
// money and the connection are only ever touched by their owner goroutine.
// Structured answers for the in-game panel start with "GXA|" and are not
// shown in chat by the GX client.

func (p *ConnectedPlayer) queueAdmin(f func(*Session)) {
	p.mailMu.Lock()
	p.adminQueue = append(p.adminQueue, f)
	p.mailMu.Unlock()
}

func (p *ConnectedPlayer) takeAdmin() []func(*Session) {
	p.mailMu.Lock()
	defer p.mailMu.Unlock()
	q := p.adminQueue
	p.adminQueue = nil
	return q
}

func (s *Session) tickAdminQueue() {
	if s.player == nil || s.char == nil {
		return
	}
	for _, f := range s.player.takeAdmin() {
		f(s)
	}
	if s.kickReason != "" && s.conn != nil && !s.kickClosing {
		// Let the reason reach the client, then drop the connection.
		s.kickClosing = true
		conn := s.conn
		time.AfterFunc(700*time.Millisecond, func() { conn.Close() })
	}
}

// onTarget runs f in the named character's session (or now, for the GM
// itself) with that session's GM replies forwarded to the issuing GM.
func (s *Session) onTarget(name string, f func(t *Session)) error {
	if s.char != nil && strings.EqualFold(name, s.char.Name) {
		f(s)
		return nil
	}
	p := FindPlayerByName(name)
	if p == nil {
		return fmt.Errorf("%s is not online", name)
	}
	gm := s.player
	who := p.CharacterName
	p.queueAdmin(func(t *Session) {
		t.replySink = func(message string) {
			gm.queueAdmin(func(g *Session) { g.gmReply(message + " [" + who + "]") })
		}
		defer func() { t.replySink = nil }()
		f(t)
	})
	return nil
}

func parseU64(s string, limit uint64) (uint64, bool) {
	n, err := strconv.ParseUint(s, 10, 64)
	return min(n, limit), err == nil
}

func gxaField(s string) string {
	return strings.NewReplacer("|", "/", "~", "-", ";", ",").Replace(s)
}

func (s *Session) handleAdminCommand(command string, args []string, text string) (bool, error) {
	rest := func(from int) string {
		if len(args) <= from {
			return ""
		}
		return strings.Join(args[from:], " ")
	}
	switch command {
	case "/give":
		if len(args) == 3 {
			args = append(args, "1")
		}
		if len(args) != 4 {
			return true, fmt.Errorf("usage: /give charname type id [quantity]")
		}
		n, e := gmNumbers(args[1:], 255, 255, 5*24*255)
		if e != nil {
			return true, fmt.Errorf("usage: /give charname type id [quantity]")
		}
		return true, s.onTarget(args[0], func(t *Session) {
			if err := t.gmGiveItem(uint8(n[0]), uint8(n[1]), int(n[2])); err != nil {
				t.gmReply("GM: " + err.Error())
			}
		})
	case "/money":
		if len(args) != 2 {
			return true, fmt.Errorf("usage: /money charname amount")
		}
		if _, ok := parseU64(args[1], db.MoneyCap); !ok {
			return true, fmt.Errorf("amount must be a non-negative integer")
		}
		return true, s.onTarget(args[0], func(t *Session) {
			if err := t.gmSet([]string{"money", args[1]}); err != nil {
				t.gmReply("GM: " + err.Error())
			}
		})
	case "/points":
		if len(args) != 2 {
			return true, fmt.Errorf("usage: /points charname amount")
		}
		v, ok := parseU64(args[1], 2_000_000_000)
		if !ok {
			return true, fmt.Errorf("amount must be a non-negative integer")
		}
		uid, exact, err := s.accountOf(args[0])
		if err != nil {
			return true, err
		}
		if err := db.SetPoints(uid, uint32(v)); err != nil {
			return true, err
		}
		if p := FindPlayerByName(exact); p != nil {
			p.queueAdmin(func(t *Session) {
				t.points = uint32(v)
				t.send(buildAccountPoints(t.points), "0x2601 account points")
			})
		}
		s.gmReply(fmt.Sprintf("GM: %s now has %d cash points.", exact, v))
	case "/kick":
		if len(args) < 1 {
			return true, fmt.Errorf("usage: /kick charname [reason]")
		}
		p := FindPlayerByName(args[0])
		if p == nil || p == s.player {
			return true, fmt.Errorf("%s is not online", args[0])
		}
		reason := rest(1)
		p.queueAdmin(func(t *Session) {
			msg := "You were disconnected by a GM."
			if reason != "" {
				msg += " Reason: " + reason
			}
			t.gmReply(msg)
			t.kickReason = "kicked by GM: " + reason
		})
		s.gmReply("GM: kicked " + p.CharacterName + ".")
	case "/ban":
		if len(args) < 1 {
			return true, fmt.Errorf("usage: /ban charname reason")
		}
		reason := rest(1)
		if reason == "" {
			reason = "no reason given"
		}
		uid, exact, err := s.accountOf(args[0])
		if err != nil {
			return true, err
		}
		if s.char != nil && uid == uint32(s.accountID) {
			return true, fmt.Errorf("you cannot ban yourself")
		}
		if err := db.BanAccount(uid, exact, reason, s.char.Name); err != nil {
			return true, err
		}
		if p := FindPlayerByName(exact); p != nil {
			p.queueAdmin(func(t *Session) {
				t.gmReply("Your account was banned. Reason: " + reason)
				t.kickReason = "banned: " + reason
			})
		}
		s.gmReply(fmt.Sprintf("GM: banned %s. Reason: %s", exact, reason))
	case "/unban":
		if len(args) != 1 {
			return true, fmt.Errorf("usage: /unban charname")
		}
		uid, exact, err := s.accountOf(args[0])
		if err != nil {
			return true, err
		}
		if err := db.UnbanAccount(uid); err != nil {
			return true, err
		}
		s.gmReply("GM: unbanned " + exact + ".")
	case "/bans":
		list, err := db.Bans()
		if err != nil {
			return true, err
		}
		var b strings.Builder
		b.WriteString("GXA|bans|")
		for _, e := range list {
			fmt.Fprintf(&b, "%s~%s~%s~%s;", gxaField(e.CharName), gxaField(e.Reason), gxaField(e.By), gxaField(e.At))
		}
		s.gmReply(b.String())
	case "/players":
		var b strings.Builder
		b.WriteString("GXA|players|")
		for _, p := range AllPlayers() {
			ch := p.Snapshot()
			fmt.Fprintf(&b, "%s~%d~%d~%d~%d~%d~%d~%d;", gxaField(p.CharacterName), ch.Level, ch.Class, ch.MapID,
				int(ch.PosX), int(ch.PosZ), p.Faction(), b2i(p.IsAdmin))
		}
		s.gmReply(b.String())
	case "/pinfo":
		if len(args) != 1 {
			return true, fmt.Errorf("usage: /pinfo charname")
		}
		p := s.player
		if !strings.EqualFold(args[0], s.char.Name) {
			p = FindPlayerByName(args[0])
		}
		if p == nil {
			return true, fmt.Errorf("%s is not online", args[0])
		}
		ch := p.Snapshot()
		p.mu.Lock()
		items := append([]db.Item(nil), p.items...)
		p.mu.Unlock()
		var points uint32
		if p.owner != nil {
			points, _ = db.Points(uint32(p.owner.accountID))
		}
		var b strings.Builder
		fmt.Fprintf(&b, "GXA|pinfo|%s~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d~%d|",
			gxaField(p.CharacterName), ch.Level, ch.Class, ch.Race, ch.MapID, int(ch.PosX), int(ch.PosZ),
			ch.Money, points, ch.Str, ch.Dex, ch.Rec, ch.Int, ch.Wis, ch.Luc,
			ch.CurrentHP, ch.MaxHP, ch.MaxMP, ch.MaxSP, ch.Kills, ch.Deaths)
		for _, it := range items {
			fmt.Fprintf(&b, "%d.%d.%d.%d.%d.%d;", it.Bag, it.Slot, it.Type, it.TypeID, it.Count, it.Quality)
		}
		s.gmReply(b.String())
	case "/mmakeat":
		// /mmakeat mobid quantity x z: spawn around a point of the current map.
		if len(args) != 4 {
			return true, fmt.Errorf("usage: /mmakeat mobid quantity x z")
		}
		n, e := gmNumbers(args[:2], 65535, gmMaxSpawn)
		x, ex := strconv.ParseFloat(args[2], 32)
		z, ez := strconv.ParseFloat(args[3], 32)
		if e != nil || ex != nil || ez != nil {
			return true, fmt.Errorf("usage: /mmakeat mobid quantity x z")
		}
		s.spawnCenter = &[2]float32{float32(x), float32(z)}
		defer func() { s.spawnCenter = nil }()
		return true, s.gmSpawn(uint16(n[0]), int(n[1]), 0)
	case "/bossevent":
		// /bossevent [mobid]: awaken a Claudian Hunt boss now.
		var id uint64
		if len(args) == 1 {
			v, err := strconv.ParseUint(args[0], 10, 16)
			if err != nil {
				return true, fmt.Errorf("usage: /bossevent [mobid]")
			}
			id = v
		}
		msg, err := startBossEvent(uint16(id))
		if err != nil {
			return true, err
		}
		s.gmReply("GM: " + msg)
	case "/tp":
		// /tp x z [mapid]: teleport to world coordinates.
		if len(args) != 2 && len(args) != 3 {
			return true, fmt.Errorf("usage: /tp x z [mapid]")
		}
		x, ex := strconv.ParseFloat(args[0], 32)
		z, ez := strconv.ParseFloat(args[1], 32)
		mapID := s.char.MapID
		if len(args) == 3 {
			m, err := strconv.ParseUint(args[2], 10, 16)
			if err != nil {
				return true, fmt.Errorf("usage: /tp x z [mapid]")
			}
			mapID = uint16(m)
		}
		if ex != nil || ez != nil {
			return true, fmt.Errorf("usage: /tp x z [mapid]")
		}
		size, ok := mapSize(s.destinationZone(mapID))
		if !ok || size <= 0 {
			return true, fmt.Errorf("unknown map")
		}
		return true, s.gmMapTeleport(mapID, float32(x)/size, 1-float32(z)/size, false)
	default:
		return false, nil
	}
	return true, nil
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

// accountOf resolves the account of an online or offline character.
func (s *Session) accountOf(name string) (uint32, string, error) {
	if p := FindPlayerByName(name); p != nil && p.owner != nil {
		return uint32(p.owner.accountID), p.CharacterName, nil
	}
	uid, exact, err := db.AccountOfCharacter(name)
	if err != nil {
		return 0, "", fmt.Errorf("no character named %s", name)
	}
	return uid, exact, nil
}
