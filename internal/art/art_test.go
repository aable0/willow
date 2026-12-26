package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

func TestDrawsAnySizeSeasonAndHour(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, size := range [][2]int{{320, 200}, {366, 206}, {576, 180}, {120, 213}, {40, 30}} {
		for s := 0.0; s <= 4; s += 0.37 {
			for h := 0.0; h < 24; h += 5 {
				p := sim.DefaultParams()
				p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Weather = false, false, s, h, sim.WeatherWet
				w := sim.NewWorld(size[0], size[1], p, 1, now)
				w.Tree.SetMature(1, 1, w.Foliage())
				w.Step(0.1, now, sim.Music{})
				c := NewRenderer(size[0], size[1]).Draw(w)
				for i, v := range c.Pix {
					if v>>24 != 255 {
						t.Fatalf("size %v season %.1f hour %.0f: pixel %d not painted", size, s, h, i)
					}
				}
			}
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	now := time.Now()
	w := sim.NewWorld(320, 200, sim.DefaultParams(), 1, now)
	w.Tree.SetMature(1, 0.75, 1)
	w.Step(0.1, now, sim.Music{})
	r := NewRenderer(320, 200)
	for i := 0; i < b.N; i++ {
		r.Draw(w)
	}
}
