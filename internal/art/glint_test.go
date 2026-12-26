package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

// Hi-hats make leaves glint. That must be visible, but never a strobe: a leaf
// that lights up stays lit for a while.
func TestGlintsAreSeenAndDoNotFlash(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	scene := func(rustle float64) (bright, back float64) {
		p := sim.DefaultParams()
		p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Weather, p.Leaves = false, false, 1.5, 12, sim.WeatherClear, 0
		p.Music, p.Wind, p.Dance, p.Birds, p.Extras = true, 0.2, 0, 0, sim.Extras{}
		w := sim.NewWorld(320, 200, p, 1, now)
		w.Tree.SetMature(1, 0.75, 1)
		m := sim.Music{Active: true, Intensity: 0.3, Parts: sim.Parts{Hats: rustle}}
		r := NewRenderer(320, 200)
		prev, older := make([]Color, 320*200), make([]Color, 320*200)
		n := 0
		for i := 0; i < 420; i++ {
			w.Step(1.0/60, now, m)
			if i < 180 {
				continue
			}
			c := r.Draw(w)
			for k := 0; k < 150*320; k++ {
				if c.Pix[k] == r.pal.Leaf[0][4] || c.Pix[k] == r.pal.Leaf[1][4] {
					bright++
				}
				if i > 182 && c.Pix[k] != prev[k] && c.Pix[k] == older[k] {
					back++
				}
			}
			n++
			copy(older, prev)
			copy(prev, c.Pix)
		}
		return bright / float64(n), back / float64(n)
	}
	b0, f0 := scene(0)
	b1, f1 := scene(1)
	t.Logf("brightest leaf pixels %.0f -> %.0f, pixels that blink for one frame %.0f -> %.0f of 48000", b0, b1, f0, f1)
	if b1 < b0*1.15 {
		t.Error("glints cannot be seen")
	}
	if f1 > 480 {
		t.Error("leaves flash")
	}
}
