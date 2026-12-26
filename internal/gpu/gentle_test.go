package gpu

import (
	"testing"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/sim"
)

// restless counts how often a pixel of the scene changes in a second, and how
// often it changes straight back within an eighth of a second. The second kind
// is shimmer: too quick to follow, and tiring.
func restless(t *testing.T, wind float64, mood sim.Mood, music, gentle bool) (changes, shimmer float64) {
	s := scene{"", 320, 200, 1.5, 13, wind, 0, 1, 1, false, 295160835, 1}
	w := s.world()
	p := &w.P
	p.Shift, p.Gusts, p.Leaves, p.Mood, p.Birds, p.Music, p.Gentle = 1, 0.3, 0.3, mood, 0, music, gentle
	p.Effects = allEffects()
	pr, err := New(s.w, s.h)
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Free()
	r := art.NewRenderer(s.w, s.h)
	n := s.w * s.h
	now, before, since := make([]art.Color, n), make([][2]art.Color, n), make([]int, n)
	const settle, secs = 6 * 60, 5
	for i := range settle + 60*secs {
		m := sim.Music{}
		if music {
			m = sim.Music{Active: true, Intensity: 0.7, Parts: sim.Parts{Kick: 1, Hats: 0.7, Bass: 0.7, Snare: 1, SnareHit: float64(i % 60 / 59)}, Beat: float64(i) / 30, Period: 0.5, Steady: 1}
		}
		w.Step(1.0/60, w.Now, m)
		if i < settle-1 {
			continue
		}
		pr.Paint(r.Prepare(w))
		pr.Read(now)
		for k, c := range now {
			if b := &before[k]; c != b[0] {
				if i >= settle {
					changes++
					if c == b[1] && i-since[k] <= 8 {
						shimmer++
					}
				}
				*b, since[k] = [2]art.Color{c, b[0]}, i
			}
		}
	}
	each := float64(n * secs)
	return changes / each, shimmer / each
}

func TestGentleModeIsCalm(t *testing.T) {
	offscreen(t)
	for _, c := range []struct {
		name  string
		wind  float64
		mood  sim.Mood
		music bool
	}{{"storm", 1, "", false}, {"epic", 0.5, "epic", false}, {"music", 0.4, "", true}} {
		a, as := restless(t, c.wind, c.mood, c.music, false)
		b, bs := restless(t, c.wind, c.mood, c.music, true)
		t.Logf("%s: changes %.2f to %.2f, shimmer %.2f to %.2f a second", c.name, a, b, as, bs)
		if b > 0.45*a || bs > 0.35*as {
			t.Errorf("%s: gentle mode takes away too little", c.name)
		}
		if b < 0.1 {
			t.Errorf("%s: gentle mode stops everything", c.name)
		}
	}
}
