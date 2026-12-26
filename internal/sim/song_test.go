package sim

import (
	"math"
	"testing"
)

// song is a made-up track at 125 bpm: verse, quiet break, drop, loud part.
func song(t float64) Music {
	m := Music{Active: true, Beat: t / 0.48, Period: 0.48, Steady: 0.9, Parts: Parts{Hats: 0.3}, Intensity: 0.45}
	switch {
	case t > 40 && t < 52:
		m.Intensity = 0.15
	case t >= 52:
		m.Intensity = 0.9
	}
	if t >= 52 && t < 52+1.0/60 {
		m.Drop = 1
	}
	return m
}

func corr(a, b []float64) float64 {
	var ma, mb, sab, saa, sbb float64
	for i := range a {
		ma, mb = ma+a[i]/float64(len(a)), mb+b[i]/float64(len(b))
	}
	for i := range a {
		sab, saa, sbb = sab+(a[i]-ma)*(b[i]-mb), saa+(a[i]-ma)*(a[i]-ma), sbb+(b[i]-mb)*(b[i]-mb)
	}
	return sab / math.Sqrt(saa*sbb)
}

// Two trees with different pasts hear the same song. Wind that has its cause
// in the music blows the same on both; anything else is random.
func TestMusicIsTheCauseOfTheWind(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Music, p.Shift, p.Gusts, p.Wind = true, 0.5, 0, -0.35
	a, b := world(p), world(p)
	run(b, 137)
	var wa, wb []float64
	for i := 0; i < 60*50; i++ {
		now := float64(i) / 60
		a.Step(1.0/60, noon, song(now))
		b.Step(1.0/60, noon, song(now))
		if now > 8 {
			wa, wb = append(wa, a.Wind.At(a.RootX())), append(wb, b.Wind.At(a.RootX()))
		}
	}
	c := corr(wa, wb)
	t.Logf("same wind on both trees: %.2f", c)
	if c < 0.85 {
		t.Errorf("the wind is not the music's: correlation %.2f", c)
	}
}

// twins steps two equal worlds through the same song; only one gets the change.
func twins(p Params, sec float64, change func(m *Music, now float64), look func(plain, changed *World, now float64)) {
	p.Birds = 0
	a, b := world(p), world(p)
	for i := 0; i < int(sec*60); i++ {
		now := float64(i) / 60
		m := song(now)
		a.Step(1.0/60, noon, m)
		change(&m, now)
		b.Step(1.0/60, noon, m)
		look(a, b, now)
	}
}

// Music sends a gust only when kick and bass come back, and none at all when
// the user has set gusts to nothing.
func TestDropGustObeysTheGustsSetting(t *testing.T) {
	t.Parallel()
	for _, gusts := range []float64{0, 0.6} {
		p := DefaultParams()
		p.Music, p.Gusts = true, gusts
		top, reach := 0.0, -1.0
		twins(p, 9, func(m *Music, now float64) {
			if now == 6 {
				m.Drop = 1
			}
		}, func(a, b *World, now float64) {
			d := math.Abs(b.Wind.At(b.RootX()) - a.Wind.At(a.RootX()))
			top = math.Max(top, d)
			if reach < 0 && d > 0.4 {
				reach = now - 6
			}
		})
		t.Logf("gusts %.1f: strength %.2f, at the tree after %.2f s", gusts, top, reach)
		if gusts == 0 && top != 0 || gusts > 0 && (reach < 0 || reach > 0.25) {
			t.Errorf("gusts %.1f: strength %.2f after %.2f s", gusts, top, reach)
		}
	}
}

// Each part of the band moves its own thing.
func TestPartsMoveTheirOwnThing(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Music = true
	// How far the tip of the crown is moved between two equal trees.
	apart := func(a, b *World) float64 {
		best := 0
		for i := range a.Tree.Nodes {
			if a.Tree.Nodes[i].Y < a.Tree.Nodes[best].Y {
				best = i
			}
		}
		return math.Abs(b.Tree.Nodes[best].X - a.Tree.Nodes[best].X)
	}

	lean, after := 0.0, 0.0
	twins(p, 12, func(m *Music, now float64) {
		if now > 5 && now < 9 {
			m.Bass = 1
		}
	}, func(a, b *World, now float64) {
		d := apart(a, b)
		if now < 9 {
			lean = math.Max(lean, d)
		} else if now > 11.5 {
			after = math.Max(after, d)
		}
	})
	t.Logf("bass leans the top by %.1f px, %.2f px are left 2.5 s later", lean, after)
	if lean < 2.5 || lean > 14 || after > 1 {
		t.Errorf("bass: %.1f px, then %.2f", lean, after)
	}

	shake, left := 0.0, 0.0
	twins(p, 8, func(m *Music, now float64) {
		m.Snare = 1
		if now == 5 {
			m.SnareHit = 1
		}
	}, func(a, b *World, now float64) {
		for _, i := range a.Tree.leafy {
			d := math.Abs(b.Tree.Nodes[i].Air.Shiver - a.Tree.Nodes[i].Air.Shiver)
			if now < 5.5 {
				shake = math.Max(shake, d)
			} else if now > 5.9 {
				left = math.Max(left, d)
			}
		}
	})
	t.Logf("a snare shakes the leaves by %.2f, %.3f is left after 0.9 s", shake, left)
	if shake < 0.25 || left > 0.03 {
		t.Errorf("snare: %.2f, then %.3f", shake, left)
	}

	// One note, one wave, running outwards.
	where := map[float64]float64{}
	twins(p, 7, func(m *Music, now float64) {
		if now == 5 {
			m.NoteHit = 1
		}
	}, func(a, b *World, now float64) {
		if now != 5.25 && now != 5.75 {
			return
		}
		best := 0.0
		for i := range a.Grass {
			x := float64(i * GrassCell)
			if d := b.Grass[i].Beat - a.Grass[i].Beat; x > a.RootX() && d > best {
				best, where[now] = d, x-a.RootX()
			}
		}
		if best < 0.2 {
			t.Errorf("no wave in the grass at %.2f s: %.2f", now-5, best)
		}
	})
	t.Logf("a note's wave is %.0f px out after 0.25 s and %.0f px after 0.75 s", where[5.25], where[5.75])
	if d := where[5.75] - where[5.25]; d < 45 || d > 75 {
		t.Errorf("the wave ran %.0f px in half a second", d)
	}
}

func TestMoodLeavesSettingsAlone(t *testing.T) {
	t.Parallel()
	w := world(DefaultParams())
	for _, m := range Moods {
		w.P.Mood = m
		before := w.P
		run(w, 12)
		if w.P != before {
			t.Errorf("%s changed the settings: %+v", m, w.P)
		}
		if w.mooded() == before {
			t.Errorf("%s does nothing", m)
		}
	}
	w.P.Mood = ""
	run(w, 15)
	if w.Mood != (MoodMix{}) {
		t.Errorf("mood lingers: %v", w.Mood)
	}
}

// A mood is something to live with: after minutes of it the summer tree must
// still have its leaves.
func TestMoodsKeepTheTreeGreen(t *testing.T) {
	for _, m := range Moods {
		t.Run(string(m), func(t *testing.T) {
			t.Parallel()
			w := world(DefaultParams())
			w.P.Season, w.P.Mood = 1.5, m
			share := func() float64 {
				n := 0.0
				for i := range w.Tree.Leaves {
					n += w.Tree.Leaves[i].Grow
				}
				return n
			}
			full, least, fell := share(), 1.0, 0
			for i := 0; i < 20; i++ {
				run(w, 10)
				least = math.Min(least, share()/full)
				fell = max(fell, len(w.Falling))
			}
			t.Logf("fewest leaves %.0f%%, most in the air or on the grass %d", least*100, fell)
			if least < 0.6 {
				t.Errorf("only %.0f%% of the leaves left", least*100)
			}
		})
	}
}

// Without drums the tree sways half as often, and gets there without a jerk.
func TestHalfTimeWithoutDrums(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Music, p.Dance = true, 1
	w := world(p)
	turns := func(from, to float64, held bool) (n int, jump float64) {
		last, dir := w.Tree.Dance, 0.0
		for i := int(from * 60); i < int(to*60); i++ {
			m := song(float64(i) / 60)
			m.Intensity, m.Drop, m.NoDrums = 0.5, 0, held
			w.Step(1.0/60, noon, m)
			d := w.Tree.Dance - last
			jump = math.Max(jump, math.Abs(d))
			if d*dir < 0 {
				n++
			}
			if d != 0 {
				dir = d
			}
			last = w.Tree.Dance
		}
		return
	}
	turns(0, 10, false)
	full, j0 := turns(10, 20, false)
	_, j1 := turns(20, 25, true)
	half, _ := turns(25, 35, true)
	t.Logf("turns in 10 s: %d with drums, %d without; largest step %.3f, %.3f in the change", full, half, j0, j1)
	if math.Abs(float64(full)/float64(half)-2) > 0.25 {
		t.Error("not half-time")
	}
	if j1 > j0*1.3 {
		t.Error("the change jerks")
	}
}
