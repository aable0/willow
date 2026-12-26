package music

import (
	"math"
	"testing"
)

func hitAt(t, every float64) float64 {
	b := math.Mod(t, every)
	return math.Sin(2*math.Pi*(52*b+6*(1-math.Exp(-b*30)))) * math.Exp(-b*9)
}

func groove(bpm float64) func(t float64) float64 {
	q := 60 / bpm
	return func(t float64) float64 {
		snare := 0.5 * white(t) * math.Exp(-math.Mod(t+q, 2*q)*22)
		return hitAt(t, q) + snare + 0.2*white(t)*math.Exp(-math.Mod(t, q/2)*60)
	}
}

func pluck(t, since, f float64) float64 {
	return math.Exp(-since*7) * (math.Sin(2*math.Pi*f*t) + 0.5*math.Sin(4*math.Pi*f*t))
}

// What plays while the drums are out. None of these change the real tempo.
var breaks = map[string]func(t, q float64) float64{
	"held chords": func(t, q float64) float64 { return pad(t) * (0.7 + 0.3*math.Sin(t*0.9)) },
	"dotted arpeggio": func(t, q float64) float64 { // three sixteenths apart, against the beat
		s := 0.75 * q
		return 0.4*pad(t) + pluck(t, math.Mod(t, s), 330+110*math.Mod(math.Floor(t/s), 3))
	},
	"lazy piano": func(t, q float64) float64 { // each note a little later than the last
		s := q * 1.045
		return 0.3*pad(t) + pluck(t, math.Mod(t, s), 262*math.Pow(1.2, math.Mod(math.Floor(t/s), 4)))
	},
	"loose vocals": func(t, q float64) float64 { // syllables at uneven times
		k := math.Floor(t / 0.37)
		at := k*0.37 + 0.16*math.Abs(white(k))
		if t < at {
			return 0.3 * pad(t)
		}
		return 0.3*pad(t) + pluck(t, t-at, 220+90*math.Abs(white(k+7)))
	},
}

func bpmOf(f Frame) float64 {
	if f.Period == 0 {
		return 0
	}
	return 60 / f.Period
}

func TestTempoHoldsWithoutDrums(t *testing.T) {
	for name, br := range breaks {
		for _, bpm := range []float64{92, 125, 140} {
			t.Run("", func(t *testing.T) {
				t.Parallel()
				q, g := 60/bpm, groove(bpm)
				const in, out = 24.0, 44.0
				x, _ := song(1, part{"all", 56, func(t, u float64) float64 {
					if t < in || t >= out {
						return 0.8*g(t) + 0.3*pad(t)
					}
					return br(t, q)
				}})
				fs := analyse(x)
				off, lost, n, late := 0.0, 0, 0, 0.0
				for i, f := range fs {
					at := float64(i)*frameS + float64(fftSize)/Rate
					if at < in-2 {
						continue
					}
					n++
					if f.Period == 0 {
						lost++
						continue
					}
					off = math.Max(off, math.Abs(bpmOf(f)-bpm)/bpm)
					if at > out && at < out+0.4 { // is it still on the beat when the drums return?
						e := f.Beat - at/q
						late = math.Max(late, math.Abs(e-math.Round(e))*q)
					}
				}
				t.Logf("%-15s %3.0f bpm: strays %4.1f%%, silent %2.0f%% of the time, %3.0f ms off when the drums return", name, bpm, off*100, 100*float64(lost)/float64(n), late*1000)
				if off > 0.02 || lost > 0 || late > 0.09 {
					t.Errorf("%s at %.0f bpm: tempo not held", name, bpm)
				}
			})
		}
	}
}

// Holding on must not mean being stuck.
func TestTempoStillFollowsRealChanges(t *testing.T) {
	for _, c := range [][2]float64{{100, 128}, {128, 92}, {140, 118}} {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			a, b := groove(c[0]), groove(c[1])
			x, _ := song(1, part{"mix", 50, func(t, u float64) float64 { // one song straight into the next
				if t < 25 {
					return 0.8*a(t) + 0.3*pad(t)
				}
				return 0.8*b(t-25) + 0.3*pad(t)
			}})
			took := -1.0
			for i, f := range analyse(x) {
				at := float64(i)*frameS + float64(fftSize)/Rate
				good := math.Abs(bpmOf(f)-c[1]) < 0.02*c[1]
				if at > 25 && good && took < 0 {
					took = at - 25
				} else if at > 25 && !good {
					took = -1
				}
			}
			t.Logf("%.0f to %.0f bpm: followed after %.1f s", c[0], c[1], took)
			if took < 0 || took > 14 {
				t.Errorf("%.0f to %.0f bpm: %.1f s", c[0], c[1], took)
			}
		})
	}
	t.Run("live band", func(t *testing.T) { // speeds up from 100 to 107 over 40 s
		t.Parallel()
		phase := func(t float64) float64 { return (100*t + 7*t*t/80) / 60 }
		x, _ := song(1, part{"x", 40, func(t, u float64) float64 {
			b := math.Mod(phase(t), 1) * 0.58
			return hitAt(b, 9) + 0.3*pad(t)
		}})
		worst := 0.0
		for i, f := range analyse(x) {
			at := float64(i)*frameS + float64(fftSize)/Rate
			if at > 12 {
				e := f.Beat - phase(at)
				worst = math.Max(worst, math.Abs(e-math.Round(e))*0.58)
				if f.Period == 0 {
					worst = 9
				}
			}
		}
		t.Logf("live band: worst error %.0f ms", worst*1000)
		if worst > 0.09 {
			t.Errorf("live band: worst error %.0f ms", worst*1000)
		}
	})
}

// A melody can make the tempo clear long before the first kick. Off-beat notes
// that follow suggest others, faintly, and must not win.
func TestTempoFromAMelodyIsKeptThroughSyncopation(t *testing.T) {
	t.Parallel()
	const bpm = 148.0
	tr := newTrack(70)
	tr.bars(0.2, 25, bpm, func(i int, at, q float64) {
		if i%2 == 0 {
			gain := 0.2
			if i%4 == 0 {
				gain = 0.45
			}
			tr.chop(at, 0.12, scale[(i*2)%7], gain)
		}
	})
	tr.bars(25.2, 69, bpm, func(i int, at, q float64) {
		if i%5 == 0 && tr.rng.Intn(4) > 0 || tr.rng.Intn(4) == 0 { // loose groups of five sixteenths suggest 118
			tr.chop(at, 0.15, scale[i%7], 0.2+0.25*tr.rng.Float64())
		}
	})
	found, off := 0.0, 0.0
	for i, f := range analyse(tr.samples()) {
		at := float64(i) * frameS
		if found == 0 && f.Period > 0 && math.Abs(bpmOf(f)-bpm) < 2 && f.Steady > 0.7 {
			found = at
		}
		if at > 15 {
			off = math.Max(off, math.Abs(bpmOf(f)-bpm)/bpm)
		}
	}
	t.Logf("tempo clear after %.1f s, strays %.1f%% later", found, off*100)
	if found == 0 || found > 12 || off > 0.025 {
		t.Errorf("clear after %.1f s, strays %.1f%%", found, off*100)
	}
}

// Songs like to go silent for a moment before a drop. The beat must come out
// of the gap where the song does.
func TestBeatRunsThroughAGap(t *testing.T) {
	t.Parallel()
	const q = 60.0 / 128
	tr := newTrack(24)
	tr.bars(0, 23, 128, func(i int, at, _ float64) {
		if i%4 == 0 && (at < 16*q*2-0.01 || at > 16*q*2+0.8) {
			tr.kick(1, at, 0.8)
			tr.hat(at+q/2, 0.3)
		}
	})
	worst := 0.0
	for i, f := range analyse(tr.samples()) {
		at := float64(i)*frameS + float64(fftSize)/Rate
		if at < 9 || at > 20 {
			continue
		}
		if f.Period == 0 {
			t.Fatalf("no beat at %.1f s", at)
		}
		e := f.Beat - at/q
		worst = math.Max(worst, math.Abs(e-math.Round(e))*q)
	}
	t.Logf("at most %.0f ms off", worst*1000)
	if worst > 0.05 {
		t.Errorf("%.0f ms off the beat", worst*1000)
	}
}
