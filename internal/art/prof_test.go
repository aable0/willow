package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

func BenchmarkLively(b *testing.B)  { lively(b, func(r *Renderer, w *sim.World) { r.Draw(w) }) }
func BenchmarkPrepare(b *testing.B) { lively(b, func(r *Renderer, w *sim.World) { r.Prepare(w) }) }

func lively(b *testing.B, paint func(*Renderer, *sim.World)) {
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	p := sim.DefaultParams()
	p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Music, p.Wind, p.Birds, p.Height, p.Weather = false, false, 1.5, 15, true, 0.5, 0.8, 1, sim.WeatherClear
	w := sim.NewWorld(320, 200, p, 1, now)
	w.Tree.SetMature(1, 1, 1)
	r := NewRenderer(320, 200)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Step(1.0/60, now, sim.Music{Active: true, Intensity: 0.6, Parts: sim.Parts{Hats: 0.5, Kick: 1, Bass: 0.7, NoteHit: 0.5 * float64(i/12%2)}, Beat: float64(i) / 30, Period: 0.5, Steady: 1})
		paint(r, w)
	}
}
