package pet

// Procedural ghost renderer — v2.0 "3D winking ghost" edition.
//
// The pet's face is the glossy 3D winking ghost character (thick black
// outline, big glossy left eye, winking right eye, pink tongue), embedded
// as a clean transparent PNG and composited every frame into the 96x96
// premultiplied-alpha canvas with:
//   - horizontal sprite flips matching the movement direction
//   - subtle rotation tilt into turns (plus the 360° click spin)
//   - floating sine-wave bobbing
//   - the ambient cyan (#38bdf8) glow pool and rim aura
//   - the analytic Zzz / ♥ / spark particles on top

import (
	"embed"
	"image"
	"image/color"
	_ "image/png"
	"sync"

	"github.com/TheAngelNerozzi/ghostoperator/internal/eml"
)

//go:embed assets/ghost.png
var ghostFS embed.FS

var (
	ghostSprite     *image.RGBA // premultiplied 88x88 sprite, centered in 96x96
	ghostSpriteOnce sync.Once
)

// loadGhost decodes the embedded 3D ghost into a premultiplied RGBA image.
func loadGhost() {
	ghostSpriteOnce.Do(func() {
		f, err := ghostFS.Open("assets/ghost.png")
		if err != nil {
			return
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return
		}
		// Convert to premultiplied RGBA (Color.RGBA() already returns
		// premultiplied 16-bit samples for any PNG variant).
		b := img.Bounds()
		pre := image.NewRGBA(b)
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := img.At(x, y).RGBA()
				pre.SetRGBA(x, y, color.RGBA{
					R: narrow8(r),
					G: narrow8(g),
					B: narrow8(bl),
					A: narrow8(a),
				})
			}
		}
		ghostSprite = pre
	})
}

// narrow8 rounds a premultiplied 16-bit channel to 8 bits, saturating at
// 255 so a full-scale 65535 maps to 255 (not 256 → uint8 overflow → 0).
func narrow8(v uint32) uint8 {
	if v >= 0xFFFF-0x80 {
		return 255
	}
	return uint8((v + 0x80) >> 8)
}

// palette (linear 0..1 floats) — glow + particles
var (
	colGlow  = [3]float64{0.220, 0.741, 0.973} // ambient cyan #38bdf8
	colHeart = [3]float64{0.960, 0.251, 0.373} // ♥ red-rose
	colZzz   = [3]float64{0.576, 0.773, 0.988} // dreamy blue
	colSpark = [3]float64{0.640, 0.890, 1.000} // bright cyan spark
)

// px is one premultiplied RGBA accumulator cell.
type px struct{ r, g, b, a float64 }

// Render draws the current simulation frame into a 96x96 premultiplied
// RGBA image, ready for the layered-window blit.
func Render(p *Pet) *image.RGBA {
	loadGhost()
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
	// Flip the 3D ghost so its face leads the movement direction
	// (the source character looks slightly to its left).
	flipped := p.Facing > 0.15

	canvas := make([]px, n*n)
	cx, cy := float64(n)/2, float64(n)/2

	for sy := 0; sy < n; sy++ {
		for sx := 0; sx < n; sx++ {
			s := [2]float64{float64(sx) + 0.5, float64(sy) + 0.5}

			// ── Layer 1: ambient cyan glow (under everything) ──
			ug := underGlow(s, cx, cy+30+bob*0.4, 34, 11)
			if ug > 0 {
				over(&canvas[sy*n+sx], colGlow, ug*0.42)
			}
			// Rim aura hugging the ghost outline (ellipse approximation
			// of the 3D sprite's silhouette).
			f := ellipseSDF(s, cx, cy+bob, 32, 35)
			aura := 0.30 * eml.Exp(-(max(f, 0)*max(f, 0))/110)
			if aura > 0.004 {
				over(&canvas[sy*n+sx], colGlow, aura)
			}

			// ── Layer 2: the 3D winking ghost sprite ──
			if ghostSprite != nil {
				// Inverse map: canvas point → rotated/flipped body space.
				dx, dy := s[0]-cx, s[1]-(cy+bob)
				bx := dx*cosR + dy*sinR
				by := -dx*sinR + dy*cosR
				if flipped {
					bx = -bx
				}
				// The 88x88 sprite sits centered in the 96x96 canvas.
				spx, spy := bx+cx, by+cy
				if c, a := sampleGhost(spx, spy); a > 0 {
					blitPremul(&canvas[sy*n+sx], c[0], c[1], c[2], a)
				}
			}
		}
	}

	// ── Layer 3: particles (screen space → sprite space) ──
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

// blitPremul composites an already-premultiplied sprite sample onto the
// pixel (out = src + dst*(1-srcA)).
func blitPremul(dst *px, r, g, b, a float64) {
	inv := 1 - a
	dst.r = r + dst.r*inv
	dst.g = g + dst.g*inv
	dst.b = b + dst.b*inv
	dst.a = a + dst.a*inv
}

// sampleGhost bilinearly samples the premultiplied sprite at (x, y).
// Returns premultiplied RGB and straight alpha.
func sampleGhost(x, y float64) ([3]float64, float64) {
	sp := ghostSprite
	b := sp.Bounds()
	// Translate into sprite-local pixel coordinates.
	fx := x - float64(b.Min.X) - 0.5
	fy := y - float64(b.Min.Y) - 0.5
	if fx < -1 || fy < -1 || fx > float64(b.Dx()) || fy > float64(b.Dy()) {
		return [3]float64{}, 0
	}
	x0, y0 := int(floorF(fx)), int(floorF(fy))
	fx, fy = fx-float64(x0), fy-float64(y0)
	clampI := func(v, lo, hi int) int {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	var acc [4]float64 // premultiplied r, g, b, a accumulation
	offs := [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
	for i := 0; i < 4; i++ {
		sx := clampI(x0+offs[i][0], b.Min.X, b.Max.X-1)
		sy := clampI(y0+offs[i][1], b.Min.Y, b.Max.Y-1)
		w := bilinearWeight(fx, fy, float64(offs[i][0]), float64(offs[i][1]))
		if w <= 0 {
			continue
		}
		ix := (sy-b.Min.Y)*sp.Stride + (sx-b.Min.X)*4
		acc[0] += w * float64(sp.Pix[ix+0]) / 255
		acc[1] += w * float64(sp.Pix[ix+1]) / 255
		acc[2] += w * float64(sp.Pix[ix+2]) / 255
		acc[3] += w * float64(sp.Pix[ix+3]) / 255
	}
	if acc[3] <= 0.002 {
		return [3]float64{}, 0
	}
	return [3]float64{acc[0], acc[1], acc[2]}, clamp(acc[3], 0, 1)
}

// floorF floors a float toward negative infinity.
func floorF(v float64) float64 {
	if v < 0 {
		return float64(int(v) - 1)
	}
	return float64(int(v))
}

// bilinearWeight is the bilinear weight of the corner at (ox, oy) given
// the fractional position (fx, fy).
func bilinearWeight(fx, fy, ox, oy float64) float64 {
	wx := 1 - fx
	if ox == 1 {
		wx = fx
	}
	wy := 1 - fy
	if oy == 1 {
		wy = fy
	}
	return wx * wy
}

// underGlow is the soft radial pool of cyan light beneath the ghost.
func underGlow(s [2]float64, cx, cy, rx, ry float64) float64 {
	d := eml.Sqrt(square((s[0]-cx)/rx) + square((s[1]-cy)/ry))
	return max(0, 1-d)
}

func square(v float64) float64 { return v * v }

// ellipseSDF approximates the sprite outline as an ellipse (negative
// inside) for the rim aura.
func ellipseSDF(s [2]float64, cx, cy, rx, ry float64) float64 {
	k := eml.Sqrt(square((s[0]-cx)/rx) + square((s[1]-cy)/ry))
	if k == 0 {
		return -min(rx, ry)
	}
	return (k - 1) * min(rx, ry)
}
