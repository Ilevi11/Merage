package world

import (
	"fmt"
	"math"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/movespeed"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// Player locomotion is owned by the client: World holds no map geometry and
// does not simulate collision, ladders or gravity. It accepts the reported
// position within general limits (finite values, map bounds, height envelope,
// horizontal speed and vertical rise) and corrects only those violations.
// Fall damage, drowning and Stinger stay server rules, evaluated on the
// accepted positions.
type playerMovement struct {
	ladder                 serverLadder
	mapID                  uint16
	pos                    mapgeometry.Position
	ready                  bool
	packetAt, budgetAt     time.Time
	jumpAt                 time.Time
	credit                 float64
	speedCorrectionPending bool
	jumping                bool
	jumpBase               float32
	idleSince              time.Time
	motion                 uint8
	direction              uint16
	fallPeak               float32
	falling                bool
	dashFrom, dashTo       mapgeometry.Position
	dashUntil              time.Time
	ladderExitUntil        time.Time
	// fallGraceUntil: a character placed by login, teleport or a map change
	// settles onto the client's ground without fall damage.
	fallGraceUntil time.Time
}

const (
	// Water covers every map at Y = 0; below this a character is under water
	// (swimming pose at -1.5).
	waterSurfaceSwim = float32(-1.5)
	underwaterY      = float32(-1.6)
	// The GX jump integrates 9 + jumpFall with jumpFall from -2.98 growing by
	// 2.8 per second: about 1.41 units of rise. Margin covers frame rounding.
	maxJumpRise = float32(1.8)
	// Walking may climb slopes and small steps.
	slopeRisePerUnit = float32(1.5)
	stepRise         = float32(.5)
	// Height envelope of the EP5 terrain encoding plus model clearance.
	minPlayerHeight = float32(-256)
	maxPlayerHeight = float32(2048)
	// A descent steeper than this ratio over horizontal travel counts as
	// falling for fall damage; walking down slopes does not.
	fallSlope = float32(1.2)
	// fallGrace covers the first landing after a placement.
	fallGrace = 6 * time.Second
)

func underwater(y float32) bool { return y < underwaterY }
func validPlayerHeight(y float32) bool {
	return y >= minPlayerHeight && y <= maxPlayerHeight
}

func (s *Session) initPlayerMovement(now time.Time) error {
	if s.char == nil {
		return fmt.Errorf("character unavailable")
	}
	ch := s.char
	p := mapgeometry.Position{ch.PosX, ch.PosY, ch.PosZ}
	m := &s.movement
	if m.ready && m.mapID == ch.MapID && m.pos == p {
		return nil
	}
	wasClimbing := m.ladder.Active
	*m = playerMovement{mapID: ch.MapID, pos: p, ready: true, packetAt: now, budgetAt: now, credit: .2, fallPeak: p[1], fallGraceUntil: now.Add(fallGrace)}
	if wasClimbing {
		s.notifyLadder()
	}
	return nil
}

func (s *Session) movementSpeed() float32 {
	if s.dead || s.player != nil && s.player.IsSitting() {
		return 0
	}
	sp := s.speeds()
	if sp.move == 255 {
		return 0
	}
	speed := movespeed.Units(sp.move)
	if s.mounted {
		speed = s.mountSpeed()
	}
	return speed
}

func (s *Session) startMovementJump(now time.Time) bool {
	if s.dash != nil || s.initPlayerMovement(now) != nil {
		return false
	}
	m := &s.movement
	if m.jumping || m.ladder.Active || s.player != nil && s.player.vehicleState().State == proto.VehiclePassenger ||
		s.movementSpeed() == 0 || now.Sub(m.jumpAt) < 450*time.Millisecond {
		return false
	}
	m.jumping, m.jumpAt, m.jumpBase = true, now, m.pos[1]
	if s.mounted {
		m.motion = 4 | proto.MotionFlag80
	}
	m.packetAt = now
	return true
}

// recoverPlayerHeight returns a character outside the height envelope to its
// birth position.
func (s *Session) recoverPlayerHeight() bool {
	m := &s.movement
	if validPlayerHeight(m.pos[1]) {
		return false
	}
	start := birthPosition(s.char)
	if s.applyTeleport(start.MapID, start.X, start.Y, start.Z, heightRecovery) {
		return true
	}
	m.pos = mapgeometry.Position{s.char.PosX, s.char.PosY, s.char.PosZ}
	if s.log != nil {
		s.log.Errorf("GX Server World height recovery failed map=%d birth_map=%d", s.char.MapID, start.MapID)
	}
	return true
}

func (s *Session) tickPlayerMovement(now time.Time) {
	if s.gmMapLanding.at.ID != 0 && !now.Before(s.gmMapLanding.until) {
		s.cancelGMMapLanding("GM: map landing confirmation timed out.")
	}
	s.tickStinger()
}

func (s *Session) commitMovement() {
	m := &s.movement
	s.char.PosX, s.char.PosY, s.char.PosZ = m.pos[0], m.pos[1], m.pos[2]
	s.syncPlayer()
}

func (s *Session) correctMovement(reason string) {
	m := &s.movement
	if s.log != nil {
		s.log.Debugf("movement correction map=%d reason=%s", s.char.MapID, reason)
	}
	w := packet.New(packet.Opcode(proto.GXPlayerCorrection))
	w.U32(s.char.ID)
	w.F32(s.char.PosX)
	w.F32(s.char.PosY)
	w.F32(s.char.PosZ)
	w.U8(m.motion)
	w.U16(m.direction)
	w.Bool(m.jumping)
	w.F32(-2.98)
	w.F32(-2.98)
	w.F32(0)
	s.send(w.MustFinish(), "movement correction: "+reason)
}

const heightRecovery = "height recovery"

// trackFall measures a fall on accepted positions: the peak while airborne
// and the landing height when the descent stops.
func (s *Session) trackFall(old, next mapgeometry.Position, horizontal float64) {
	m := &s.movement
	if m.ladder.Active || underwater(next[1]) || next[1] <= waterSurfaceSwim {
		m.falling, m.fallPeak = false, next[1]
		return
	}
	drop := old[1] - next[1]
	airborne := m.jumping || drop > float32(horizontal)*fallSlope+.05
	if airborne {
		if !m.falling {
			m.falling, m.fallPeak = true, old[1]
		}
		m.fallPeak = max(m.fallPeak, next[1])
		return
	}
	if m.falling {
		m.falling = false
		if time.Now().Before(m.fallGraceUntil) {
			// Spawn settling: the saved height may sit above the client's ground.
			m.fallPeak = next[1]
			return
		}
		s.applyFallDamage(m.fallPeak - next[1])
	}
	m.fallPeak = next[1]
}

func (s *Session) validatePlayerMovement(x, y, z float32, motion uint8, direction uint16, now time.Time) (bool, string) {
	if err := s.initPlayerMovement(now); err != nil {
		return false, err.Error()
	}
	m := &s.movement
	for _, v := range []float32{x, y, z} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return false, "non-finite position"
		}
	}
	if size, ok := mapSize(s.char.MapID); ok && size > 0 && (x < 0 || z < 0 || x > size || z > size) {
		return false, "position outside map"
	}
	turbo := s.turboActive()
	budgetAt := m.budgetAt
	if s.attackMoveUntil.After(budgetAt) {
		budgetAt = s.attackMoveUntil
	}
	elapsed := max(0, now.Sub(budgetAt).Seconds())
	m.budgetAt = now
	speed := s.movementSpeed()
	attackPaused := now.Before(s.attackMoveUntil)
	if attackPaused {
		speed = 0
	}
	unlimited := turbo && speed > 0
	rate := float64(speed)
	old := m.pos
	dx, dz := float64(x-old[0]), float64(z-old[2])
	if s.cast != nil && motion&0x3f == 0 {
		dx, dz = 0, 0
	}
	reason := ""
	distance := math.Hypot(dx, dz)
	if attackPaused && distance > .00001 {
		reason = "movement paused by attack"
	}
	// A Stinger ends wherever the client's collision stopped it on the
	// announced segment; that landing does not spend walking budget.
	if now.Before(m.dashUntil) && segmentDistance(m.dashFrom, m.dashTo, x, z) <= .5 {
		m.dashUntil, m.credit = time.Time{}, 0
		m.pos = mapgeometry.Position{x, y, z}
		m.motion, m.direction, m.packetAt = motion, direction, now
		s.commitMovement()
		return true, ""
	}
	speedLimited := false
	if unlimited {
		m.credit = 0
	} else {
		sampleLimit := rate*.65 + .2
		bankLimit := sampleLimit
		if m.motion&0x3f != 0 && motion&0x3f != 0 && !m.jumping && motion&proto.MotionFlag80 == 0 {
			bankLimit = rate*1.5 + .2
		}
		m.credit = min(bankLimit, m.credit+elapsed*rate)
		if speed == 0 {
			m.credit = 0
		}
		available := min(sampleLimit, max(0, m.credit))
		speedLimited = distance > available
		if speedLimited {
			scale := available / distance
			dx, dz = dx*scale, dz*scale
		}
	}
	targetX, targetZ := old[0]+float32(dx), old[2]+float32(dz)
	travel := math.Hypot(dx, dz)
	if !unlimited {
		m.credit -= travel
	}
	// Vertical limits: free descent, bounded rise.
	if m.jumping && (motion&proto.MotionFlag80 == 0 || now.Sub(m.jumpAt) > 3*time.Second) && now.Sub(m.jumpAt) > 300*time.Millisecond {
		m.jumping = false
	}
	targetY := y
	if !turbo {
		switch {
		case m.ladder.Active:
			limit := mapgeometry.LadderSpeed(s.speeds().move)*float32(min(elapsed, 1)) + .3
			targetY = min(max(y, old[1]-limit), old[1]+limit)
			if !s.nearLadder(m.ladder.Index, targetX, targetY, targetZ) {
				reason = "ladder position out of range"
				targetX, targetY, targetZ = old[0], old[1], old[2]
			}
		case underwater(old[1]) || underwater(y):
			limit := float32(min(elapsed, .5)*2.8) + .1
			targetY = min(max(y, old[1]-limit), old[1]+limit, waterSurfaceSwim)
		case y > old[1]:
			ceiling := old[1] + float32(travel)*slopeRisePerUnit + min(stepRise, float32(travel))
			if m.jumping {
				ceiling = max(ceiling, m.jumpBase+maxJumpRise+float32(travel)*slopeRisePerUnit)
			}
			if now.Before(m.ladderExitUntil) {
				// Stepping off the top of a ladder onto its landing.
				ceiling = max(ceiling, old[1]+2)
			}
			if y > ceiling {
				targetY = ceiling
				reason = "height rise exceeds limits"
			}
		}
	}
	next := mapgeometry.Position{targetX, targetY, targetZ}
	m.pos = next
	if s.recoverPlayerHeight() {
		return true, heightRecovery
	}
	s.trackFall(old, next, travel)
	if attackPaused {
		motion = 0
		if m.jumping {
			motion = 4 | proto.MotionFlag80
		}
	}
	m.motion, m.direction, m.packetAt = motion, direction, now
	if !m.jumping {
		m.motion &^= 0x80
	} else {
		m.motion |= 0x80
	}
	s.commitMovement()
	const correctionDistance = .12
	shortfall := math.Hypot(float64(next[0]-x), float64(next[2]-z))
	limitedBySpeed := false
	if reason == "" && shortfall > correctionDistance {
		reason = "movement exceeds server speed"
		limitedBySpeed = speedLimited
	}
	if reason == "" && math.Abs(float64(next[1]-y)) > .3 {
		reason = "height differs from limits"
	}
	pending := m.speedCorrectionPending
	m.speedCorrectionPending = limitedBySpeed
	// One early running sample can arrive up to a send interval ahead of its
	// budget; give the next sample a chance before rewinding.
	if limitedBySpeed && !pending && motion&0x3f != 0 && !m.jumping && shortfall <= rate*.1 {
		return true, ""
	}
	return true, reason
}

func segmentDistance(a, b mapgeometry.Position, x, z float32) float64 {
	ax, az, bx, bz := float64(a[0]), float64(a[2]), float64(b[0]), float64(b[2])
	px, pz := float64(x), float64(z)
	vx, vz := bx-ax, bz-az
	t := 0.0
	if l := vx*vx + vz*vz; l > 0 {
		t = min(max(((px-ax)*vx+(pz-az)*vz)/l, 0), 1)
	}
	return math.Hypot(px-(ax+vx*t), pz-(az+vz*t))
}

func (s *Session) sendPhysicsClock() {
	if s.char == nil {
		return
	}
	w := packet.New(packet.Opcode(proto.GXPhysicsClock))
	w.U16(realMap(s.char.MapID))
	w.U64(math.Float64bits(mapgeometry.PhysicsSeconds()))
	s.send(w.MustFinish(), "GX physics clock")
}

// groundTrustedDestination keeps a server-authored relocation as given; the
// client places the character on its floor.
func (s *Session) groundTrustedDestination(x, y, z float32) (mapgeometry.Position, bool) {
	return mapgeometry.Position{x, y, z}, true
}
