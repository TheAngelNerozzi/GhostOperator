package pet

// Behaviour + renderer tests. All of these run on every platform (the
// Win32 window layer is behind build tags), which is exactly why the pet
// brain lives in its own platform-agnostic files.

import (
	"fmt"
	"image"
	"math"
	"testing"
	"time"
)

var testBounds = Bounds{
	W: 1920, H: 1080,
	WorkLeft: 0, WorkRight: 1920,
	WorkTop: 0, WorkBottom: 1040, // 40px taskbar
}

// step advances the pet with a fixed mouse position.
func step(p *Pet, dt time.Duration, mx, my float64) {
	p.Update(dt, MouseState{X: mx, Y: my}, testBounds)
}

func TestFollowThenNap(t *testing.T) {
	p := New(testBounds)
	if p.State != StateFollow {
		t.Fatalf("initial state = %v, want FOLLOW", p.State)
	}

	// Idle for just under the nap threshold (40ms steps stay under the
	// engine's 50ms dt clamp).
	for i := 0; i < 100; i++ {
		step(p, 40*time.Millisecond, 500, 500)
	}
	if p.State != StateFollow {
		t.Fatalf("state after 4s idle = %v, want FOLLOW", p.State)
	}

	// Cross the 5s threshold.
	for i := 0; i < 30; i++ {
		step(p, 40*time.Millisecond, 500, 500)
	}
	if p.State != StateNap {
		t.Fatalf("state after 5.2s idle = %v, want NAP", p.State)
	}
	if p.Eye != EyesSleepy {
		t.Fatalf("eyes while napping = %v, want sleepy", p.Eye)
	}

	// Zzz particles must be floating by now.
	zzz := 0
	for i := range p.Particles {
		if p.Particles[i].Kind == ParticleZzz {
			zzz++
		}
	}
	if zzz == 0 {
		t.Fatal("no Zzz particles while napping")
	}

	// Any mouse movement wakes the ghost with a hop.
	step(p, 16*time.Millisecond, 520, 505)
	if p.State != StateFollow {
		t.Fatalf("state after mouse move = %v, want FOLLOW", p.State)
	}
	if p.Eye != EyesNormal {
		t.Fatalf("eyes after waking = %v, want normal", p.Eye)
	}
}

func TestFlickSurprisesTheGhost(t *testing.T) {
	p := New(testBounds)
	// A hard flick: 600px in one 16ms frame ≈ 37500 px/s.
	p.Update(16*time.Millisecond, MouseState{X: 500, Y: 500}, testBounds)
	p.Update(16*time.Millisecond, MouseState{X: 1100, Y: 500}, testBounds)
	if p.Eye != EyesSurprised {
		t.Fatalf("eyes after a flick = %v, want surprised (O_O)", p.Eye)
	}
	// Calm down after the excitement window.
	for i := 0; i < 60; i++ {
		step(p, 16*time.Millisecond, 1100, 500)
	}
	if p.Eye != EyesNormal {
		t.Fatalf("eyes after calming = %v, want normal", p.Eye)
	}
}

func TestFollowSpringChasesTheMouse(t *testing.T) {
	p := New(testBounds)
	// Park the pet, then move the mouse far away and let physics converge
	// (keep the run under the 5s nap threshold).
	for i := 0; i < 220; i++ {
		step(p, 16*time.Millisecond, 1400, 700)
	}
	if math.Abs(p.X-1400) > 12 || math.Abs(p.Y-700+40) > 12 {
		t.Fatalf("ghost did not settle above the cursor tip: (%.1f, %.1f)", p.X, p.Y)
	}
}

// TestGhostAnchorsAboveCursorTip pins the hotfix contract: the ghost's
// body center rides cursorX and floats 40px above cursorY, so the sprite
// bottom lands 8px past the arrow tip and the click hotspot at
// (cursorX, cursorY) is never covered by the opaque body.
func TestGhostAnchorsAboveCursorTip(t *testing.T) {
	for _, c := range [][2]float64{{400, 300}, {1200, 640}, {640, 900}} {
		p := New(testBounds)
		for i := 0; i < 220; i++ {
			step(p, 16*time.Millisecond, c[0], c[1])
		}
		// targetX = cursorX - spriteWidth/2  =>  center X == cursorX.
		// targetY = cursorY - spriteHeight+8 =>  center Y == cursorY-40.
		if math.Abs(p.X-c[0]) > 6 {
			t.Fatalf("ghost not centered on cursor: X=%.1f want %.1f", p.X, c[0])
		}
		if math.Abs(p.Y-(c[1]-40)) > 6 {
			t.Fatalf("ghost not above the tip: Y=%.1f want %.1f", p.Y, c[1]-40)
		}
		if p.Y+SpriteSize/2 < c[1] {
			t.Fatalf("ghost floats detached: bottom %.1f < cursor %.1f", p.Y+SpriteSize/2, c[1])
		}
	}
}

func TestCursorThiefLifecycle(t *testing.T) {
	p := New(testBounds)
	if !p.AFKThief {
		t.Fatal("AFK thief must default to ON")
	}

	// Idle 32s straight into the mischief. The window layer applies every
	// cursor warp with SetCursorPos, so the test mirrors that by feeding
	// the injected position back as the next mouse sample.
	mx, my := 900.0, 500.0
	for i := 0; i < 800; i++ {
		step(p, 40*time.Millisecond, mx, my)
		if w := p.TakeCursorWarp(); w.OK {
			mx, my = w.X, w.Y
		}
	}
	if p.State != StateCursorThief {
		t.Fatalf("state after 31s idle = %v, want CURSOR_THIEF", p.State)
	}
	if p.Eye != EyesMischievous {
		t.Fatalf("eyes during theft = %v, want mischievous", p.Eye)
	}

	ax, ay := p.thiefAnchorX, p.thiefAnchorY

	// Feed the injected positions back for the full 5s theft.
	var lastWarp CursorWarp
	for i := 0; i < 520; i++ {
		step(p, 10*time.Millisecond, p.injectedX, p.injectedY)
		w := p.TakeCursorWarp()
		if w.OK {
			lastWarp = w
			// The hijacked cursor must stay well inside the screen.
			if w.X < 4 || w.Y < 4 || w.X > 1916 || w.Y > 1076 {
				t.Fatalf("stolen cursor escaped the screen: (%.1f, %.1f)", w.X, w.Y)
			}
		}
		if p.State != StateCursorThief {
			break
		}
	}
	if p.State != StateFollow {
		t.Fatalf("state after theft finished = %v, want FOLLOW", p.State)
	}
	// The ghost politely puts the cursor back where it found it.
	if math.Abs(lastWarp.X-ax) > 1 || math.Abs(lastWarp.Y-ay) > 1 {
		t.Fatalf("release warp = (%.1f, %.1f), want anchor (%.1f, %.1f)", lastWarp.X, lastWarp.Y, ax, ay)
	}
}

func TestCursorThiefAbortOnUserTouch(t *testing.T) {
	p := New(testBounds)
	p.StealNow()
	if p.State != StateCursorThief {
		t.Fatalf("StealNow state = %v, want CURSOR_THIEF", p.State)
	}
	// One frame of the theft, feeding back the injected cursor.
	step(p, 16*time.Millisecond, p.injectedX, p.injectedY)
	p.TakeCursorWarp()

	// The user physically moves the mouse somewhere else entirely.
	step(p, 16*time.Millisecond, p.injectedX+25, p.injectedY-10)
	if p.State != StateFollow {
		t.Fatalf("state after user touch = %v, want FOLLOW (instant abort)", p.State)
	}
	if w := p.TakeCursorWarp(); w.OK {
		t.Fatal("no cursor injection may survive an abort")
	}
}

func TestFigureEightIsSmoothAndBounded(t *testing.T) {
	p := New(testBounds)
	p.thiefAnchorX, p.thiefAnchorY = 900, 500
	prevX, prevY := p.figureEight(0)
	for i := 1; i <= 120; i++ {
		x, y := p.figureEight(float64(i) / 120)
		d := math.Hypot(x-prevX, y-prevY)
		if d > 14 {
			t.Fatalf("figure-eight step %d jumped %.1fpx", i, d)
		}
		if math.Abs(x-900) > 155 || math.Abs(y-500) > 100 {
			t.Fatalf("figure-eight left the anchor neighbourhood: (%.1f, %.1f)", x, y)
		}
		prevX, prevY = x, y
	}
	// The loop closes back at the anchor.
	if math.Abs(prevX-900) > 1 || math.Abs(prevY-500) > 1 {
		t.Fatalf("figure-eight does not close the loop: (%.1f, %.1f)", prevX, prevY)
	}
}

func TestClickSpinCelebration(t *testing.T) {
	p := New(testBounds)
	p.X, p.Y = 800, 500 // park it deterministically first
	for i := 0; i < 120; i++ {
		step(p, 16*time.Millisecond, 800, 500)
	}

	p.PressDown(820, 480)
	if p.State != StateDrag {
		t.Fatalf("state on press = %v, want DRAG", p.State)
	}
	p.PressUp(820, 480) // quick + still → spin
	if p.State != StateSpin {
		t.Fatalf("state after quick click = %v, want SPIN", p.State)
	}

	hearts := 0
	for i := 0; i < 80; i++ {
		step(p, 16*time.Millisecond, 820, 480)
		for j := range p.Particles {
			if p.Particles[j].Kind == ParticleHeart {
				hearts++
			}
		}
	}
	if p.SpinAngle != 0 {
		t.Fatalf("spin angle after celebration = %.3f, want 0", p.SpinAngle)
	}
	if p.State != StateFollow {
		t.Fatalf("state after spin = %v, want FOLLOW", p.State)
	}
	if hearts == 0 {
		t.Fatal("no hearts spawned during the spin celebration")
	}
}

func TestDragThrowAndBounce(t *testing.T) {
	p := New(testBounds)
	p.X, p.Y = 800, 500
	for i := 0; i < 60; i++ {
		step(p, 16*time.Millisecond, 800, 500)
	}

	// Grab and fling upward-right.
	p.PressDown(800, 500)
	for i := 0; i < 20; i++ {
		p.PressMove(float64(800+i*12), float64(500-i*8))
		step(p, 16*time.Millisecond, float64(800+i*12), float64(500-i*8))
	}
	p.PressUp(1040, 340)
	if p.State != StateFall {
		t.Fatalf("state after a fling = %v, want FALL", p.State)
	}
	if p.VY >= 0 || p.VX <= 0 {
		t.Fatalf("throw velocity = (%.1f, %.1f), want up-right", p.VX, p.VY)
	}

	// Physics must eventually settle back on the work area floor.
	settled := false
	for i := 0; i < 800 && p.State == StateFall; i++ {
		step(p, 16*time.Millisecond, 1040, 340)
	}
	if p.State == StateFollow {
		settled = true
	}
	if !settled {
		t.Fatalf("ghost never settled: state=%v y=%.1f vy=%.1f", p.State, p.Y, p.VY)
	}
	if math.Abs(p.Y-(1040-4)) > 2 {
		t.Fatalf("resting y = %.1f, want the work-area floor %.1f", p.Y, float64(1040-4))
	}
}

func TestToggleAFK(t *testing.T) {
	p := New(testBounds)
	if !p.ToggleAFK() != false && p.AFKThief {
		t.Fatal("ToggleAFK must flip OFF first")
	}
	if p.AFKThief {
		t.Fatal("AFK thief should be OFF after the first toggle")
	}
	// With AFK off, deep idle must NOT trigger a theft.
	for i := 0; i < 350; i++ {
		step(p, 100*time.Millisecond, 900, 500)
	}
	if p.State == StateCursorThief {
		t.Fatal("AFK-off idle must not steal the cursor")
	}
	// Back on.
	if !p.ToggleAFK() {
		t.Fatal("second toggle must return ON")
	}
}

func TestRenderBasics(t *testing.T) {
	p := New(testBounds)
	img := Render(p)
	if img.Bounds() != image.Rect(0, 0, 96, 96) {
		t.Fatalf("render bounds = %v", img.Bounds())
	}

	// Body center must be solid white; the corners fully transparent.
	c := img.RGBAAt(48, 48)
	if c.A < 200 {
		t.Fatalf("body center alpha = %d, want a solid ghost", c.A)
	}
	for _, pt := range [4]image.Point{{0, 0}, {95, 95}, {0, 95}, {95, 0}} {
		if img.RGBAAt(pt.X, pt.Y).A != 0 {
			t.Fatalf("corner %v is not transparent", pt)
		}
	}

	// Count opaque pixels — the silhouette must be substantial but tiny.
	opaque := 0
	for i := 0; i < 96*96; i++ {
		if img.Pix[i*4+3] > 128 {
			opaque++
		}
	}
	if opaque < 1800 || opaque > 5200 {
		t.Fatalf("opaque pixel count = %d, want a ~44x52 silhouette", opaque)
	}
}

func TestRenderFlipsWithDirection(t *testing.T) {
	frame := func(p *Pet) []byte {
		img := Render(p)
		cp := make([]byte, len(img.Pix))
		copy(cp, img.Pix)
		return cp
	}

	p := New(testBounds)
	// Freeze motion so only the flip differs between frames.
	p.bobPhase, p.Tilt, p.SpinAngle, p.VX, p.VY = 0, 0, 0, 0, 0

	p.Facing = -1 // moving left: original sprite orientation
	left := frame(p)
	p.Facing = 1 // moving right: mirrored sprite
	right := frame(p)

	diff := 0
	for i := 0; i < 96*96; i++ {
		if abs8(left[i*4], right[i*4]) > 40 || abs8(left[i*4+3], right[i*4+3]) > 40 {
			diff++
		}
	}
	if diff < 200 {
		t.Fatalf("sprite flip changed only %d pixels, want a mirrored ghost", diff)
	}

	// Facing within the dead zone keeps the original orientation.
	p.Facing = 0
	neutral := frame(p)
	diff = 0
	for i := 0; i < 96*96; i++ {
		if abs8(left[i*4+3], neutral[i*4+3]) > 2 {
			diff++
		}
	}
	if diff != 0 {
		t.Fatalf("neutral facing must not flip (%d px differ)", diff)
	}
}

func abs8(a, b byte) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestRenderParticlesChangeTheFrame(t *testing.T) {
	p := New(testBounds)
	base := Render(p)

	p.spawn(ParticleHeart, p.X, p.Y-20, 0, -40, 1.0, 7)
	p.spawn(ParticleZzz, p.X+13, p.Y-30, 9, -13, 1.9, 5)
	with := Render(p)

	diff := 0
	for i := 0; i < 96*96; i++ {
		// Particles change alpha over the transparent halo and color over
		// the solid 3D sprite — count either kind of visible change.
		da := math.Abs(float64(base.Pix[i*4+3]) - float64(with.Pix[i*4+3]))
		dr := math.Abs(float64(base.Pix[i*4]) - float64(with.Pix[i*4]))
		if da > 24 || dr > 24 {
			diff++
		}
	}
	if diff < 30 {
		t.Fatalf("particles changed only %d pixels, want a visible effect", diff)
	}
}

func TestParticleCap(t *testing.T) {
	p := New(testBounds)
	for i := 0; i < 200; i++ {
		p.spawn(ParticleSpark, p.X, p.Y, 1, 1, 2, 2)
	}
	if len(p.Particles) > MaxParticles {
		t.Fatalf("particle overflow: %d > %d", len(p.Particles), MaxParticles)
	}
}

func TestExhaustiveStateString(t *testing.T) {
	for s, want := range map[State]string{
		StateFollow: "FOLLOW", StateNap: "NAP", StateCursorThief: "CURSOR_THIEF",
		StateSpin: "SPIN", StateDrag: "DRAG", StateFall: "FALL",
	} {
		if got := fmt.Sprint(s); got != want {
			t.Fatalf("State(%d) = %q, want %q", s, got, want)
		}
	}
}
