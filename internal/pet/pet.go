// Package pet implements GhostOperator v2.0: a tiny pure-Go desktop pet.
//
// The ghost floats over the user's screen, chases the mouse with playful
// physics, naps on the taskbar when the user goes idle and — the signature
// gimmick — steals the cursor and drags it along organic Bézier
// figure-eight curves when the machine is left alone for too long.
//
// This file is the platform-agnostic brain: state machine, physics and
// particles. All Win32 specifics live behind the window layer
// (window_windows.go) so `go test ./...` passes on every OS.
package pet

import (
	"math"
	"math/rand"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/eml"
)

// ── Tunables (all timing tuned for maximum cuteness) ─────────────────────

const (
	// Version is the pet release version.
	Version = "2.0.0"

	// SpriteSize is the square per-pixel-alpha canvas the ghost is drawn
	// into (96x96 ARGB, updated every frame via UpdateLayeredWindow).
	SpriteSize = 96

	// NapAfter is how long the mouse must be idle before the ghost curls
	// up on the taskbar for a nap.
	NapAfter = 5 * time.Second

	// StealAfter is how long the machine must be untouched before the
	// ghost wakes up mischievous and steals the cursor (AFK mode).
	StealAfter = 30 * time.Second

	// StealDuration is how long the cursor hijack lasts before the ghost
	// politely puts the cursor back where it found it.
	StealDuration = 5 * time.Second

	// SpinDuration is the 360° celebration triggered by a quick click.
	SpinDuration = 750 * time.Millisecond

	// MaxParticles keeps the particle system bounded.
	MaxParticles = 64
)

// State enumerates the playful behaviour loop.
type State int

const (
	StateFollow      State = iota // chasing the mouse
	StateNap                      // asleep on the taskbar
	StateCursorThief              // dragging the cursor around
	StateSpin                     // 360° spin + hearts celebration
	StateDrag                     // grabbed by the user
	StateFall                     // thrown, bouncing with gravity
)

// String makes the state printable for debug logs and tests.
func (s State) String() string {
	switch s {
	case StateFollow:
		return "FOLLOW"
	case StateNap:
		return "NAP"
	case StateCursorThief:
		return "CURSOR_THIEF"
	case StateSpin:
		return "SPIN"
	case StateDrag:
		return "DRAG"
	case StateFall:
		return "FALL"
	}
	return "?"
}

// EyeMood selects the procedural eye style.
type EyeMood int

const (
	EyesNormal      EyeMood = iota // round, following your work
	EyesSurprised                  // O_O (flicks, throws, grabs)
	EyesMischievous                // half-lidded grin before the steal
	EyesSleepy                     // - _ -
)

// Bounds describes the desktop the pet lives on. Work* edges exclude the
// taskbar so the ghost can sit ON the taskbar.
type Bounds struct {
	W, H       int
	WorkLeft   int
	WorkRight  int
	WorkTop    int
	WorkBottom int // top edge of the taskbar = where the ghost naps
}

// MouseState is one sample of the user's cursor.
type MouseState struct {
	X, Y float64
}

// CursorWarp is a command for the window layer: move the real cursor here.
// Only the cursor-thief emits warps; the window layer executes them with
// SetCursorPos and never on the user's behalf otherwise.
type CursorWarp struct {
	X, Y float64
	OK   bool
}

// Particle is one floating sprite effect (Zzz / heart / spark).
type Particle struct {
	X, Y, VX, VY float64
	Life         float64 // seconds remaining
	MaxLife      float64
	Size         float64
	Kind         ParticleKind
}

// Pet is the whole simulation: one ghost, zero dependencies.
type Pet struct {
	X, Y     float64 // ghost body center, screen coordinates
	VX, VY   float64 // velocity, px/s
	State    State
	Eye      EyeMood
	AFKThief bool // auto cursor-thief on idle (right-click toggle)

	bounds Bounds

	// internal timing
	stateTime  float64 // seconds in current state
	mouseIdle  float64 // seconds since the user last moved the mouse
	bobPhase   float64
	blinkIn    float64 // countdown to the next blink
	blinkLeft  float64 // remaining blink time
	excited    float64 // remaining "O_O" time after a flick
	zzzTimer   float64
	heartTimer float64
	rng        *rand.Rand

	// motion aesthetics
	Tilt      float64 // lean into turns, radians
	Facing    float64 // smoothed -1 (left) .. 1 (right)
	SpinAngle float64 // radians, 0..2π while spinning

	// last observed mouse sample (for idle + flick detection)
	lastMX, lastMY       float64
	lastMoveX, lastMoveY float64

	// press/drag bookkeeping (window layer drives these)
	pressed    bool
	pressMoved bool
	pressTime  float64
	grabOX     float64
	grabOY     float64
	throwVX    float64
	throwVY    float64

	// cursor-thief state
	thiefAnchorX, thiefAnchorY float64
	thiefTheta                 float64
	injectedX, injectedY       float64
	warp                       CursorWarp

	// particles
	Particles []Particle
}

// New returns a pet centred on the screen, ready to follow its human.
func New(b Bounds) *Pet {
	x := float64(b.W) / 2
	y := float64(b.WorkBottom) / 2
	return &Pet{
		X: x, Y: y,
		State:    StateFollow,
		Eye:      EyesNormal,
		AFKThief: true,
		blinkIn:  3.2,
		lastMX:   x, lastMY: y,
		lastMoveX: x, lastMoveY: y,
		bounds: b,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// StealNow triggers the cursor hijack on demand (right-click menu /
// "Steal Cursor Now!"). It always works, even when the mouse is active.
func (p *Pet) StealNow() {
	p.beginThief()
}

// ToggleAFK flips the auto cursor-thief (AFK mode) and returns the new value.
func (p *Pet) ToggleAFK() bool {
	p.AFKThief = !p.AFKThief
	return p.AFKThief
}

// PressDown marks a left-button press at screen coordinates (cx, cy).
func (p *Pet) PressDown(cx, cy float64) {
	p.pressed = true
	p.pressMoved = false
	p.pressTime = 0
	// Grab offset from the ghost center so dragging feels attached.
	p.grabOX = cx - p.X
	p.grabOY = cy - p.Y
	p.throwVX, p.throwVY = 0, 0

	if p.State == StateCursorThief {
		p.abortThief() // instant release when the user reaches in
	}
	if p.State == StateNap {
		p.wake()
	}
	p.setState(StateDrag)
	p.Eye = EyesSurprised
}

// PressMove updates a press in progress (called while the button is held).
func (p *Pet) PressMove(cx, cy float64) {
	if !p.pressed {
		return
	}
	dx := cx - (p.X + p.grabOX)
	dy := cy - (p.Y + p.grabOY)
	if dx*dx+dy*dy > 36 { // > 6px of movement counts as a real drag
		p.pressMoved = true
	}
}

// PressUp finishes a press: quick + still = playful spin, otherwise throw.
func (p *Pet) PressUp(cx, cy float64) {
	if !p.pressed {
		return
	}
	p.pressed = false
	if !p.pressMoved && p.pressTime < 0.25 {
		p.setState(StateSpin)
		p.Eye = EyesNormal
		p.SpinAngle = 0
		return
	}
	// Throw with the tracked drag velocity.
	p.setState(StateFall)
	p.VX = clamp(p.throwVX, -1500, 1500)
	p.VY = clamp(p.throwVY, -1500, 1500)
	p.Eye = EyesSurprised
}

// TakeCursorWarp returns and clears the pending SetCursorPos command.
func (p *Pet) TakeCursorWarp() CursorWarp {
	w := p.warp
	p.warp = CursorWarp{}
	return w
}

// Update advances the simulation by dt seconds (clamped to 50ms) using one
// mouse sample. The window layer calls it at 60 FPS with GetCursorPos data.
func (p *Pet) Update(dt time.Duration, mouse MouseState, b Bounds) {
	if dt <= 0 {
		return
	}
	dts := dt.Seconds()
	if dts > 0.05 {
		dts = 0.05 // clamp huge hitches so physics stays stable
	}
	p.stateTime += dts
	p.pressTime += dts
	p.bounds = b

	// ── Mouse idle / flick tracking ──
	mouseMoved := math.Abs(mouse.X-p.lastMX)+math.Abs(mouse.Y-p.lastMY) > 0.7
	if p.State == StateCursorThief {
		// During a theft the ghost itself moves the cursor, so only
		// movement that deviates from our last injected position counts
		// as the user touching their physical mouse.
		if math.Abs(mouse.X-p.injectedX)+math.Abs(mouse.Y-p.injectedY) > 4.5 {
			p.abortThief() // touched: let go instantly
		}
	} else if mouseMoved {
		p.mouseIdle = 0
		if math.Hypot(mouse.X-p.lastMoveX, mouse.Y-p.lastMoveY)/max(dts, 1/240) > 1300 {
			p.excited = 0.7 // flicked the mouse: O_O
			p.Eye = EyesSurprised
		}
		p.lastMoveX, p.lastMoveY = mouse.X, mouse.Y
	}
	p.lastMX, p.lastMY = mouse.X, mouse.Y
	p.mouseIdle += dts
	if p.excited > 0 && p.State == StateFollow {
		p.excited -= dts
		if p.excited <= 0 {
			p.Eye = EyesNormal
		}
	}

	// ── Blinking (little life detail) ──
	if p.blinkLeft > 0 {
		p.blinkLeft -= dts
	} else {
		p.blinkIn -= dts
		if p.blinkIn <= 0 {
			p.blinkLeft = 0.13
			p.blinkIn = 2.6 + p.rng.Float64()*2.4
		}
	}

	switch p.State {
	case StateFollow:
		p.updateFollow(dts, mouse)
	case StateNap:
		p.updateNap(dts)
	case StateCursorThief:
		p.updateThief(dts)
	case StateSpin:
		p.updateSpin(dts)
	case StateDrag:
		p.updateDrag(dts, mouse)
	case StateFall:
		p.updateFall(dts, b)
	}

	// ── Shared aesthetics ──
	p.bobPhase += dts * 2 * math.Pi * 1.5
	p.Facing += (clamp(p.VX*0.004, -1, 1) - p.Facing) * min(1, dts*8)
	p.updateParticles(dts)
}

// updateFollow: smooth spring chase with ease-out physics + anti-AFK timers.
//
// The ghost is anchored DIRECTLY ABOVE the cursor tip (never off to the
// side): the body center tracks cursorX horizontally, and sits 40px above
// cursorY so the sprite's bottom edge lands 8px past the tip — the arrow's
// click hotspot stays outside the ghost's opaque body.
func (p *Pet) updateFollow(dts float64, mouse MouseState) {
	const hoverDY = -40 // sprite center 40px above the tip = hem 8px past it
	tx := clamp(mouse.X, float64(p.bounds.WorkLeft)+34, float64(p.bounds.WorkRight)-34)
	ty := clamp(mouse.Y+hoverDY, float64(p.bounds.WorkTop)+34, float64(p.bounds.WorkBottom)-10)

	// Tight, responsive spring: the ghost hugs the arrow wherever it goes,
	// with a touch of playful overshoot on flicks.
	stiff, damp := 320.0, 19.0
	if p.excited > 0 {
		stiff, damp = 430, 17 // flick: chase harder, overshoot a bit
	}
	p.springTo(tx, ty, dts, stiff, damp)
	p.Tilt += (clamp(p.VX*0.0011, -0.22, 0.22) - p.Tilt) * min(1, dts*10)
	if p.Eye != EyesSurprised {
		p.Eye = EyesNormal
	}

	// Idle ladder: nap after 5s, cursor theft after 30s.
	if p.AFKThief && p.mouseIdle >= StealAfter.Seconds() {
		p.beginThief()
		return
	}
	if p.mouseIdle >= NapAfter.Seconds() {
		p.setState(StateNap)
		p.Eye = EyesSleepy
	}
}

// updateNap: drift onto the taskbar and sleep with floating Zzz.
func (p *Pet) updateNap(dts float64) {
	// Sit centered on the taskbar's top edge, right where the ghost is.
	tx := clamp(p.X, float64(p.bounds.WorkLeft)+34, float64(p.bounds.WorkRight)-34)
	ty := float64(p.bounds.WorkBottom) - 26 // body center sits ~26px above work bottom => rests ON the bar
	p.springTo(tx, ty, dts, 40, 9)
	p.Tilt *= max(0, 1-dts*6)
	p.VX, p.VY = p.VX*0.9, p.VY*0.9

	p.zzzTimer -= dts
	if p.zzzTimer <= 0 {
		p.zzzTimer = 0.9
		p.spawn(ParticleZzz, p.X+15, p.Y-34, 9, -13, 1.9, 8)
	}

	// Wake up on any movement.
	if p.mouseIdle < NapAfter.Seconds() {
		p.wake()
		return
	}
	// Deep idle: the mischief begins even from a nap.
	if p.AFKThief && p.mouseIdle >= StealAfter.Seconds() {
		p.beginThief()
	}
}

// updateThief: grab the cursor and drag it along an organic figure-eight.
func (p *Pet) updateThief(dts float64) {
	p.thiefTheta += dts / StealDuration.Seconds() // progress 0..1 over 5s
	p.Eye = EyesMischievous

	// The stolen cursor rides the Bézier figure-eight...
	px, py := p.figureEight(p.thiefTheta)
	px = clamp(px, float64(p.bounds.WorkLeft)+8, float64(p.bounds.WorkRight)-8)
	py = clamp(py, float64(p.bounds.WorkTop)+8, float64(p.bounds.H)-8)
	p.warp = CursorWarp{X: px, Y: py, OK: true}
	p.injectedX, p.injectedY = px, py

	// ...and the ghost hovers just above it, pulling the strings
	// (same above-the-tip anchor as FOLLOW: center = cursor, -40px).
	p.springTo(px, py-40, dts, 90, 14)
	p.Tilt += (clamp(p.VX*0.0016, -0.3, 0.3) - p.Tilt) * min(1, dts*8)

	if p.thiefTheta >= 1 {
		// Time's up: put the cursor back exactly where it was found.
		p.releaseThief()
	}
}

// setState switches state and resets the state timer.
func (p *Pet) setState(s State) {
	if p.State != s {
		p.State = s
		p.stateTime = 0
	}
}

// wake brings the ghost back to chase mode with a happy little hop.
func (p *Pet) wake() {
	p.setState(StateFollow)
	p.Eye = EyesNormal
	p.VY = -140 // hop
	p.mouseIdle = 0
}

// beginThief starts the cursor hijack from wherever the cursor is now.
func (p *Pet) beginThief() {
	if p.State == StateCursorThief {
		return
	}
	p.setState(StateCursorThief)
	p.Eye = EyesMischievous
	p.thiefTheta = 0
	p.injectedX, p.injectedY = p.lastMX, p.lastMY
	// Anchor the figure-eight at the cursor, clamped so the stolen cursor
	// never leaves the visible work area.
	p.thiefAnchorX = clamp(p.lastMX, float64(p.bounds.WorkLeft)+150, float64(p.bounds.WorkRight)-150)
	p.thiefAnchorY = clamp(p.lastMY, float64(p.bounds.WorkTop)+120, float64(p.bounds.WorkBottom)-130)
	p.mouseIdle = 0
	p.pressed = false
}

// abortThief instantly lets go (user touched their physical mouse).
func (p *Pet) abortThief() {
	p.warp = CursorWarp{} // cancel any pending injection
	p.setState(StateFollow)
	p.Eye = EyesNormal
	p.mouseIdle = 0
	p.VX, p.VY = 0, -90 // startled hop
}

// releaseThief politely returns the stolen cursor to its anchor.
func (p *Pet) releaseThief() {
	p.warp = CursorWarp{X: p.thiefAnchorX, Y: p.thiefAnchorY, OK: true}
	p.setState(StateFollow)
	p.Eye = EyesNormal
	p.mouseIdle = 0
	p.VX, p.VY = 0, -140 // satisfied hop
}

// figureEight maps progress u (0..1) to an organic Bézier lemniscate around
// the theft anchor: two cubic Bézier loops through the CORDIC framework.
func (p *Pet) figureEight(u float64) (float64, float64) {
	ax, ay := p.thiefAnchorX, p.thiefAnchorY
	t := 0.0
	var seg [4][2]float64
	switch {
	case u < 0.5: // right loop
		t = u / 0.5
		seg = [4][2]float64{
			{ax, ay}, {ax + 150, ay - 95}, {ax + 150, ay + 95}, {ax, ay},
		}
	default: // left loop
		t = (u - 0.5) / 0.5
		seg = [4][2]float64{
			{ax, ay}, {ax - 150, ay - 95}, {ax - 150, ay + 95}, {ax, ay},
		}
	}
	pt := eml.BezierPoint2D(t, seg[0], seg[1], seg[2], seg[3])
	return pt[0], pt[1]
}

// updateSpin: the 360° click celebration with floating hearts.
func (p *Pet) updateSpin(dts float64) {
	t := p.stateTime / SpinDuration.Seconds()
	if t >= 1 {
		p.SpinAngle = 0
		p.setState(StateFollow)
		p.Eye = EyesNormal
		return
	}
	p.SpinAngle = 2 * math.Pi * easeInOutCubic(t)
	p.VX *= max(0, 1-dts*4)
	p.VY *= max(0, 1-dts*4)
	p.Tilt *= max(0, 1-dts*4)

	p.heartTimer -= dts
	if p.heartTimer <= 0 {
		p.heartTimer = 0.12
		jx := (p.rng.Float64() - 0.5) * 40
		p.spawn(ParticleHeart, p.X+jx, p.Y-8, (p.rng.Float64()-0.5)*40, -70, 1.0, 6)
	}
}

// updateDrag: the ghost hangs from the cursor with a soft spring and
// records the throw velocity.
func (p *Pet) updateDrag(dts float64, mouse MouseState) {
	tx := clamp(mouse.X-p.grabOX, float64(p.bounds.WorkLeft)+34, float64(p.bounds.W)-34)
	ty := clamp(mouse.Y-p.grabOY, float64(p.bounds.WorkTop)+34, float64(p.bounds.H)-8)
	px, py := p.X, p.Y
	p.springTo(tx, ty, dts, 420, 30)
	if dts > 0 {
		// Exponential moving average = clean throw velocity.
		p.throwVX = p.throwVX*0.62 + ((p.X-px)/dts)*0.38
		p.throwVY = p.throwVY*0.62 + ((p.Y-py)/dts)*0.38
	}
	p.Tilt += (clamp(p.VX*0.0011, -0.35, 0.35) - p.Tilt) * min(1, dts*9)
	if p.Eye != EyesSurprised {
		p.Eye = EyesSurprised
	}
}

// updateFall: gravity, floor/side bounces, then settle back to follow mode.
func (p *Pet) updateFall(dts float64, b Bounds) {
	p.VY += 2300 * dts
	p.X += p.VX * dts
	p.Y += p.VY * dts
	p.Tilt += (clamp(p.VX*0.0009, -0.4, 0.4) - p.Tilt) * min(1, dts*8)
	p.Eye = EyesSurprised

	floor := float64(b.WorkBottom) - 4
	left := float64(b.WorkLeft) + 34
	right := float64(b.W) - 34

	if p.Y >= floor { // bounce on the taskbar edge
		p.Y = floor
		if math.Abs(p.VY) < 80 {
			p.setState(StateFollow)
			p.Eye = EyesNormal
			p.VX, p.VY = 0, 0
			return
		}
		p.VY = -p.VY * 0.55
		p.VX *= 0.78
		p.spawnSparkBounce()
	}
	if p.X < left {
		p.X = left
		p.VX = -p.VX * 0.6
		p.spawnSparkBounce()
	} else if p.X > right {
		p.X = right
		p.VX = -p.VX * 0.6
		p.spawnSparkBounce()
	}
}

// springTo integrates a critically-tunable damped spring toward (tx, ty).
func (p *Pet) springTo(tx, ty, dts, stiff, damp float64) {
	ax := (tx - p.X) * stiff
	ay := (ty - p.Y) * stiff
	p.VX += (ax - p.VX*damp) * dts
	p.VY += (ay - p.VY*damp) * dts
	p.X += p.VX * dts
	p.Y += p.VY * dts
}

// spawn adds one particle (oldest dropped when the cap is reached).
func (p *Pet) spawn(kind ParticleKind, x, y, vx, vy, life, size float64) {
	if len(p.Particles) >= MaxParticles {
		copy(p.Particles, p.Particles[1:])
		p.Particles = p.Particles[:len(p.Particles)-1]
	}
	p.Particles = append(p.Particles, Particle{
		X: x, Y: y, VX: vx, VY: vy,
		Life: life, MaxLife: life, Size: size, Kind: kind,
	})
}

// spawnSparkBounce emits a little puff of cyan sparks on impact.
func (p *Pet) spawnSparkBounce() {
	for i := 0; i < 5; i++ {
		p.spawn(ParticleSpark,
			p.X+(p.rng.Float64()-0.5)*46, p.Y+26,
			(p.rng.Float64()-0.5)*180, -p.rng.Float64()*120,
			0.45, 2.2)
	}
}

// updateParticles advances every particle and culls the expired ones.
func (p *Pet) updateParticles(dts float64) {
	alive := p.Particles[:0]
	for i := range p.Particles {
		pt := &p.Particles[i]
		pt.Life -= dts
		if pt.Life <= 0 {
			continue
		}
		switch pt.Kind {
		case ParticleZzz: // gentle upward drift with sideways sway
			pt.VY -= 6 * dts
			pt.X += (pt.VX + math.Sin(pt.Life*5)*10) * dts
			pt.Y += pt.VY * dts
		case ParticleHeart: // floats up, slightly accelerating
			pt.VY -= 30 * dts
			pt.X += pt.VX * dts
			pt.Y += pt.VY * dts
		case ParticleSpark: // tiny gravity ballistics
			pt.VY += 700 * dts
			pt.X += pt.VX * dts
			pt.Y += pt.VY * dts
		}
		alive = append(alive, *pt)
	}
	p.Particles = alive
}

// ── small math helpers ────────────────────────────────────────────────────

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// easeInOutCubic is the classic smooth 0→1 acceleration curve.
func easeInOutCubic(t float64) float64 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	t = 2*t - 1
	return 1 + (t*t*t-1)/2
}
