package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

// Prepare keeps the sky while its fingerprint is unchanged. Redraw it every
// frame anyway and check that keeping it was right.
func TestPrepareReuse(t *testing.T) {
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	for _, hour := range []float64{5.5, 12, 19.5, 23} {
		p := sim.DefaultParams()
		p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Wind = false, false, 1.4, hour, 0.8
		w := sim.NewWorld(320, 200, p, 3, now)
		r := NewRenderer(320, 200)
		redrawn, frames := 0, 1200
		for i := 0; i < frames; i++ {
			now = now.Add(time.Second / 60)
			w.Step(1.0/60, now, sim.Music{})
			w.P.Time += 0.0002
			before := 0
			if r.frame != nil {
				before = r.frame.Sky
			}
			f := r.Prepare(w)
			redrawn += f.Sky - before
			kept := append([]Color(nil), f.Base...)
			r.behind(w)
			for k := range kept {
				if r.depthMap[k] < 0 && kept[k] != r.C.Pix[k] {
					t.Fatalf("hour %v frame %d: stale sky at %d,%d", hour, i, k%320, k/320)
				}
			}
			copy(f.Base, kept)
		}
		t.Logf("hour %v: sky redrawn in %d of %d frames", hour, redrawn, frames)
		if redrawn > frames*9/10 {
			t.Errorf("hour %v: the sky is hardly ever reused", hour)
		}
	}
}
