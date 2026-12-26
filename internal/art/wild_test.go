package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

func wildWorld(season, hour, wind float64, wet bool, extras ...string) *sim.World {
	p := sim.DefaultParams()
	p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Wind, p.Shift, p.Birds, p.Weather = false, false, season, hour, wind, 0, 0, sim.WeatherClear
	if wet {
		p.Weather = sim.WeatherWet
	}
	p.Extras = sim.Extras{}
	for _, e := range extras {
		*p.Extras.Get(e) = true
	}
	w := sim.NewWorld(320, 200, p, 1, time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC))
	w.Tree.SetMature(1, p.Height, w.Foliage())
	return w
}

// Each extra must turn up at its own time, keep away at other times, and never
// change anything about the scene around it.
func TestExtras(t *testing.T) {
	seen := map[string]func(v *sim.Wild) bool{
		"fireflies": func(v *sim.Wild) bool { return len(v.Fireflies) > 8 },
		"seeds":     func(v *sim.Wild) bool { return len(v.Seeds) > 4 },
		"geese":     func(v *sim.Wild) bool { return len(v.Geese) > 4 },
		"meteors":   func(v *sim.Wild) bool { return len(v.Meteors) > 0 && v.Meteors[0].Tail > 5 },
		"mist":      func(v *sim.Wild) bool { return v.Mist > 0.3 },
		"splashes":  func(v *sim.Wild) bool { return len(v.Splashes) > 3 },
	}
	for _, c := range []struct {
		name         string
		season, hour float64
		wet          bool
		offS, offH   float64
	}{
		{"fireflies", 1.4, 23, false, 1.4, 12},
		{"seeds", 1.0, 11, false, 3.3, 11},
		{"geese", 2.5, 14, false, 1.5, 14},
		{"meteors", 1.5, 1, false, 1.5, 12},
		{"mist", 2.3, 7, false, 2.3, 14},
		{"splashes", 1.5, 14, true, 3.4, 14},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			on, plain, off := wildWorld(c.season, c.hour, 0.1, c.wet, c.name), wildWorld(c.season, c.hour, 0.1, c.wet), wildWorld(c.offS, c.offH, 0.1, c.wet, c.name)
			came := false
			for i := 0; i < 60*40; i++ {
				for _, w := range []*sim.World{on, plain, off} {
					w.Step(1.0/60, w.Now, sim.Music{})
				}
				came = came || seen[c.name](&on.Wild)
				if seen[c.name](&off.Wild) {
					t.Fatalf("showed up at the wrong time")
				}
			}
			if !came {
				t.Errorf("never showed up")
			}
			for i := range on.Tree.Nodes {
				if on.Tree.Nodes[i].X != plain.Tree.Nodes[i].X {
					t.Fatal("changed how the tree moves")
				}
			}
			if len(on.Falling) != len(plain.Falling) {
				t.Error("changed the falling leaves")
			}
		})
	}
}

// Mist drifts through a fixed dither pattern. A pixel that changes and changes
// straight back is a flash; there must be next to none.
func TestMistDoesNotFlash(t *testing.T) {
	w := wildWorld(2.3, 7, 0.3, false, "mist")
	w.P.Leaves = 0
	for i := 0; i < 600; i++ {
		w.Step(1.0/60, w.Now, sim.Music{})
	}
	r := NewRenderer(320, 200)
	var a, b []Color
	flashes, moved, frames := 0, 0, 600
	for i := 0; i < frames; i++ {
		w.Step(1.0/60, w.Now, sim.Music{})
		r.refresh(w)
		for k := range r.C.Pix {
			r.C.Pix[k] = 0
		}
		r.wildBehind(w)
		if a != nil {
			for k, v := range r.C.Pix {
				if v != b[k] {
					moved++
					if v == a[k] {
						flashes++
					}
				}
			}
		}
		a, b = b, append([]Color(nil), r.C.Pix...)
		if i == 0 {
			a = b
		}
	}
	t.Logf("per frame: %.1f pixels change, %.2f flash", float64(moved)/float64(frames), float64(flashes)/float64(frames))
	if moved == 0 || float64(flashes)/float64(frames) > 2 {
		t.Errorf("mist flashes: %d in %d frames", flashes, frames)
	}
}
