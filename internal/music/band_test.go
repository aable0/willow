package music

import (
	"math"
	"math/rand"
)

// A small band whose every note is known, to check what the machine hears.
// All instruments render one hit into a buffer from its start time.

type track struct {
	x    []float64
	hits map[string][]float64 // when each instrument really played
	rng  *rand.Rand
}

func newTrack(sec float64) *track {
	return &track{x: make([]float64, int(sec*Rate)), hits: map[string][]float64{}, rng: rand.New(rand.NewSource(3))}
}

func (t *track) add(name string, at, dur, gain float64, f func(s float64) float64) {
	if name != "" {
		t.hits[name] = append(t.hits[name], at)
	}
	from := int(at * Rate)
	for i := 0; i < int(dur*Rate) && from+i < len(t.x); i++ {
		s := float64(i) / Rate
		edge := math.Min(1, math.Min(s/0.0015, (dur-s)/0.01)) // no clicks at the ends
		t.x[from+i] += gain * edge * f(s)
	}
}

// Kicks: a pitch that falls from high to low, with more or less click.
func (t *track) kick(kind int, at, gain float64) {
	top, end, fall, die, click := 180.0, 50.0, 32.0, 9.0, 0.25
	switch kind {
	case 1: // hard and short
		top, end, fall, die, click = 320, 58, 40, 14, 0.6
	case 2: // deep and soft
		top, end, fall, die, click = 120, 44, 22, 6, 0.06
	}
	t.add("kick", at, 0.4, gain, func(s float64) float64 {
		ph := end*s + (top-end)/fall*(1-math.Exp(-s*fall))
		v := math.Sin(2*math.Pi*ph)*math.Exp(-s*die) + click*(2*t.rng.Float64()-1)*math.Exp(-s*250)
		if kind == 1 {
			v = math.Tanh(2.2*v) * 0.8
		}
		return v
	})
}

func (t *track) snare(at, gain float64) {
	lp := 0.0
	t.add("snare", at, 0.25, gain, func(s float64) float64 {
		n := 2*t.rng.Float64() - 1
		lp += (n - lp) * 0.75
		return 0.8*lp*math.Exp(-s*20) + 0.5*math.Sin(2*math.Pi*195*s)*math.Exp(-s*28)
	})
}

func (t *track) hat(at, gain float64) {
	l1, l2 := 0.0, 0.0
	t.add("hat", at, 0.09, gain, func(s float64) float64 {
		n := 2*t.rng.Float64() - 1
		h := n - l1 // two steps of differencing leave only the top
		l1 = n
		g := h - l2
		l2 = h
		return 0.4 * g * math.Exp(-s*60)
	})
}

func saws(f, s float64, n int) float64 { // band-limited
	v := 0.0
	for k := 1; k <= n && f*float64(k) < 11000; k++ {
		v += math.Sin(2*math.Pi*f*float64(k)*s) / float64(k)
	}
	return v * 0.6
}

// Basses: a held sub, a plucked synth, and a gliding 808.
func (t *track) bass(kind int, at, dur, f, gain float64) {
	t.add("bass", at, dur, gain, func(s float64) float64 {
		switch kind {
		case 1:
			return saws(f, s, 2+int(14*math.Exp(-s*9))) * (0.45 + 0.55*math.Exp(-s*6))
		case 2:
			return math.Tanh(1.8 * math.Sin(2*math.Pi*(f*s+0.15*f*s*s)))
		}
		return math.Sin(2*math.Pi*f*s) + 0.25*math.Sin(4*math.Pi*f*s)
	})
}

func (t *track) pad(at, dur, root, gain float64) {
	t.add("pad", at, dur, gain, func(s float64) float64 {
		v := 0.0
		for i, r := range []float64{1, 1.2, 1.5, 2.006} {
			v += saws(root*r, s+float64(i), 6)
		}
		return 0.4 * v * math.Min(1, s/0.8) * math.Min(1, (dur-s)/0.8)
	})
}

// chop is a cut vocal syllable: a buzz through two formants with some breath.
func (t *track) chop(at, dur, f, gain float64) {
	t.add("note", at, dur, gain, func(s float64) float64 {
		v := 0.0
		for k := 1; k < 24; k++ {
			h := f * float64(k)
			a := math.Exp(-math.Pow((h-750)/320, 2)) + 0.6*math.Exp(-math.Pow((h-1900)/450, 2)) + 0.25/float64(k)
			v += a * math.Sin(2*math.Pi*h*s)
		}
		return 0.4*v*math.Exp(-s*3) + 0.05*(2*t.rng.Float64()-1)
	})
}

// sing is one sung syllable with vibrato and a slide into the note, and an
// "s" in front of it if asked.
func (t *track) sing(at, dur, f, gain float64, ess bool) {
	if ess {
		l := 0.0
		t.add("", at-0.13, 0.14, gain*0.5, func(s float64) float64 {
			n := 2*t.rng.Float64() - 1
			h := n - l
			l = n
			return 0.7 * h * math.Sin(math.Pi*s/0.14)
		})
	}
	ph := 0.0
	t.add("note", at, dur, gain, func(s float64) float64 {
		ph += f * (1 - 0.06*math.Exp(-s*14)) * (1 + 0.012*math.Sin(2*math.Pi*5.5*s)*math.Min(1, s/0.3)) / Rate
		v := 0.0
		for k := 1; k < 22; k++ {
			h := f * float64(k)
			a := math.Exp(-math.Pow((h-600)/300, 2)) + 0.5*math.Exp(-math.Pow((h-1500)/400, 2)) + 0.2/float64(k)
			v += a * math.Sin(2*math.Pi*float64(k)*ph)
		}
		return 0.4 * v * math.Min(1, s/0.04) * math.Min(1, (dur-s)/0.06)
	})
}

func (t *track) piano(at, f, gain float64) {
	t.add("note", at, 1.2, gain, func(s float64) float64 {
		v := 0.0
		for k := 1; k < 9; k++ {
			v += math.Sin(2*math.Pi*f*float64(k)*s) * math.Exp(-s*(2+float64(k))) / float64(k)
		}
		return 0.7 * v
	})
}

var scale = []float64{262, 311, 349, 392, 466, 523, 622}

func (t *track) samples() []float32 { // through a limiter, as records are
	out := make([]float32, len(t.x))
	for i, v := range t.x {
		out[i] = float32(0.6 * math.Tanh(1.3*v))
	}
	return out
}
