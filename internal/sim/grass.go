package sim

import "math"

// GrassCell is how many pixels of hill share one patch of grass.
const GrassCell = 4

// GrassSkew makes wave fronts cross the hill at a slant: a spot lower on the
// slope looks up the patch this many columns further along per row.
const GrassSkew = 1.3

// Patch is a strip of grass with weight: it is pushed by the wind and swings
// back, so it cannot jump from one frame to the next.
type Patch struct {
	Lean  float64 // follows the wind, about -2..2
	Phase float64 // sway angle, accumulated so a change of speed never skips
	Sheen float64 // 0..1, a gust is passing and shows the pale side
	Stand float64 // -1 pressed flat .. 1 drawn upwards
	Beat  float64 // ripple from the music, on top of Lean
	speed float64
}

// ring is one wave running outwards through the grass from the trunk.
type ring struct{ reach, amp float64 }

const maxRings = 24

func (w *World) stepRings(dt float64) {
	keep := w.rings[:0]
	for _, r := range w.rings {
		if r.reach += 105 * dt; r.reach < float64(w.W) {
			keep = append(keep, r)
		}
	}
	w.rings = keep
}

func (w *World) stepGrass(dt float64) {
	w.Wind.sample(w.W)
	if n := (w.W+80)/GrassCell + 1; len(w.Grass) != n {
		w.Grass = make([]Patch, n)
		for i := range w.Grass {
			w.Grass[i].Lean = w.Wind.At(float64(i * GrassCell))
		}
	}
	const freq, damp = 5.6, 0.30 // loose, so grass swings back past upright
	speed := w.Wind.Speed()
	root := w.RootX()
	settle, shine := math.Exp(-dt/0.25), math.Exp(-dt/0.22)
	for i := range w.Grass {
		g := &w.Grass[i]
		x := float64(i * GrassCell)
		flow := w.Wind.at(x)
		air := flow.air + w.Wind.mouse(x, max(w.Wind.mouseY, w.ridgeAt(x))) // the mouse is on the grass, or above it
		// Short waves run with the wind and make the hill roll like water.
		roll := noise((x-w.Wind.phase*1.1-w.T*6)/15, 5) - 0.5
		target := clamp(air+roll*(0.35+1.5*math.Min(speed, 1)), -1.9, 1.9)
		g.speed += (freq*freq*(target-g.Lean) - 2*damp*freq*g.speed) * dt
		g.Lean += g.speed * dt
		g.Phase = math.Mod(g.Phase+(2.0+2.6*math.Abs(g.Lean))*dt, 2*math.Pi)
		stand := clamp(flow.up, -1, 1)
		g.Stand = stand + (g.Stand-stand)*settle
		wave := (math.Abs(air) - math.Abs(w.Wind.x)*0.9) + 1.3*roll*math.Min(speed+0.25, 1)
		sheen := clamp(wave*1.5, 0, 1)
		g.Sheen = sheen + (g.Sheen-sheen)*shine

		// Each beat sends a ring outwards from the trunk.
		g.Beat = 0
		for _, r := range w.rings {
			d := math.Abs(x - root)
			u := (d - r.reach) / 13
			if u < -2.5 || u > 2.5 {
				continue
			}
			g.Beat += math.Copysign(0.95*r.amp*math.Exp(-u*u-d/170)*smooth(0, 14, r.reach), x-root)
		}
		g.Beat = clamp(g.Beat, -1.2, 1.2)
		if w.dance > 0.01 {
			d := math.Abs(x - root)
			at := w.beat - d/110 // peaks as the ring passes
			swell := 0.5 + 0.5*(math.Cos(2*math.Pi*at)*(1-w.half)+math.Cos(math.Pi*at)*w.half)
			g.Beat += math.Copysign(0.5*w.dance*swell*swell*math.Exp(-d/190), x-root)
		}
	}
}

// GrassIndex is the patch for a point on the hill, depth rows below the ridge.
func (w *World) GrassIndex(x, depth int) int {
	i := int(float64(x)+GrassSkew*float64(depth)) / GrassCell
	return max(0, min(i, len(w.Grass)-1))
}

// GrassAt returns the patch for a point on the hill.
func (w *World) GrassAt(x, depth int) *Patch { return &w.Grass[w.GrassIndex(x, depth)] }
