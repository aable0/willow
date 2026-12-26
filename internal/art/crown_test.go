package art

import (
	"math"
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

// Holes of a pixel or two in the crown blink whenever it moves, and tire the
// eyes. The edge is another matter: there single leaves should stick out, or
// the crown looks like a lump of clay.
func TestCrownIsClosedAndLeafy(t *testing.T) {
	for _, seed := range []int64{1, 42, 295160835, 462740612} {
		p := sim.DefaultParams()
		p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Weather, p.Birds = false, false, 1.5, 13, sim.WeatherClear, 0
		w := sim.NewWorld(320, 200, p, seed, time.Unix(1e9, 0))
		w.Tree.SetMature(1, p.Height, 1)
		w.Step(1.0/60, w.Now, sim.Music{})
		r := NewRenderer(320, 200)
		r.refresh(w)
		const none = Color(0xffff00ff)
		for i := range r.C.Pix {
			r.C.Pix[i] = none
		}
		r.leaves(w)
		r.closeCrown()
		full, edge := 0, 0
		for i := 320; i < len(r.C.Pix)-320; i++ {
			if r.C.Pix[i] == none {
				continue
			}
			full++
			for _, k := range [4]int{i - 1, i + 1, i - 320, i + 320} {
				if r.C.Pix[k] == none {
					edge++
				}
			}
		}
		// Flood every patch of sky and count the tiny ones.
		seen := make([]bool, len(r.C.Pix))
		holes := 0
		for i := range r.C.Pix {
			if seen[i] || r.C.Pix[i] != none {
				continue
			}
			size, todo := 0, []int{i}
			for seen[i] = true; len(todo) > 0; {
				k := todo[len(todo)-1]
				todo = todo[:len(todo)-1]
				size++
				for _, o := range [4]int{k - 1, k + 1, k - 320, k + 320} {
					if o >= 0 && o < len(seen) && !seen[o] && r.C.Pix[o] == none {
						seen[o] = true
						todo = append(todo, o)
					}
				}
			}
			if size <= 3 {
				holes++
			}
		}
		// A disc of the same size has an edge of about 4.5 roots of its area.
		ragged := float64(edge) / math.Sqrt(float64(full)) / 4.5
		t.Logf("seed %d: %d leaf pixels, %d tiny holes, edge %.1f times that of a disc", seed, full, holes, ragged)
		if full < 3000 || holes > 12 {
			t.Errorf("seed %d: the crown has %d tiny holes", seed, holes)
		}
		if ragged < 3 {
			t.Errorf("seed %d: the edge is too smooth", seed)
		}
	}
}
