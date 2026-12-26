package art

import (
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
)

func festive(season float64) *sim.World {
	p := sim.DefaultParams()
	p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Wind, p.Birds, p.Leaves, p.Weather = false, false, season, 23.5, 0, 0, 0, sim.WeatherClear
	p.Extras = sim.Extras{Village: true, Wonders: true, Visitors: true}
	w := sim.NewWorld(320, 200, p, 462740612, time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC))
	w.Tree.SetMature(1, p.Height, w.Foliage())
	w.SettleSnow()
	w.Step(0, w.Now, sim.Music{})
	return w
}

// Fireworks and lanterns must be easy on tired eyes: no pixel in the sky may
// change and change straight back, and the sky as a whole never lights up.
func TestFireworksDoNotFlash(t *testing.T) {
	t.Parallel()
	w := festive(3.33)
	if _, err := w.Visit("newyear"); err != nil {
		t.Fatal(err)
	}
	for range 40 * 60 {
		w.Step(1.0/60, w.Now, sim.Music{})
	}
	r := NewRenderer(320, 200)
	light := func(pix []Color) (sum int) {
		for y := 60; y < 145; y++ {
			for x := 215; x < 320; x++ {
				sum += brightness(pix[y*320+x])
			}
		}
		return sum
	}
	prev, older := make([]Color, 320*200), make([]Color, 320*200)
	back, moved, frames, least, most, jump, last := 0, 0, 0, 1<<40, 0, 0, 0
	for i := range 50 * 60 {
		w.Step(1.0/60, w.Now, sim.Music{})
		c := r.Draw(w)
		if i > 2 {
			frames++
			for y := 20; y < 145; y++ {
				for x := 215; x < 320; x++ {
					if k := y*320 + x; c.Pix[k] != prev[k] {
						moved++
						if c.Pix[k] == older[k] {
							back++
						}
					}
				}
			}
			l := light(c.Pix)
			least, most = min(least, l), max(most, l)
			if last > 0 {
				jump = max(jump, abs(l-last))
			}
			last = l
		}
		copy(older, prev)
		copy(prev, c.Pix)
	}
	t.Logf("per frame %.1f pixels change, %.2f and straight back; the sky gets %.1f%% lighter at most, %.2f%% from frame to frame", float64(moved)/float64(frames), float64(back)/float64(frames), 100*float64(most-least)/float64(least), 100*float64(jump)/float64(least))
	if moved == 0 || float64(back)/float64(frames) > 2 {
		t.Error("fireworks flash")
	}
	if float64(most-least) > 0.08*float64(least) || float64(jump) > 0.012*float64(least) {
		t.Error("the sky lights up")
	}
}

// Houses stand behind the hill, on any screen that has room for them.
func TestVillageStaysInItsValley(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{320, 200}, {384, 216}, {640, 360}, {480, 150}, {200, 320}, {160, 100}, {860, 360}} {
		p := sim.DefaultParams()
		p.SeasonAuto, p.TimeAuto, p.Season, p.Time = false, false, 1.5, 12
		w := sim.NewWorld(size[0], size[1], p, 1, time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC))
		w.Visit("train")
		with, without := NewRenderer(size[0], size[1]), NewRenderer(size[0], size[1])
		for range 200 {
			w.Step(0.1, w.Now, sim.Music{})
			with.refresh(w)
			with.villageLife(w)
		}
		w.P.Extras.Village = false
		without.refresh(w)
		houses, high := 0, size[1]
		for i := range with.hillPix {
			if with.hillPix[i] != without.hillPix[i] {
				if x, y := i%size[0], i/size[0]; y >= with.ridge[x] {
					t.Fatalf("%v: a house on the hill at %d,%d", size, x, y)
				} else {
					houses++
					high = min(high, y)
				}
			}
		}
		t.Logf("%v: room %v, %d pixels, highest row %d", size, with.room, houses, high)
		if with.room != (houses > 200) {
			t.Errorf("%v: room %v but %d pixels", size, with.room, houses)
		}
	}
}
