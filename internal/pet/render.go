package pet

// Procedural pixel-crisp ghost renderer.
//
// Every frame is drawn from analytic signed-distance fields straight into a
// 96x96 premultiplied-alpha RGBA canvas: no sprites, no assets, no fonts —
// the ghost, its eyes, the cyan ambient glow and the Zzz/♥ glyphs are all
// pure math, anti-aliased at the SDF level.

import (
	"image"

	"github.com/TheAngelNerozzi/ghostoperator/internal/eml"
)

// palette (linear 0..1 floats)
var (
	colBodyTop = [3]float64{0.988, 0.992, 1.000} // snow white
	colBodyBot = [3]float64{0.847, 0.925, 1.000} // icy blue hem
	colGlow    = [3]float64{0.220, 0.741, 0.973} // ambient cyan #38bdf8
	colEye     = [3]float64{0.059, 0.090, 0.165} // deep slate navy
	colCheek   = [3]float64{0.976, 0.659, 0.827} // soft pink
	colHeart   = [3]float64{0.960, 0.251, 0.373} // ♥ red-rose
	colZzz     = [3]float64{0.576, 0.773, 0.988} // dreamy blue
	colSpark   = [3]float64{0.640, 0.890, 1.000} // bright cyan spark
)

// px is one premultiplied RGBA accumulator cell.
type px struct{ r, g, b, a float64 }

// Render draws the current simulation frame into a 96x96 premultiplied
// RGBA image, ready for the layered-window blit.
func Render(p *Pet) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, SpriteSize, SpriteSize))
	n := SpriteSize

	// ── Frame-level motion parameters ──
	bob := 0.0
	switch p.State {
	case StateFollow, StateSpin:
		bob = 2.8 * eml.Sin(p.bobPhase)
	case StateNap:
		bob = 1.5 * eml.Sin(p.bobPhase*0.5) // slow breathing
	case StateCursorThief:
		bob = 3.0 * eml.Sin(p.bobPhase*2) // excited flutter
	}
	rot := p.Tilt + p.SpinAngle
	cosR, sinR := eml.Cos(rot), eml.Sin(rot)
	skirtPhase := p.bobPhase

	// accumulators: premultiplied RGBA per pixel
	canvas := make([]px, n*n)

	cx, cy := float64(n)/2, float64(n)/2

	for sy := 0; sy < n; sy++ {
		for sx := 0; sx < n; sx++ {
			// pixel center
			s := [2]float64{float64(sx) + 0.5, float64(sy) + 0.5}

			// ── Layer 1: ambient cyan glow (under everything) ──
			// Soft radial pool beneath the ghost.
			ug := underGlow(s, cx, cy+30+bob*0.4, 34, 11)
			if ug > 0 {
				over(&canvas[sy*n+sx], colGlow, ug*0.42)
			}
			// Rim aura hugging the silhouette (computed on the rotated body SDF).
			f := ghostSDF(s, cx, cy+bob, cosR, sinR, skirtPhase)
			aura := 0.34 * eml.Exp(-(max(f, 0)*max(f, 0))/110)
			if aura > 0.004 {
				over(&canvas[sy*n+sx], colGlow, aura)
			}

			// ── Layer 2: the ghost body ──
			if f < 1.5 {
				cov := clamp(0.5-f, 0, 1)
				if cov > 0 {
					// vertical shading: white top → icy blue hem
					t := clamp((rotY(s, cx, cy+bob, cosR, sinR)+26)/52, 0, 1)
					body := mix(colBodyTop, colBodyBot, t*0.55)
					over(&canvas[sy*n+sx], body, cov*0.96)

					// ── Layer 3: face (drawn only where the body is solid) ──
					q := rotPoint(s, cx, cy+bob, cosR, sinR)
					drawFace(&canvas[sy*n+sx], q, p, cov)
				}
			}
		}
	}

	// ── Layer 4: particles (screen space → sprite space) ──
	for i := range p.Particles {
		pt := &p.Particles[i]
		lifeRatio := pt.Life / pt.MaxLife // 1 fresh → 0 expired
		gx := pt.X - (p.X - cx)           // particle center, sprite coords
		gy := pt.Y - (p.Y - cy)
		size := pt.Size
		rad := size + 9
		for py := int(gy - rad); py <= int(gy+rad)+1; py++ {
			if py < 0 || py >= n {
				continue
			}
			for pxi := int(gx - rad); pxi <= int(gx+rad)+1; pxi++ {
				if pxi < 0 || pxi >= n {
					continue
				}
				lx := float64(pxi) + 0.5 - gx
				ly := float64(py) + 0.5 - gy
				var cov float64
				var col [3]float64
				switch pt.Kind {
				case ParticleZzz:
					size = pt.Size + (1-lifeRatio)*5 // Zzz grow as they drift
					cov = zzzCoverage(lx, ly, size)
					col = colZzz
				case ParticleHeart:
					cov = heartCoverage(lx, ly, size)
					col = colHeart
				case ParticleSpark:
					cov = sparkCoverage(lx, ly, size)
					col = colSpark
				}
				cov *= lifeRatio * lifeRatio // fade out
				if cov > 0 {
					over(&canvas[py*n+pxi], col, cov)
				}
			}
		}
	}

	// ── Quantize to premultiplied bytes ──
	for i, v := range canvas {
		img.Pix[i*4+0] = quantize(v.r)
		img.Pix[i*4+1] = quantize(v.g)
		img.Pix[i*4+2] = quantize(v.b)
		img.Pix[i*4+3] = quantize(v.a)
	}
	return img
}

// quantize converts a premultiplied float channel to a byte.
func quantize(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(v*255 + 0.5)
}

// over blends one premultiplied source color (alpha a) onto the pixel.
func over(dst *px, col [3]float64, a float64) {
	if a <= 0 {
		return
	}
	a = clamp(a, 0, 1)
	// "source over": src premultiplied = col*a; out = src + dst*(1-a)
	dst.r = col[0]*a + dst.r*(1-a)
	dst.g = col[1]*a + dst.g*(1-a)
	dst.b = col[2]*a + dst.b*(1-a)
	dst.a = a + dst.a*(1-a)
}

// rotPoint maps a sprite point into un-rotated body space around (cx, cy).
func rotPoint(s [2]float64, cx, cy, cosR, sinR float64) [2]float64 {
	dx, dy := s[0]-cx, s[1]-cy
	return [2]float64{dx*cosR + dy*sinR, -dx*sinR + dy*cosR}
}

// rotY returns only the body-space Y (used for shading).
func rotY(s [2]float64, cx, cy, cosR, sinR float64) float64 {
	dx, dy := s[0]-cx, s[1]-cy
	return -dx*sinR + dy*cosR
}

// ghostSDF is the signed distance of the classic ghost silhouette:
// a dome head + rounded torso with a wavy scalloped hem. Negative inside.
func ghostSDF(s [2]float64, cx, cy, cosR, sinR, skirtPhase float64) float64 {
	q := rotPoint(s, cx, cy, cosR, sinR)
	dome := sdCircle(q[0], q[1]+13, 21)    // head dome, center (0,-13)
	torso := sdBox(q[0], q[1]-6, 19.5, 21) // body slab, center (0,6)
	body := min(dome, torso)               // union of dome + torso
	// Wavy hem: intersect the body with the animated scallop edge.
	edge := 27 + 3.6*eml.Sin(q[0]*0.46+skirtPhase)
	hem := q[1] - edge
	return max(body, hem)
}

// sdCircle is the signed distance to a circle (negative inside).
func sdCircle(x, y, r float64) float64 {
	return emlSqrt(x*x+y*y) - r
}

// sdBox is the signed distance to an axis-aligned rounded-ish box.
func sdBox(x, y, hx, hy float64) float64 {
	dx := abs(x) - hx
	dy := abs(y) - hy
	out := emlSqrt(max(dx, 0)*max(dx, 0) + max(dy, 0)*max(dy, 0))
	return out + min(max(dx, dy), 0)
}

// underGlow is the soft radial pool of cyan light beneath the ghost.
func underGlow(s [2]float64, cx, cy, rx, ry float64) float64 {
	d := emlSqrt(square((s[0]-cx)/rx) + square((s[1]-cy)/ry))
	return max(0, 1-d)
}

func square(v float64) float64 { return v * v }

// drawFace renders eyes (+ grin + cheeks) in body space.
func drawFace(dst *px, q [2]float64, p *Pet, bodyCov float64) {
	// Eyes sit high on the face; pupils track the facing direction.
	blink := 1.0
	if p.blinkLeft > 0 && p.Eye != EyesSleepy {
		blink = 0.12
	}
	for side := -1; side <= 1; side += 2 {
		ex := 10.5 * float64(side)
		var cov float64
		switch p.Eye {
		case EyesNormal:
			cov = eyeEllipse(q, ex, -6.5, 4.4, 6.2*blink, 0, 0)
			if cov > 0 {
				over(dst, colEye, cov*0.94*bodyCov)
			}
			// catch-light glint
			g := eyeEllipse(q, ex-1.4*p.Facing-1.2, -8.4, 1.35, 1.35, 0, 0)
			if g > 0 {
				over(dst, colBodyTop, g*0.9*bodyCov)
			}
		case EyesSurprised:
			cov = eyeEllipse(q, ex, -6.5, 6.0, 6.0*blink, 0, 0)
			if cov > 0 {
				over(dst, colEye, cov*0.94*bodyCov)
			}
			g := eyeEllipse(q, ex-1.8, -8.2, 1.7, 1.7, 0, 0)
			if g > 0 {
				over(dst, colBodyTop, g*0.92*bodyCov)
			}
		case EyesMischievous:
			// Half-lidded, slanted sly eyes (outer edge raised).
			cov = eyeEllipse(q, ex, -6.2, 5.0, 4.2, 0.34*float64(side), 0)
			if cov > 0 {
				lid := clamp(0.62+q[1]/9.0, 0, 1) // fade the top half away
				over(dst, colEye, cov*lid*0.94*bodyCov)
			}
		case EyesSleepy:
			cov = eyeEllipse(q, ex, -6.0, 5.6, 1.35, 0, 0)
			if cov > 0 {
				over(dst, colEye, cov*0.94*bodyCov)
			}
		}
	}

	// Mischievous grin: a small arc under the eyes.
	if p.Eye == EyesMischievous {
		d := emlSqrt(q[0]*q[0] + square(q[1]-2.5))
		if abs(d-7.2) < 1.3 && q[1] > 2.5 && abs(q[0]) < 8.5 {
			over(dst, colEye, 0.8*bodyCov)
		}
	}

	// Rosy cheeks.
	for side := -1; side <= 1; side += 2 {
		c := eyeEllipse(q, 15.5*float64(side), 3.0, 4.0, 2.6, 0, 1.6)
		if c > 0 {
			over(dst, colCheek, c*0.30*bodyCov)
		}
	}
}

// eyeEllipse returns anti-aliased coverage of one ellipse, optionally
// softened (soft > 0 widens the falloff for blush).
func eyeEllipse(q [2]float64, cx, cy, rx, ry, rot, soft float64) float64 {
	dx, dy := q[0]-cx, q[1]-cy
	if rot != 0 {
		c, s := eml.Cos(rot), eml.Sin(rot)
		dx, dy = dx*c+dy*s, -dx*s+dy*c
	}
	d := emlSqrt(square(dx/rx) + square(dy/ry))
	rmin := min(rx, ry)
	if soft > 0 {
		return clamp(1-d/soft*0.5, 0, 1)
	}
	return clamp(0.5-(d-1)*rmin, 0, 1)
}

// mix linearly interpolates two colors.
func mix(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{
		a[0] + (b[0]-a[0])*t,
		a[1] + (b[1]-a[1])*t,
		a[2] + (b[2]-a[2])*t,
	}
}
