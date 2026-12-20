package pet

import (
	"github.com/TheAngelNerozzi/ghostoperator/internal/eml"
)

// emlSqrt bridges the eml CORDIC square root so every glyph distance stays
// inside the project's own pure-Go math framework.
func emlSqrt(x float64) float64 { return eml.Sqrt(x) }

// Particle kinds and the procedural glyph coverage fields used by the
// renderer: floating "Zzz" while napping, hearts on click, cyan sparks on
// bounces. Everything is drawn as analytic signed-distance shapes so the
// ghost stays pixel-crisp at any DPI.

// ParticleKind selects the glyph a particle renders as.
type ParticleKind int

const (
	ParticleZzz   ParticleKind = iota // rising sleep bubbles
	ParticleHeart                     // click celebration
	ParticleSpark                     // bounce impact puff
)

// segDistance returns the distance from (x, y) to the segment
// (x1, y1) → (x2, y2) — used for the "Z" strokes.
func segDistance(x, y, x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return hypot(x-x1, y-y1)
	}
	t := clamp(((x-x1)*dx+(y-y1)*dy)/l2, 0, 1)
	px, py := x1+t*dx, y1+t*dy
	return hypot(x-px, y-py)
}

func hypot(x, y float64) float64 {
	// CORDIC-backed hypot from the eml framework keeps the pet 100% inside
	// its own pure-Go math stack.
	return emlSqrt(x*x + y*y)
}

// zzzCoverage draws a bold sans-serif "Z" from three strokes inside a
// [-1,1]² box scaled to s pixels. 1 = fully inside, 0 = outside.
func zzzCoverage(x, y, s float64) float64 {
	if s <= 0 {
		return 0
	}
	u := x / s
	v := y / s
	if u < -1 || u > 1 || v < -1 || v > 1 {
		return 0
	}
	const w = 0.16 // half stroke width
	top := clamp(0.5-(abs(v+0.72)-w)/1.0, 0, 1) * stepBox(u, 0.88, 0.5)
	bottom := clamp(0.5-(abs(v-0.72)-w)/1.0, 0, 1) * stepBox(u, 0.88, 0.5)
	diag := clamp(0.5-(segDistance(u, v, 0.72, -0.72, -0.72, 0.72)-w)/1.0, 0, 1)
	return max(top, max(bottom, diag))
}

// stepBox is a soft box falloff along one axis.
func stepBox(u, half, soft float64) float64 {
	return clamp(0.5-(abs(u)-half)/soft, 0, 1)
}

// heartCoverage is the classic implicit heart curve
// (x²+y²-1)³ - x²·y³ ≤ 0, normalized into a [-1,1.2]² box, size s pixels.
func heartCoverage(x, y, s float64) float64 {
	if s <= 0 {
		return 0
	}
	// Center the glyph and flip vertically (implicit heart points up).
	u := x / s
	v := -(y)/s + 0.12
	if u < -1.3 || u > 1.3 || v < -1.3 || v > 1.3 {
		return 0
	}
	a := u*u + v*v - 1
	g := a*a*a - u*u*v*v*v
	// g < 0 inside; scale for a soft anti-aliased edge.
	return clamp(0.5-g*1.6, 0, 1)
}

// sparkCoverage is a soft glowing dot.
func sparkCoverage(x, y, s float64) float64 {
	d := hypot(x, y)
	return clamp(0.5-(d-s)/1.4, 0, 1)
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
