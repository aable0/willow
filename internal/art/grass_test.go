package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

// The grass settings add or take away, and never move what is there already:
// otherwise the meadow would jump while a slider is dragged.
func TestGrassSettings(t *testing.T) {
	t.Parallel()
	p := sim.DefaultParams()
	w := sim.NewWorld(320, 200, p, 1, time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC))
	r := NewRenderer(320, 200)
	grow := func(turf sim.Turf) (all map[blade]bool, flowers int) {
		w.P.Turf = turf
		r.refresh(w)
		all = map[blade]bool{}
		for _, b := range r.blades {
			if b.flower > 0 {
				flowers++
			}
			all[b] = true
		}
		return all, flowers
	}
	usual, _ := grow(sim.Meadow)
	laid := r.laid
	still := sim.Meadow
	still.Motion = 0
	if grow(still); r.laid != laid {
		t.Error("new grass for another motion")
	}
	steps := []float64{0, 0.2, 0.4, 0.5, 0.6, 0.8, 1}
	var before map[blade]bool
	for _, d := range steps {
		turf := sim.Meadow
		turf.Density = d
		now, _ := grow(turf)
		for b := range before {
			if !now[b] {
				t.Fatalf("density %.1f: %+v is gone", d, b)
			}
		}
		if before != nil && len(now) <= len(before) {
			t.Errorf("density %.1f: %d blades, had %d", d, len(now), len(before))
		}
		t.Logf("density %.1f: %d blades", d, len(now))
		before = now
	}
	last := -1
	for _, f := range steps {
		turf := sim.Meadow
		turf.Flowers = f
		if _, n := grow(turf); n <= last || f == 0 && n != 0 {
			t.Errorf("flowers %.1f: %d of them after %d", f, n, last)
		} else {
			last = n
		}
	}
	for _, h := range []float64{0, 1} {
		turf := sim.Meadow
		turf.Height = h
		grow(turf)
		t.Logf("height %.0f: tallest %d", h, r.tallest)
		if h == 1 && r.tallest < 18 || h == 0 && r.tallest > 7 {
			t.Errorf("height %.0f: tallest blade %d", h, r.tallest)
		}
	}
	if back, _ := grow(sim.Meadow); len(back) != len(usual) {
		t.Error("the usual meadow does not come back")
	}
}

// Dragging a slider grows new grass with every frame.
func BenchmarkNewGrass(b *testing.B) {
	w := sim.NewWorld(320, 200, sim.DefaultParams(), 1, time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC))
	r := NewRenderer(320, 200)
	for i := range b.N {
		w.P.Turf.Density = float64(i%100) / 100
		r.refresh(w)
	}
}
