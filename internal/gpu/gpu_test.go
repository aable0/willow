package gpu

import (
	"math"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/sim"
)

func offscreen(t testing.TB) {
	runtime.LockOSThread()
	if err := OpenOffscreen(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { CloseOffscreen(); runtime.UnlockOSThread() })
}

type scene struct {
	name               string
	w, h               int
	season, hour, wind float64
	lift, height, age  float64
	wet                bool
	seed               int64
	run                int
}

var scenes = []scene{
	{"summer", 320, 200, 1.5, 11, 0.3, 0, 0.75, 1, false, 1, 200},
	{"gale", 320, 200, 1.5, 15, 1, 0.3, 1, 1, false, 3, 120},
	{"blossom dawn", 320, 200, 0.62, 6.5, -0.4, 0, 0.6, 1, true, 5, 200},
	{"autumn dusk", 320, 200, 2.3, 18, 0.5, -0.6, 1, 1, false, 7, 400},
	{"late autumn", 320, 200, 2.8, 13, 0.5, 0, 0.9, 1, false, 8, 500},
	{"snowy night", 320, 200, 3.3, 23, 0.2, 0, 0.8, 1, true, 4, 300},
	{"thaw", 320, 200, 0.05, 12, 0.3, 0, 0.8, 1, false, 2, 60},
	{"sapling", 320, 200, 1.2, 9, 0.3, 0, 0.75, 0.1, false, 9, 300},
	{"other screen", 384, 216, 1.7, 14, -0.8, 0.5, 0.5, 1, false, 11, 200},
}

func (s scene) world() *sim.World {
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	p := sim.DefaultParams()
	p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Wind, p.Lift, p.Height, p.Birds = false, false, s.season, s.hour, s.wind, s.lift, s.height, 0.8
	p.Weather = sim.WeatherClear
	if s.wet {
		p.Weather = sim.WeatherWet
	}
	p.Music = true
	p.Effects = sim.Effects{} // the CPU painter has none
	w := sim.NewWorld(s.w, s.h, p, s.seed, now)
	w.Tree.SetMature(s.age, s.height, w.Foliage())
	w.SettleSnow()
	for i := 0; i < s.run; i++ {
		w.Step(1.0/60, now, sim.Music{Active: i%3 > 0, Intensity: math.Abs(s.wind), Parts: sim.Parts{Hats: 0.3, Bass: 0.5, SnareHit: float64(i % 40 / 39), NoteHit: float64(i % 15 / 14)}, Beat: float64(i) / 30, Period: 0.5, Steady: 1})
	}
	return w
}

// The shaders must show what the CPU painter shows. Rounding may place a leaf
// or a blade tip one pixel over, so a few pixels may differ.
func TestShadersMatchTheReference(t *testing.T) {
	offscreen(t)
	for _, s := range scenes {
		w := s.world()
		want := art.NewRenderer(s.w, s.h).Draw(w)
		p, err := New(s.w, s.h)
		if err != nil {
			t.Fatal(err)
		}
		p.Paint(art.NewRenderer(s.w, s.h).Prepare(w))
		got := make([]art.Color, s.w*s.h)
		p.Read(got)
		p.Free()
		diff, hill, x0, y0 := 0, 0, -1, -1
		for i := range got {
			if got[i] != want.Pix[i] {
				diff++
				if i/s.w > s.h*85/100 {
					hill++
				}
				if x0 < 0 {
					x0, y0 = i%s.w, i/s.w
				}
			}
		}
		share := float64(diff) / float64(len(got)) * 100
		t.Logf("%-13s %.3f%% of pixels differ (%d, %d on the hill), first at %d,%d", s.name, share, diff, hill, x0, y0)
		if share > 0.3 {
			t.Errorf("%s: pictures differ", s.name)
		}
	}
}

func BenchmarkPaint(b *testing.B)        { benchPaint(b, sim.Effects{}) }
func BenchmarkPaintEffects(b *testing.B) { benchPaint(b, allEffects()) }

func benchPaint(b *testing.B, e sim.Effects) {
	offscreen(b)
	w := scenes[1].world()
	w.P.Effects = e
	p, err := New(320, 200)
	if err != nil {
		b.Fatal(err)
	}
	defer p.Free()
	r := art.NewRenderer(320, 200)
	px := make([]art.Color, 320*200)
	for i := 0; i < b.N; i++ {
		p.Paint(r.Prepare(w))
		if i%60 == 59 { // wait for the GPU now and then
			p.Read(px)
		}
	}
}

// One painter kept running must show the same as a fresh one: nothing that is
// only uploaded on change may go stale. The scene jumps through hours, seasons,
// replanting, other grass and an opened panel.
func TestKeptPainterDoesNotGoStale(t *testing.T) {
	offscreen(t)
	w := scenes[3].world()
	p, err := New(320, 200)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Free()
	r := art.NewRenderer(320, 200)
	cpu := art.NewRenderer(320, 200)
	now := w.Now
	got := make([]art.Color, 320*200)
	for i := 0; i < 900; i++ {
		switch i {
		case 200:
			w.P.Time = 23
		case 300:
			w.P.Turf = sim.Turf{Density: 1, Height: 1, Flowers: 1, Motion: 1, Patches: 1}
		case 350:
			w.P.Turf.Motion = 0.2
		case 400:
			w.P.Season = 3.4
		case 500:
			w.P.Season, w.P.Time = 0.9, 9
		case 560:
			w.P.Turf = sim.Turf{Density: 0.2, Height: 0, Flowers: 0.9, Motion: 0.8, Patches: 0}
		case 600:
			w.Replant(42)
		case 800:
			w.Shake(160, 60)
		}
		now = now.Add(time.Second / 60)
		w.Step(1.0/60, now, sim.Music{})
		f := r.Prepare(w)
		want := cpu.Draw(w)
		if i%50 > 40 {
			f.Overlay().Rect(10, 10, 30, 20, art.Hex(0xff00ff))
			want.Rect(10, 10, 30, 20, art.Hex(0xff00ff))
		}
		p.Paint(f)
		if i%7 != 0 && i%50 != 41 {
			continue
		}
		p.Read(got)
		diff := 0
		for k := range got {
			if got[k] != want.Pix[k] {
				diff++
			}
		}
		if diff > 190 {
			t.Fatalf("frame %d: %d pixels differ", i, diff)
		}
	}
}

// Random screens, trees, settings and uptimes: the shaders must still agree
// with the CPU painter. Set WILLOW_FUZZ to try more than a few.
func TestShadersMatchAnywhere(t *testing.T) {
	offscreen(t)
	n := 12
	if v, err := strconv.Atoi(os.Getenv("WILLOW_FUZZ")); err == nil {
		n = v
	}
	worst := 0.0
	for seed := int64(1); seed <= int64(n); seed++ {
		rng := rand.New(rand.NewSource(seed))
		f := func(lo, hi float64) float64 { return lo + (hi-lo)*rng.Float64() }
		s := scene{w: 160 + rng.Intn(480), h: 100 + rng.Intn(300), season: f(0, 4), hour: f(0, 24), wind: f(-1, 1), lift: f(-1, 1),
			height: f(0, 1), age: f(0.02, 1), wet: rng.Intn(3) == 0, seed: rng.Int63n(1 << 30), run: 20 + rng.Intn(200)}
		w := s.world()
		w.P.Gravity, w.P.Leaves, w.P.Shift, w.P.Gusts = f(-0.5, 2), f(0, 1), f(0, 1), f(0, 1)
		for _, name := range sim.ExtraNames {
			*w.P.Extras.Get(name) = rng.Intn(2) == 0
		}
		w.P.Mood = sim.Mood([5]string{"", "cozy", "melancholic", "epic", "dreamy"}[rng.Intn(5)])
		w.P.Clamp()
		w.T += f(0, 30*24*3600)
		w.P.Turf = sim.Turf{Density: f(0, 1), Height: f(0, 1), Flowers: f(0, 1), Motion: f(0, 1), Patches: f(0, 1)}
		for i := 0; i < 300; i++ {
			w.Step(1.0/60, w.Now, sim.Music{})
		}
		want := art.NewRenderer(s.w, s.h).Draw(w)
		p, err := New(s.w, s.h)
		if err != nil {
			t.Fatal(err)
		}
		fr := art.NewRenderer(s.w, s.h).Prepare(w)
		p.Paint(fr)
		got := make([]art.Color, s.w*s.h)
		p.Read(got)
		p.Free()
		diff := 0
		for i := range got {
			if got[i] != want.Pix[i] {
				diff++
			}
		}
		share := float64(diff) / float64(len(got)) * 100
		worst = math.Max(worst, share)
		if share > 0.3 {
			t.Errorf("seed %d: %.2f%% of pixels differ: %+v", seed, share, s)
		}
		if k := len(fr.Limbs) + len(fr.Dots); k == 0 {
			t.Errorf("seed %d: no tree", seed)
		}
	}
	t.Logf("%d scenes, worst %.3f%%", n, worst)
}

// Whoever is in the picture must look the same from both painters. Neither may
// draw them twice or behind what they stand in front of.
func TestVisitorsMatchTheReference(t *testing.T) {
	offscreen(t)
	worst := 0
	for i, name := range sim.VisitNames() {
		s := scene{name, 320, 200, 1.6, 15, 0.3, 0, 0.75, 1, false, 295160835, 60}
		if name == "aliens" || name == "meteors" {
			s.hour = 23
		}
		if i%2 == 1 || name == "snowman" {
			s.season = 3.3
		}
		if at, ok := map[string][2]float64{"nest": {0.6, 10}, "squirrel": {2.4, 14}, "owl": {1.6, 23}, "fox": {3.4, 14}, "hedgehog": {1.6, 21.5}}[name]; ok {
			s.season, s.hour = at[0], at[1]
		}
		w := s.world()
		if _, err := w.Visit(name); err != nil {
			t.Fatal(err)
		}
		p, err := New(s.w, s.h)
		if err != nil {
			t.Fatal(err)
		}
		r, cpu := art.NewRenderer(s.w, s.h), art.NewRenderer(s.w, s.h)
		got := make([]art.Color, s.w*s.h)
		for at := 0; at < 40*60; at++ {
			w.Step(1.0/60, w.Now, sim.Music{})
			if at%191 != 190 {
				continue
			}
			want := cpu.Draw(w)
			p.Paint(r.Prepare(w))
			p.Read(got)
			diff := 0
			for k := range got {
				if got[k] != want.Pix[k] {
					diff++
				}
			}
			worst = max(worst, diff)
			if diff > 60 { // a figure is 150 or more
				t.Errorf("%s after %d s: %d pixels differ", name, at/60, diff)
			}
		}
		p.Free()
	}
	t.Logf("at worst %d pixels", worst)
}
