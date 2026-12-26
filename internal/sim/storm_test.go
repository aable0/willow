package sim

import (
	"math"
	"testing"
	"time"
)

func TestStorm(t *testing.T) {
	w := visitWorld(320, "462740612", 2.43, 15, 0.2)
	w.P.Leaves = 0.44
	run := func(secs float64, each func()) {
		for range int(secs * 60) {
			w.Step(1.0/60, w.Now, Music{})
			if each != nil {
				each()
			}
		}
	}
	leaves := func() (n int) {
		for i := range w.Tree.Leaves {
			if w.Tree.Leaves[i].Grow > 0.5 {
				n++
			}
		}
		return n
	}
	run(5, nil)
	before, had := w.P, leaves()
	if _, err := w.Visit("picnic"); err != nil {
		t.Fatal(err)
	}
	run(20, nil)
	w.P.Storm = true
	least, most, bolts, was := 0.0, 0.0, 0, 0
	run(240, func() {
		v := w.Wind.At(w.RootX())
		least, most = min(least, v), max(most, v)
		if n := len(w.Storm.Bolts); n > was {
			bolts++
		}
		was = len(w.Storm.Bolts)
		if was > 1 {
			t.Fatal("two bolts at once")
		}
	})
	t.Logf("wind %.2f..%.2f, %d bolts, %d of %d leaves left, %d birds", least, most, bolts, leaves(), had, len(w.Birds))
	if least > -1 || most < 1 {
		t.Error("the storm does not blow both ways")
	}
	if bolts < 10 || bolts > 48 {
		t.Errorf("%d bolts in four minutes", bolts)
	}
	if n := leaves(); n < had/4 || n > had*95/100 {
		t.Errorf("%d of %d leaves left after four minutes", n, had)
	}
	if w.Wet < 0.95 || len(w.Birds) > 0 || w.Visits.Who != "" || w.Welcoming() {
		t.Errorf("wet %.2f, %d birds, %q is here, welcoming %v", w.Wet, len(w.Birds), w.Visits.Who, w.Welcoming())
	}
	w.P.Storm = false
	run(25, nil)
	if w.P != before {
		t.Error("the storm changed the settings")
	}
	if w.Storm.Power != 0 || w.Wet > 0.05 || len(w.Storm.Bolts) > 0 || math.Abs(w.Wind.x-0.2) > 0.1 {
		t.Errorf("after the storm: power %.2f, wet %.2f, wind %.2f", w.Storm.Power, w.Wet, w.Wind.x)
	}
}

// Whoever moves the wind sees the tree go there at once, however wild the
// gusts are set.
func TestWindAnswersTheHand(t *testing.T) {
	for _, gusts := range []float64{0, 0.6, 1} {
		p := DefaultParams()
		p.Wind, p.Shift, p.Gusts, p.Birds = 0.6, 0, gusts, 0
		w := NewWorld(320, 200, p, 462740612, time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC))
		w.Tree.SetMature(1, p.Height, w.Foliage())
		run := func(n int) {
			for range n {
				w.Step(1.0/60, w.Now, Music{})
			}
		}
		run(1200)
		w.P.Wind = -0.6
		run(36)
		soon := w.Wind.At(w.RootX())
		run(60)
		later := w.Wind.At(w.RootX())
		t.Logf("gusts %.1f: %.2f after 0.6 s, %.2f after 1.6 s", gusts, soon, later)
		if soon > -0.35 || math.Abs(later+0.6) > 0.15 {
			t.Error("the wind does not follow the hand")
		}
	}
}
