package art

import (
	"testing"

	"github.com/aable0/willow/internal/sim"
)

// A bolt may be seen, but the picture as a whole must not get brighter.
func TestLightningDoesNotFlash(t *testing.T) {
	t.Parallel()
	for _, hour := range []float64{15, 23.5} {
		w := festive(1.4)
		w.P.Time, w.P.Storm, w.P.Extras = hour, true, sim.Extras{}
		for range 12 * 60 {
			w.Step(1.0/60, w.Now, sim.Music{})
		}
		r := NewRenderer(320, 200)
		seen, worst := 0, 0.0
		for range 40 * 60 {
			w.Step(1.0/60, w.Now, sim.Music{})
			if len(w.Storm.Bolts) == 0 {
				continue
			}
			light := func() (sum int) {
				for _, c := range r.Draw(w).Pix {
					sum += brightness(c)
				}
				return sum
			}
			with := light()
			bolts := w.Storm.Bolts
			w.Storm.Bolts = nil
			without := light()
			w.Storm.Bolts = bolts
			seen++
			worst = max(worst, float64(with-without)/float64(without))
		}
		t.Logf("at %v: %d frames with a bolt, the picture gets %.2f%% lighter at most", hour, seen, 100*worst)
		if seen < 60 || worst <= 0 || worst > 0.03 {
			t.Error("lightning flashes, or is not there")
		}
	}
}
