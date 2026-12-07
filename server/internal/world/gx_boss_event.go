package world

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"sync"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// GX Claudian Hunt: every two hours one of the GX Claudian bosses awakens
// somewhere in its home map and every player is told where. The boss does not
// respawn; whoever lands the killing blow is announced to the world. GMs can
// start a hunt at once with /bossevent [mobid].

const (
	bossEventFirst    = 30 * time.Minute
	bossEventInterval = 2 * time.Hour
	bossEventLifetime = 90 * time.Minute // an unslain boss leaves quietly
)

// claudianBosses maps each GX boss to its home map.
var claudianBosses = map[uint16]uint16{
	5047: 62, 5048: 63, 5050: 68, 5052: 69, 5054: 70, 5055: 71, 5056: 72,
	5057: 74, 5059: 75, 5061: 76, 5062: 77, 5063: 78, 5065: 81,
}

var claudianMapNames = map[uint16]string{
	62: "Kalamus Cave", 63: "Aurizen Ruins", 68: "Skulleron", 69: "Astenes", 70: "Kanos Illium",
	71: "Valdemar Regnum", 72: "Palaion Regnum", 74: "Cryptic One's Throne", 75: "Stable Erde",
	76: "Hypnosis Ruins", 77: "Arcanus Ruins", 78: "Arcanus Ruins 2F", 81: "Greed Valley",
}

var bossEvent struct {
	sync.Mutex
	next    time.Time
	mobID   uint32 // global ID of the living event boss, 0 when none
	mapID   uint16
	name    string
	expires time.Time
}

// gxEventsEnabled switches the automatic GX events (Claudian Hunt, daily
// reward) on. They stay off until the launch events are planned; GMs can
// still start a hunt by hand with /bossevent.
const gxEventsEnabled = false

// tickBossEvent runs from the world sweeps once a second.
func tickBossEvent(now time.Time) {
	if !gxEventsEnabled {
		return
	}
	bossEvent.Lock()
	if bossEvent.next.IsZero() {
		bossEvent.next = now.Add(bossEventFirst)
	}
	due := now.After(bossEvent.next)
	expired := bossEvent.mobID != 0 && now.After(bossEvent.expires)
	if expired {
		bossEvent.mobID = 0
	}
	bossEvent.Unlock()
	if expired {
		broadcastNotice("[Claudian Hunt] The boss vanished back into the shadows.")
	}
	if due {
		bossEvent.Lock()
		bossEvent.next = now.Add(bossEventInterval)
		busy := bossEvent.mobID != 0
		bossEvent.Unlock()
		if !busy && len(AllPlayers()) > 0 {
			if _, err := startBossEvent(0); err != nil {
				logBossEvent("Claudian Hunt: %v", err)
			}
		}
	}
}

var logBossEvent = func(format string, args ...any) {}

// startBossEvent awakens a Claudian boss (a random one when mobID is 0).
func startBossEvent(mobID uint16) (string, error) {
	if mobID == 0 {
		ids := make([]uint16, 0, len(claudianBosses))
		for id := range claudianBosses {
			ids = append(ids, id)
		}
		mobID = ids[rand.IntN(len(ids))]
	}
	mapID, ok := claudianBosses[mobID]
	if !ok {
		return "", fmt.Errorf("%d is not a Claudian boss", mobID)
	}
	md := db.MustDefs().Mobs[mobID]
	if md == nil {
		return "", fmt.Errorf("mob %d is not in the database", mobID)
	}
	sh := shard(mapID)
	sh.mu.Lock()
	n := len(sh.entities.Mobs)
	if n == 0 {
		sh.mu.Unlock()
		return "", fmt.Errorf("map %d has no monsters loaded", mapID)
	}
	var anchor *MapMob
	start := rand.IntN(n)
	for i := 0; i < n; i++ {
		if m := &sh.entities.Mobs[(start+i)%n]; m.CurrentHP > 0 {
			anchor = m
			break
		}
	}
	if anchor == nil {
		sh.mu.Unlock()
		return "", fmt.Errorf("map %d has no living monsters", mapID)
	}
	positions, err := gmSpawnPositions(mapID, anchor.PosX, anchor.PosZ, 1, &sh.entities)
	if err != nil || len(positions) == 0 {
		sh.mu.Unlock()
		return "", fmt.Errorf("no spawn place on map %d", mapID)
	}
	m := NewStaticMob(md, mobID, positions[0][0], positions[0][1], nil, 0)
	m.PosY = anchor.PosY
	if !m.placeOnNavigation(mapID) {
		sh.mu.Unlock()
		return "", fmt.Errorf("no navigable spawn place on map %d", mapID)
	}
	sh.entities.Mobs = append(sh.entities.Mobs, m)
	sh.mu.Unlock()
	for _, p := range PlayersViewing(mapID, m.cell) {
		viewEnter(p, viewMob, m.ID, buildMobEnter(&m, false), "Claudian Hunt boss")
	}
	where := claudianMapNames[mapID]
	if where == "" {
		where = "map " + strconv.Itoa(int(mapID))
	}
	bossEvent.Lock()
	bossEvent.mobID, bossEvent.mapID, bossEvent.name = m.ID, mapID, md.Name
	bossEvent.expires = time.Now().Add(bossEventLifetime)
	bossEvent.Unlock()
	msg := fmt.Sprintf("[Claudian Hunt] %s has awakened in %s (X %d, Z %d)!", md.Name, where, int(m.PosX), int(m.PosZ))
	broadcastNotice(msg)
	return msg, nil
}

// bossEventDeath announces the hunter when the event boss falls.
func bossEventDeath(m *MapMob, killerID uint32) {
	bossEvent.Lock()
	if bossEvent.mobID == 0 || m.ID != bossEvent.mobID {
		bossEvent.Unlock()
		return
	}
	name := bossEvent.name
	bossEvent.mobID = 0
	bossEvent.Unlock()
	// Announce off the combat path: the killer's own state may be locked here.
	go func() {
		killer := "A brave hunter"
		for _, p := range AllPlayers() {
			if p.Snapshot().ID == killerID {
				killer = p.CharacterName
				break
			}
		}
		broadcastNotice(fmt.Sprintf("[Claudian Hunt] %s has slain %s!", killer, name))
	}()
}
