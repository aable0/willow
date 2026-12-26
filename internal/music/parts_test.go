package music

import (
	"math"
	"slices"
	"testing"
)

// bars calls f for every sixteenth note.
func (t *track) bars(from, to, bpm float64, f func(i int, at, q float64)) {
	q := 60 / bpm
	for i := 0; from+float64(i)*q/4 < to-0.01; i++ {
		f(i, from+float64(i)*q/4, q)
	}
}

func (t *track) pads(from, to, gain float64) {
	for a := from; a < to; a += 4 {
		t.pad(a, math.Min(4.4, to-a), []float64{196, 175, 220}[int(a/4)%3], gain)
	}
}

func every(i, n, off int) bool { return i%n == off }

// Seven little songs. They differ in what tends to be confused.
var bands = map[string]func() *track{
	"house with a held sub": func() *track {
		t := newTrack(20)
		t.pads(0, 20, 0.22)
		t.bars(0.3, 19.5, 125, func(i int, at, q float64) {
			if every(i, 4, 0) {
				t.kick(0, at, 0.8)
			}
			if every(i, 8, 4) {
				t.snare(at, 0.5)
			}
			if every(i, 2, 0) {
				t.hat(at, 0.25)
			}
			if every(i, 8, 2) {
				t.bass(0, at, q*1.6, []float64{55, 49, 62}[i/16%3], 0.4)
			}
		})
		return t
	},
	"plucked bass, hard kick, chops": func() *track {
		t := newTrack(20)
		t.bars(0.3, 19.5, 128, func(i int, at, q float64) {
			if every(i, 4, 0) {
				t.kick(1, at, 0.8)
			}
			if every(i, 8, 4) {
				t.snare(at, 0.6)
			}
			if every(i, 2, 0) {
				t.bass(1, at, q*0.45, []float64{49, 49, 58, 65}[i/8%4], 0.4)
			}
			if every(i, 4, 2) {
				t.hat(at, 0.3)
			}
			if every(i, 3, 0) {
				t.chop(at, 0.14, scale[i%7], 0.3)
			}
		})
		return t
	},
	"half-time, 808 and a singer": func() *track {
		t := newTrack(24)
		t.pads(0, 24, 0.22)
		t.bars(0.3, 23.5, 140, func(i int, at, q float64) {
			if every(i, 16, 0) || every(i, 16, 10) {
				t.kick(2, at, 0.9)
			}
			if every(i, 16, 8) {
				t.snare(at, 0.7)
			}
			t.hat(at, 0.2)
			if every(i, 16, 0) {
				t.bass(2, at, q*3, 46, 0.5)
			}
			if every(i, 8, 4) {
				t.sing(at, q*1.4, scale[(i/8)%7], 0.35, every(i, 16, 4))
			}
		})
		return t
	},
	"breakbeat and piano": func() *track {
		t := newTrack(20)
		t.bars(0.3, 19.5, 165, func(i int, at, q float64) {
			switch i % 16 {
			case 0, 2, 10:
				t.kick(0, at, 0.8)
			case 4, 12:
				t.snare(at, 0.6)
			case 7, 9:
				t.snare(at, 0.25)
			}
			if every(i, 2, 0) {
				t.hat(at, 0.25)
			}
			if every(i, 4, 0) {
				t.piano(at, scale[(i/4)%7], 0.3)
			}
			if every(i, 8, 0) {
				t.bass(0, at, q*1.9, 55, 0.4)
			}
		})
		return t
	},
	"bass and a singer, no drums": func() *track {
		t := newTrack(20)
		t.bars(0.3, 19.5, 110, func(i int, at, q float64) {
			if every(i, 2, 0) {
				t.bass(1, at, q*0.45, []float64{49, 58, 65}[i/8%3], 0.5)
			}
			if every(i, 8, 4) {
				t.sing(at, q*1.5, scale[(i/8*3)%7], 0.4, true)
			}
		})
		return t
	},
	"808 and piano, no drums": func() *track {
		t := newTrack(20)
		t.bars(0.3, 19.5, 100, func(i int, at, q float64) {
			if every(i, 8, 0) {
				t.bass(2, at, q*1.8, 48, 0.6)
			}
			if every(i, 2, 0) {
				t.piano(at, scale[(i*3)%7], 0.3)
			}
		})
		return t
	},
	// From a real song: everything ducks under the kick and swells back, just
	// where dull open hats play. Claps come on every other kick.
	"ducking synths, claps and open hats": func() *track {
		t := newTrack(20)
		const beat = 60.0 / 148
		soft := 0.0
		t.add("", 0.3, 19.3, 1, func(s float64) float64 {
			duck := math.Min(1, math.Mod(s, beat)/beat*1.8)
			soft += (2*t.rng.Float64() - 1 - soft) * 0.25
			return duck * duck * (0.1*saws(220, s, 20) + 0.1*saws(277, s, 16) + 0.1*saws(330, s, 14) + 0.05*soft)
		})
		t.bars(0.3, 19.5, 148, func(i int, at, q float64) {
			if every(i, 4, 0) {
				t.kick(1, at, 0.8)
			}
			if every(i, 8, 4) {
				t.snare(at, 0.7) // as strong as in the song
			}
			if every(i, 4, 2) {
				last := 0.0
				t.add("hat", at, 0.16, 0.16, func(s float64) float64 {
					n := 2*t.rng.Float64() - 1
					v := n - 0.5*last
					last = n
					return v * math.Exp(-s*16)
				})
			}
		})
		return t
	},
	// Both fooled it in a real song: short notes just above the low end, and a
	// boom that swells, hits and stays.
	"low plucks and booms, no drums": func() *track {
		t := newTrack(20)
		t.pads(0, 20, 0.15)
		t.bars(0.3, 19.5, 148, func(i int, at, q float64) {
			if every(i, 4, 0) || every(i, 16, 7) || every(i, 16, 14) {
				f := []float64{147, 165, 196, 131}[i/8%4]
				t.add("", at, 0.3, 0.6, func(s float64) float64 { return math.Sin(2*math.Pi*f*s) * math.Exp(-s*10) })
			}
			if every(i, 64, 32) {
				t.add("", at, 1.8, 0.8, func(s float64) float64 {
					return (math.Sin(2*math.Pi*52*s) + 0.5*math.Sin(2*math.Pi*130*s)*math.Exp(-math.Max(0, s-0.2)*8)) * math.Min(1, s*5) * math.Exp(-s*0.8)
				})
			}
		})
		return t
	},
	"pad and chops": func() *track {
		t := newTrack(20)
		t.pads(0, 20, 0.22)
		t.bars(0.3, 19.5, 125, func(i int, at, q float64) {
			if every(i, 2, 0) {
				t.chop(at, 0.18, scale[(i*2)%7], 0.3)
			}
		})
		return t
	},
}

// The machine must hear the band that is really playing, hit by hit.
func TestEachPartIsHeard(t *testing.T) {
	for name, make := range bands {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			tr := make()
			got := map[string][]float64{}
			var kick, snare, hats, n float64
			for i, f := range analyse(tr.samples()) {
				at := float64(i)*frameS + float64(fftSize)/2/Rate
				for _, h := range []struct {
					name string
					v    float64
					wait int
				}{{"kick", f.KickHit, drumWait}, {"snare", f.SnareHit, drumWait}, {"hat", f.HatHit, drumWait}, {"note", f.NoteHit, 0}} {
					if h.v > 0 {
						got[h.name] = append(got[h.name], at-float64(h.wait)*frameS)
					}
				}
				if at > 6 && at < 19 {
					kick, snare, hats, n = kick+f.Kick, snare+f.Snare, hats+f.Hats, n+1
				}
			}
			for _, c := range []struct {
				name  string
				find  float64
				wrong int // known weakness: an 808 with a piano, without drums, has snares
			}{{"kick", 0.8, 3}, {"snare", 0.95, 6}, {"hat", 0.72, 4}, {"note", 0.5, 3}} {
				used := map[int]bool{}
				ok, want := 0, 0
				for _, w := range tr.hits[c.name] {
					// Nobody hears a hat under a snare: it need not be found.
					hidden := c.name == "hat" && slices.ContainsFunc(tr.hits["snare"], func(s float64) bool { return math.Abs(s-w) < 0.03 })
					if !hidden {
						want++
					}
					for j, g := range got[c.name] {
						if !used[j] && math.Abs(g-w) < 0.06 {
							used[j] = true
							if !hidden {
								ok++
							}
							break
						}
					}
				}
				wrong := 0
				for j, g := range got[c.name] {
					// The click of a kick or a snare has as much top as a hat.
					click := c.name == "hat" && slices.ContainsFunc(append(slices.Clone(tr.hits["kick"]), tr.hits["snare"]...),
						func(v float64) bool { return math.Abs(v-g) < 0.06 })
					if !used[j] && !click {
						wrong++
					}
				}
				t.Logf("%-5s %3d of %3d found, %d wrong", c.name, ok, want, wrong)
				if float64(ok) < c.find*float64(want) || wrong > c.wrong+want/20 {
					t.Errorf("%s: %d of %d found, %d wrong", c.name, ok, want, wrong)
				}
			}
			for _, c := range []struct {
				name  string
				v     float64
				stray float64
			}{{"kick", kick / n, 0.05}, {"snare", snare / n, 0.25}, {"hat", hats / n, 0.05}} {
				if len(tr.hits[c.name]) > 0 && c.v < 0.3 || len(tr.hits[c.name]) == 0 && c.v > c.stray {
					t.Errorf("%s part %.2f with %d hits played", c.name, c.v, len(tr.hits[c.name]))
				}
			}
		})
	}
}

// intro is the case that went wrong: pads, then chops at 12.96 s that are still
// the intro, drums at 28.32 s, a break at 47.52 s, everything back at 60.96 s.
const drumsIn, drumsOut, comeback = 28.32, 47.52, 60.96

func intro() *track {
	t := newTrack(76)
	t.pads(0, 76, 0.12)
	t.bars(12.96, 76, 125, func(i int, at, q float64) {
		if every(i, 2, 0) && at < comeback {
			t.chop(at, 0.2, scale[(i*2)%7], 0.15)
		}
		if at < drumsIn-0.01 || at >= drumsOut-0.01 && at < comeback-0.01 {
			return
		}
		if every(i, 4, 0) {
			t.kick(0, at, 0.8)
		}
		if every(i, 8, 4) {
			t.snare(at, 0.5)
		}
		if every(i, 4, 2) {
			t.hat(at, 0.25)
			t.bass(0, at, q*0.7, 55, 0.5)
		}
	})
	return t
}

func TestIntroStaysCalmAndDrumsAnswerFast(t *testing.T) {
	t.Parallel()
	fs := analyse(intro().samples())
	time := func(i int) float64 { return float64(i)*frameS + float64(fftSize)/Rate }
	top, reach, calm := 0.0, -1.0, -1.0
	beatless, held := 0, 0 // frames with a tempo but no kick, and held ones
	var drops []float64
	for i, f := range fs {
		at := time(i)
		if at < drumsIn {
			top = math.Max(top, f.Intensity)
			if f.Period > 0 {
				beatless++
				if f.NoDrums {
					held++
				}
			}
		}
		if at > drumsIn && reach < 0 && f.Intensity > 0.5 {
			reach = at - drumsIn
		}
		if at > drumsOut && calm < 0 && f.Intensity < 0.35 {
			calm = at - drumsOut
		}
		if f.Drop > 0 {
			drops = append(drops, at)
		}
	}
	t.Logf("strongest before the drums %.2f; strong %.2f s after they start, calm %.2f s after they stop; drops at %.2f", top, reach, calm, drops)
	if beatless == 0 || held != beatless {
		t.Errorf("beat mode without a kick: held in %d of %d frames", held, beatless)
	}
	if top > 0.35 {
		t.Errorf("the intro storms: %.2f", top)
	}
	if reach < 0 || reach > 1 || calm < 0 || calm > 2 {
		t.Errorf("too slow: %.2f s up, %.2f s down", reach, calm)
	}
	// The first time takes three kicks to believe, later it goes at once.
	if len(drops) != 2 || drops[0] < drumsIn || drops[0] > drumsIn+1 || drops[1] < comeback || drops[1] > comeback+0.45 {
		t.Errorf("drops at %.2f, want them just after %.2f and %.2f", drops, drumsIn, comeback)
	}
}

// The next song must be judged by itself, also when it follows without a gap.
func TestNewSongStartsFresh(t *testing.T) {
	t.Parallel()
	loud, soft := bands["plucked bass, hard kick, chops"]().samples(), bands["pad and chops"]().samples()
	a := NewAnalyzer()
	a.Push(loud)
	a.NewSong()
	fs := a.Push(soft)
	late := 0.0
	for i, f := range fs {
		if at := float64(i) * frameS; at > 1.5 {
			late = math.Max(late, f.Intensity)
		}
		if f.Drop > 0 || f.Kick > 0.1 {
			t.Fatalf("the old song lingers: %+v", f)
		}
	}
	if late > 0.35 {
		t.Errorf("a soft song after a loud one: %.2f", late)
	}
}
