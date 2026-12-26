package sim

import "math"

// Mood leans the whole scene one way without touching the user's settings:
// while it is on, Step works with an adjusted copy of them, and the painter
// shades its colours. Switching it off brings back exactly what was there.
type Mood string

const (
	Cozy        Mood = "cozy"
	Melancholic Mood = "melancholic"
	Epic        Mood = "epic"
	Dreamy      Mood = "dreamy"
)

var Moods = [4]Mood{Cozy, Melancholic, Epic, Dreamy}

// MoodMix is how much of each mood is felt right now, in the order of Moods.
type MoodMix [4]float64

func (w *World) stepMood(dt float64) {
	for i, m := range Moods {
		to := 0.0
		if w.P.Mood == m {
			to = 1
		}
		w.Mood[i] = approach(w.Mood[i], to, 1.6, dt)
		if math.Abs(w.Mood[i]-to) < 0.004 {
			w.Mood[i] = to
		}
	}
}

// mooded returns the settings as the mood bends them.
func (w *World) mooded() Params {
	p := w.P
	to := func(v *float64, target, k float64) { *v += (target - *v) * k }
	wind := func(strength, k float64) { // keeps the direction
		size := math.Hypot(p.Wind, p.Lift)
		if size < 0.02 {
			to(&p.Wind, strength, k)
			return
		}
		f := 1 + (strength/size-1)*k
		p.Wind, p.Lift = clamp(p.Wind*f, -1, 1), clamp(p.Lift*f, -1, 1)
	}
	if k := w.Mood[0]; k > 0 { // cozy: soft air, birds at rest
		wind(0.16, k)
		to(&p.Gusts, 0.25*p.Gusts, k)
		to(&p.Shift, 0.6*p.Shift, k)
		to(&p.Perch, math.Max(p.Perch, 0.85), k)
		to(&p.Leaves, math.Min(p.Leaves, 0.25), k)
	}
	if k := w.Mood[1]; k > 0 { // melancholic: leaves let go, few birds, alone
		wind(0.28, k)
		to(&p.Leaves, math.Max(p.Leaves, 0.5), k)
		to(&p.Birds, 0.3*p.Birds, k)
		to(&p.Flock, 0.1, k)
	}
	if k := w.Mood[2]; k > 0 { // epic: big weather, tight flocks
		wind(0.52, k) // gusts go far beyond; between them leaves grow back
		to(&p.Gusts, math.Max(p.Gusts, 0.85), k)
		to(&p.Leaves, 0.12, k)
		to(&p.Growth, math.Max(p.Growth, 0.85), k)
		to(&p.Flock, math.Max(p.Flock, 0.9), k)
		to(&p.Perch, 0.4*p.Perch, k)
	}
	if k := w.Mood[3]; k > 0 { // dreamy: everything floats
		wind(0.14, k)
		to(&p.Lift, 0.12, k)
		to(&p.Gravity, math.Min(p.Gravity, 0.3), k) // leaves hang in the air
		to(&p.Leaves, math.Max(p.Leaves, 0.45), k)
		to(&p.Shift, 0.6, k)
		to(&p.Gusts, 0.2, k)
	}
	return p
}

// windGain is how strongly music may blow in this mood.
func (w *World) windGain() float64 {
	return 1 - 0.4*w.Mood[0] - 0.25*w.Mood[1] + 0.35*w.Mood[2] - 0.4*w.Mood[3]
}
