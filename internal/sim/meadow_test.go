package sim

import (
	"math"
	"testing"
)

func TestSwing(t *testing.T) {
	for i, seed := range []string{"462740612", "KILOSU", "REPAGEN", "1", "POPITI"} {
		w := visitWorld([]int{320, 384, 256, 640, 320}[i], seed, 1.5, 14, 0.2)
		runFor(w, 5, nil)
		s := &w.Swing
		if !s.On {
			t.Logf("tree %s has no branch for a swing", seed)
			if _, err := w.Visit("swing"); err == nil {
				t.Errorf("tree %s: a child for no swing", seed)
			}
			continue
		}
		if d := w.ridgeAt(s.X) + seatDepth - s.Y; d < 4 || d > 16 {
			t.Errorf("tree %s: the seat hangs %.1f px above the grass", seed, d)
		}
		if _, err := w.Visit("swing"); err != nil {
			t.Fatal(err)
		}
		high, fast, rode, lx, ly := 0.0, 0.0, 0, s.X, s.Y
		secs := 0.0
		for ; secs < 260 && (secs < 1 || w.Visits.Who != ""); secs += 1.0 / 30 {
			w.Step(1.0/30, w.Now, Music{})
			fast = max(fast, math.Hypot(s.X-lx, s.Y-ly))
			lx, ly = s.X, s.Y
			if v := &w.Visits; len(v.People) == 1 && v.People[0].Pose == SwingOn {
				rode++
				high = max(high, math.Abs(s.Angle))
				if f := v.People[0]; secs > 40 && s.pump > 0 && (math.Abs(f.X-s.X) > 1.5 || math.Abs(f.Y-s.Y-1) > 1.5) {
					t.Fatalf("tree %s, %.1f s: the child is at %.1f, %.1f and the seat at %.1f, %.1f", seed, secs, f.X, f.Y, s.X, s.Y)
				}
			}
		}
		t.Logf("tree %s: rode %d s, up to %.2f rad, seat at most %.1f px a step", seed, rode/30, high, fast)
		if secs > 250 || rode < 40*30 || high < 0.3 || high > 0.6 || fast > 3 {
			t.Errorf("tree %s: the visit took %.0f s", seed, secs)
		}
		w.P.Storm = true
		runFor(w, 60, func() {
			if math.IsNaN(s.Angle) || math.Abs(s.Angle) > 0.76 {
				t.Fatalf("the storm broke the swing: %v", s.Angle)
			}
		})
		w.P.Storm, w.P.Extras.Swing = false, false
		runFor(w, 4, nil)
		if s.On {
			t.Error("the swing cannot be taken down")
		}
	}
}

// Whatever happens to the child, the swing or the tree, nothing breaks.
func TestSwingIsSafe(t *testing.T) {
	for name, do := range map[string]func(w *World){
		"sent away": func(w *World) { w.Visit("none") },
		"rain":      func(w *World) { w.P.Weather = WeatherWet },
		"taken down": func(w *World) {
			w.P.Extras.Swing = false
		},
		"new tree": func(w *World) { w.Replant(99) },
		"sapling":  func(w *World) { w.Tree.SetMature(0.05, 0.1, w.Foliage()) },
	} {
		for _, secs := range []float64{3, 14, 18, 40} {
			w := visitWorld(320, "462740612", 1.5, 14, 0.2)
			runFor(w, 3, nil)
			w.Visit("swing")
			runFor(w, secs, nil)
			do(w)
			x := 0.0
			runFor(w, 60, func() {
				for _, f := range w.Visits.People {
					if x = f.X; math.IsNaN(f.X+f.Y) || f.Y < 20 {
						t.Fatalf("%s after %.0f s: %+v", name, secs, f)
					}
				}
			})
			if name != "taken down" && w.Visits.Who != "" {
				t.Errorf("%s after %.0f s: still here at %.0f", name, secs, x)
			}
			if w.Visits.Who == "" && w.Swing.rider {
				t.Errorf("%s after %.0f s: an invisible rider", name, secs)
			}
		}
	}
}

func TestMeadow(t *testing.T) {
	w := visitWorld(320, "1", 1.2, 13, 0.1)
	m := &w.Meadow
	rested, most := 0, 0
	runFor(w, 120, func() {
		most = max(most, len(m.Butterflies))
		for _, b := range m.Butterflies {
			if b.Rest > 0 {
				rested++
			}
			if d := b.Y - w.ridgeAt(b.X); math.IsNaN(b.X+b.Y) || d > 27 || d < -90 {
				t.Fatalf("a butterfly is lost: %+v", b)
			}
		}
	})
	if most < 2 || most > 4 || rested < 100 {
		t.Errorf("%d butterflies, resting for %d steps", most, rested)
	}
	w.P.Time = 23
	runFor(w, 60, nil)
	if len(m.Butterflies) > 0 {
		t.Error("butterflies at night")
	}

	grown := func() (n int) {
		for _, q := range m.Mushrooms {
			if q.Size > 0.4 {
				n++
			}
		}
		return n
	}
	w = visitWorld(320, "1", 2.4, 13, 0.1)
	m = &w.Meadow
	runFor(w, 40, nil)
	dry := grown()
	w.P.Weather = WeatherWet
	runFor(w, 80, nil)
	wet := grown()
	w.P.Weather = WeatherClear
	runFor(w, 60, nil)
	after := grown()
	w.P.Season = 3.4
	runFor(w, 60, nil)
	t.Logf("mushrooms: %d dry, %d in the rain, %d a minute later, %d in winter", dry, wet, after, grown())
	if dry >= wet || wet < 6 || after < wet-2 || grown() > 0 {
		t.Error("mushrooms do not follow the rain")
	}
}

func TestHedgehog(t *testing.T) {
	w := visitWorld(320, "1", 1.6, 21.5, 0.1)
	if _, err := w.Visit("hedgehog"); err != nil {
		t.Fatal(err)
	}
	h := &w.Animals.Hedgehog
	runFor(w, 10, nil)
	w.Scare(h.X+2, h.Y-3, 14)
	runFor(w, 1, nil)
	x := h.X
	if h.Act != Curled {
		t.Errorf("it does not roll up: %+v", h.Act)
	}
	runFor(w, 2, nil)
	if h.X != x {
		t.Error("it walks rolled up")
	}
	secs := 0
	for ; secs < 150 && h.On; secs++ {
		runFor(w, 1, nil)
	}
	if secs == 150 || secs < 20 {
		t.Errorf("gone after %d s", secs)
	}
	if _, err := visitWorld(320, "1", 1.5, 12, 0).Visit("hedgehog"); err == nil {
		t.Error("a hedgehog at noon")
	}
}
