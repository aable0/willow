package sim

import (
	"math"
	"testing"
)

// A year in ten seconds still has a full crown in summer, and a bare tree in
// the snow in winter.
func TestHurriedYear(t *testing.T) {
	w := visitWorld(320, "1", 1.5, 14, 0.1)
	w.P.Growth, w.Hurry = 1, 24
	crown := func() float64 {
		n := 0
		for i := range w.Tree.Leaves {
			if w.Tree.Leaves[i].Grow > 0.5 {
				n++
			}
		}
		return float64(n) / float64(len(w.Tree.Leaves))
	}
	const steps = 1200 // of a year in twenty seconds
	at := map[int]float64{}
	for i := range 2 * steps {
		w.P.Season = math.Mod(1.5+4*float64(i)/steps, 4)
		w.Step(1.0/60, w.Now, Music{})
		if i == steps*5/10 {
			at[0] = crown()
			if at[0] > 0.1 || w.Snow < 0.6 {
				t.Errorf("in winter %.0f%% of the leaves, snow %.2f", 100*at[0], w.Snow)
			}
		}
	}
	if c := crown(); c < 0.8 || w.Snow > 0.05 {
		t.Errorf("in summer %.0f%% of the leaves, snow %.2f", 100*c, w.Snow)
	}
}
