package art

import (
	"math"

	"github.com/aable0/willow/internal/sim"
)

// Effects over the finished picture are painted by the GPU only; the CPU
// painter leaves them out. This file says how strong each one is right now.
// They keep to the rules of the picture: whole pixels, a few flat steps, and
// the ordered dither between them.

// Slots in Frame.X.
const (
	xLightX = iota // where the sun or moon stands
	xLightY
	xBeams
	xHalo
	xEdge
	xHaze
	xCorners
	xClock
	XBlend // how much of the new beams to take, 1 after a jump
	xFlies
	xInks // colours in the look, 0 for none
	xDark // the darkest and lightest grey in the picture
	xLight
	xReach // how far beams go
	xGlow  // how wide the halo is
	numX
)

// Slots in Frame.Ink.
const (
	inkLight = 0
	inkSky   = 1 // five
	inkLook  = 6 // up to six
	numInk   = 12
)

const maxFlies = 24

// looks are ramps from dark to light.
var looks = map[string][]Color{
	"pocket": {hex(0x1b3228), hex(0x35593c), hex(0x7f9a45), hex(0xc4cf8e)},
	"ink":    {hex(0x23242b), hex(0xe9e4d4)},
	"sepia":  {hex(0x2e2018), hex(0x5d4330), hex(0x93704c), hex(0xc6a577), hex(0xeddcb6)},
	"amber":  {hex(0x1a0f08), hex(0x5a2f0c), hex(0xb0610f), hex(0xf5a727)},
	"frost":  {hex(0x14192b), hex(0x33456b), hex(0x6b8bab), hex(0xaccbd6), hex(0xeef6f2)},
}

// source is where the light comes from and how strong it is, 0..1.
type source struct {
	x, y   int
	power  float64
	low    float64 // 1 near the horizon
	colour Color
}

func (r *Renderer) source(w *sim.World) source {
	p := &r.pal
	rise, set := sim.SunTimes(w.Season)
	dry := 1 - smooth(0.15, 0.5, w.Wet)
	if x, y, ok := r.sun(w); ok {
		u := (w.Hour - rise) / (set - rise)
		up := smooth(-0.05, 0.02, u) * (1 - smooth(0.98, 1.05, u))
		low := 1 - smooth(0.7, 3.2, math.Min(w.Hour-rise, set-w.Hour))
		return source{x, y, up * dry, low, p.Sun}
	}
	if x, y, ok := r.moon(w); ok {
		nh := w.Hour
		if nh < 12 {
			nh += 24
		}
		u := (nh - set) / (24 - (set - rise))
		full := (1 - math.Cos(2*math.Pi*moonPhase(w.Now))) / 2
		return source{x, y, smooth(0.055, 0.14, u) * (1 - smooth(0.86, 0.945, u)) * dry * full, 0.5, mix(p.Moon, hex(0x8fb0e6), 0.6)}
	}
	return source{}
}

func (r *Renderer) effects(w *sim.World, f *Frame) {
	e, p := &w.P.Effects, &r.pal
	f.X, f.FX, f.Flies = [numX]float32{}, false, f.Flies[:0]
	set := func(slot int, v float64) {
		f.X[slot] = float32(v)
		f.FX = f.FX || v > 0
	}
	src := r.source(w)
	night := p.Night
	// Moods lean on the light: a wide glow for a dream, strong shafts for a
	// great landscape, a veil over a sad one.
	cozy, sad, epic, dream := w.Mood[0], w.Mood[1], w.Mood[2], w.Mood[3]
	if e.Beams {
		set(xBeams, src.power*(0.50+0.50*src.low)*(1-0.35*night)*(1-0.3*sad+0.4*epic+0.3*dream))
	}
	if e.Halo {
		set(xHalo, src.power*(0.65+0.35*src.low)*(1+0.15*cozy-0.35*sad+0.25*dream))
		for i := range w.Wild.Fireflies {
			if v := &w.Wild.Fireflies[i]; v.Light() > 0 && len(f.Flies) < 3*maxFlies {
				f.Flies = append(f.Flies, float32(round(v.X)), float32(round(v.Y)), float32(v.Light()))
			}
		}
		for i := range w.NewYear.Lanterns {
			if l := &w.NewYear.Lanterns[i]; l.Light > 0.3 && len(f.Flies) < 3*maxFlies {
				x, y := lanternAt(w, i)
				f.Flies = append(f.Flies, float32(round(x)), float32(round(y)+2), float32(3+round(2*l.Light))) // see gpu.c
			}
		}
		set(xFlies, float64(len(f.Flies)/3))
	}
	if e.Edge {
		set(xEdge, src.power*(0.15+0.85*src.low)*(1-0.4*sad+0.2*epic))
	}
	if e.Haze { // a dry summer noon
		hot := smooth(0.75, 1.15, w.Season) * (1 - smooth(1.95, 2.2, w.Season))
		set(xHaze, hot*smooth(10, 12.5, w.Hour)*(1-smooth(16, 18, w.Hour))*(1-smooth(0.05, 0.3, w.Wet)))
	}
	if e.Corners {
		set(xCorners, 1)
	}
	f.Ink[inkLight] = src.colour
	copy(f.Ink[inkSky:], p.Sky[:])
	if ramp := looks[e.Look]; ramp != nil {
		set(xInks, float64(copy(f.Ink[inkLook:], ramp)))
		dark, light := r.greys(w.Snow)
		f.X[xDark], f.X[xLight] = float32(dark), float32(light)
	}
	if !f.FX {
		r.hadFX = false
		return
	}
	f.X[xLightX], f.X[xLightY] = float32(src.x), float32(src.y)
	f.X[xClock] = float32(math.Mod(w.T, 3600))
	f.X[xReach] = float32(r.C.W) * 0.85
	f.X[xGlow] = float32(34 + 8*cozy + 34*dream)
	// Beams change over half a second, or the leaves would make them flicker.
	dt := w.T - r.lastFX
	r.lastFX = w.T
	f.X[XBlend] = 1
	if dt >= 0 && dt < 0.5 && r.hadFX {
		f.X[XBlend] = float32(1 - math.Exp(-dt/0.6))
	}
	r.hadFX = true
}

// greys is the range of brightness in use, so that a look with two colours
// still shows something at night.
func (r *Renderer) greys(snow float64) (dark, light float64) {
	p := &r.pal
	dark, light = 255, 0
	see := func(cs ...Color) {
		for _, c := range cs {
			cr, cg, cb := c.rgb()
			g := 0.30*cr + 0.59*cg + 0.11*cb
			dark, light = math.Min(dark, g), math.Max(light, g)
		}
	}
	see(p.Sky[0], p.Sky[4], p.Wood[1], p.Wood[4], p.Leaf[1][0], p.Leaf[1][4], p.Grass[1][3], p.Grass[1][0], p.Cloud[0])
	ground := light
	see(p.Snow[0])
	light = ground + (light-ground)*smooth(0.1, 0.5, snow)
	return dark / 255, light / 255
}
