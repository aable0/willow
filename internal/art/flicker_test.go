package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

// grassFlicker is the share of hill pixels that change and change straight back.
// Real motion moves on; flicker returns.
func grassFlicker(turf sim.Turf, warm, wind, dance float64, music func(i int) sim.Music) float64 {
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	p := sim.DefaultParams()
	p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Weather, p.Leaves = false, false, 1.5, 12, sim.WeatherClear, 0
	p.Music, p.Wind, p.Dance, p.Turf = true, wind, dance, turf
	w := sim.NewWorld(320, 200, p, 1, now)
	w.Tree.SetMature(1, 0.75, 1)
	for i := 0; i < 120; i++ {
		w.Step(1.0/60, now, music(i))
	}
	w.T += warm // as if it had been running for a while
	r := NewRenderer(320, 200)
	prev, older := make([]Color, 320*200), make([]Color, 320*200)
	changed, total := 0, 0
	for i := 120; i < 360; i++ {
		w.Step(1.0/60, now, music(i))
		c := r.Draw(w)
		if i > 122 {
			for k := 178 * 320; k < len(prev); k++ {
				total++
				if c.Pix[k] != prev[k] && c.Pix[k] == older[k] {
					changed++
				}
			}
		}
		copy(older, prev)
		copy(prev, c.Pix)
	}
	return float64(changed) / float64(total)
}

func beat(i int) sim.Music {
	m := sim.Music{Active: true, Intensity: 0.7, Parts: sim.Parts{Hats: 0.6, Kick: 1, Bass: 0.7}, Beat: float64(i) / 30, Period: 0.5, Steady: 1}
	if i%30 == 0 {
		m.SnareHit = 0.9
	}
	return m
}

func tune(i int) sim.Music { // eight notes a second and no kick
	m := sim.Music{Active: true, Intensity: 0.23, Parts: sim.Parts{Melody: 1, Pads: 1}, Beat: float64(i) / 30, Period: 0.5, Steady: 1, NoDrums: true}
	if i%8 == 0 {
		m.NoteHit = 0.7
	}
	return m
}

func quiet(int) sim.Music { return sim.Music{} }

func TestGrassDoesNotFlicker(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name              string
		warm, wind, dance float64
		m                 func(int) sim.Music
	}{
		{"light wind", 0, 0.3, 0, quiet}, {"light wind, after an hour", 3600, 0.3, 0, quiet},
		{"strong wind", 0, 0.6, 0, quiet}, {"music, no dance", 3600, 0.3, 0, beat}, {"music, full dance", 3600, 0.3, 1, beat},
		{"a fast melody", 3600, 0.2, 0.5, tune},
	} {
		got := grassFlicker(sim.Meadow, c.warm, c.wind, c.dance, c.m)
		wild := grassFlicker(sim.Turf{Density: 1, Height: 1, Flowers: 1, Motion: 1, Patches: 1}, c.warm, c.wind, c.dance, c.m)
		t.Logf("%-26s %.2f%% of grass pixels flash per frame, %.2f%% with all settings at the top", c.name, got*100, wild*100)
		if got > 0.005 {
			t.Errorf("%s: grass flickers", c.name)
		}
	}
}
