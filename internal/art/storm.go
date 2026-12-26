package art

import (
	"math"

	"github.com/aable0/willow/internal/sim"
)

// stormClouds is the low, torn ceiling of a storm, racing with the wind.
func (r *Renderer) stormClouds(w *sim.World) {
	k := w.Storm.Power
	if k < 0.03 {
		return
	}
	p := &r.pal
	// Two layers of round bellies, the near one darker and faster.
	for layer, c := range [2]Color{mix(p.Sky[0], p.Cloud[1], 0.45), mix(p.Cloud[2], p.Sky[0], 0.35)} {
		far := float64(1 - layer)
		for x := range r.C.W {
			u := float64(x) - w.CloudX*(1.6-0.6*far)
			deep := 0.0
			for _, size := range [2]float64{38, 23} {
				cell := math.Floor(u / size)
				for q := cell - 1; q <= cell+1; q++ {
					n := int(q)*2 + layer
					mid, wide := (q+0.5+0.5*(hash2(n, 61)-0.5))*size, size*(0.55+0.3*hash2(n, 62))
					if d := (u - mid) / wide; d*d < 1 {
						deep = math.Max(deep, math.Sqrt(1-d*d)*size*(0.25+0.35*hash2(n, 63)))
					}
				}
			}
			low := round((deep + 4 + 7*far) * k * float64(r.C.H) / 200)
			for y := 0; y < low; y++ {
				if low-y > 2 || (x+y)%2 == 0 {
					r.C.Set(x, y, c)
				}
			}
		}
	}
}

// lightning is one thin bolt over the distant hills. It is drawn down in a few
// frames and then sinks back into the colour of the sky step by step; nothing
// else gets brighter, because a flashing screen hurts.
func (r *Renderer) lightning(w *sim.World) {
	p := &r.pal
	for _, b := range w.Storm.Bolts {
		glow := 1 - b.T/sim.BoltLife
		core := mix(p.Sky[2], hex(0xf3efd8), 0.9*math.Sqrt(glow))
		side := mix(p.Sky[2], hex(0xa9b4d6), 0.7*glow)
		reach := int(b.T / 0.12 * float64(r.C.H))
		var walk func(x float64, y, end, seed int, main bool)
		walk = func(x float64, y, end, seed int, main bool) {
			lean := (hash2(seed, 1) - 0.5) * 0.5
			if !main {
				lean = math.Copysign(0.8, lean)
			}
			for k := 0; y < min(end, reach); k++ {
				step := lean + (hash2(seed, 10+k)-0.5)*2.6
				run := 2 + int(4*hash2(seed, 200+k))
				for range run {
					from := round(x)
					x += step / 1.6
					for q := min(from, round(x)); q <= max(from, round(x)); q++ {
						if !r.sky(q, y) {
							return // behind the hills
						}
						if main {
							r.C.Set(q, y, core)
							if glow > 0.55 && r.sky(q+1, y) {
								r.C.Set(q+1, y, side)
							}
						} else {
							r.C.Set(q, y, side)
						}
					}
					y++
				}
				if main && k > 1 && hash2(seed, 400+k) > 0.72 {
					walk(x, y, y+10+int(18*hash2(seed, 500+k)), seed+k*7+1, false)
				}
			}
		}
		walk(b.X, 0, r.C.H, b.Seed, true)
	}
}
