package gpu

import (
	"math"
	"math/rand"
	"testing"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/sim"
)

func allEffects() sim.Effects {
	return sim.Effects{Beams: true, Halo: true, Edge: true, Haze: true, Corners: true}
}

// flashes is the share of pixels that change and change straight back, for
// one second of a scene. Real motion moves on; flicker returns.
func flashes(t *testing.T, s scene, e sim.Effects) float64 {
	w := s.world()
	w.P.Effects = e
	for _, n := range sim.ExtraNames {
		*w.P.Extras.Get(n) = true
	}
	p, err := New(s.w, s.h)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Free()
	r := art.NewRenderer(s.w, s.h)
	n := s.w * s.h
	a, b, c := make([]art.Color, n), make([]art.Color, n), make([]art.Color, n)
	count, total := 0, 0
	for i := 0; i < 150; i++ {
		w.Step(1.0/60, w.Now, sim.Music{})
		p.Paint(r.Prepare(w))
		if i < 88 {
			continue
		}
		p.Read(c)
		if i > 90 {
			for k := range c {
				total++
				if c[k] != b[k] && c[k] == a[k] {
					count++
				}
			}
		}
		a, b, c = b, c, a
	}
	return float64(count) / float64(total)
}

func TestEffectsDoNotFlicker(t *testing.T) {
	offscreen(t)
	for _, s := range []scene{
		{"noon", 320, 200, 1.5, 13, 0.3, 0, 0.75, 1, false, 1, 100},
		{"sunset", 320, 200, 1.5, 19.4, 0.5, 0, 0.75, 1, false, 3, 100},
		{"winter moon", 320, 200, 3.3, 21, 0.4, 0, 0.8, 1, false, 4, 100},
		{"summer moon", 320, 200, 1.5, 23, 0.3, 0, 0.8, 1, false, 1, 100},
	} {
		plain := flashes(t, s, sim.Effects{})
		for _, c := range []struct {
			name string
			e    sim.Effects
		}{{"all", allEffects()}, {"beams", sim.Effects{Beams: true}}, {"edge", sim.Effects{Edge: true}}, {"haze", sim.Effects{Haze: true}},
			{"pocket", sim.Effects{Look: "pocket"}}, {"ink", sim.Effects{Look: "ink"}}} {
			got := flashes(t, s, c.e)
			t.Logf("%-12s %-7s %.3f%% of pixels flash per frame, %.3f%% without", s.name, c.name, got*100, plain*100)
			if got > plain+0.002 {
				t.Errorf("%s: %s flickers", s.name, c.name)
			}
		}
	}
}

func picture(t *testing.T, s scene, w *sim.World) []art.Color {
	p, err := New(s.w, s.h)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Free()
	f := art.NewRenderer(s.w, s.h).Prepare(w)
	f.Overlay().Rect(5, 5, 9, 9, art.Hex(0xff00ff)) // the panel lies on top
	p.Paint(f)
	got := make([]art.Color, s.w*s.h)
	p.Read(got)
	return got
}

// Effects may light the picture, not repaint it: no pixel moves far from its
// colour, the panel stays as it is, and switching all off gives the old picture.
func TestEffectsKeepThePicture(t *testing.T) {
	offscreen(t)
	for seed := int64(1); seed <= 16; seed++ {
		rng := rand.New(rand.NewSource(seed))
		s := scene{w: 160 + rng.Intn(400), h: 100 + rng.Intn(200), season: 4 * rng.Float64(), hour: 24 * rng.Float64(), wind: 0.4,
			height: 0.8, age: 1, wet: rng.Intn(4) == 0, seed: seed, run: 60}
		w := s.world()
		plain := picture(t, s, w)
		w.P.Effects = allEffects()
		w.P.Effects.Haze = false // it moves pixels
		lit := picture(t, s, w)
		worst, changed := 0.0, 0
		for i := range lit {
			d := 0.0
			for k := 0; k < 24; k += 8 {
				d = math.Max(d, math.Abs(float64(lit[i]>>k&255)-float64(plain[i]>>k&255)))
			}
			worst = math.Max(worst, d)
			if d > 0 {
				changed++
			}
		}
		if worst > 200 || changed == len(lit) {
			t.Errorf("seed %d: a pixel moved by %.0f, %d of %d changed: %+v", seed, worst, changed, len(lit), s)
		}
		if at := 7*s.w + 7; lit[at] != art.Hex(0xff00ff) {
			t.Errorf("seed %d: the panel was changed to %08x", seed, lit[at])
		}
	}
}

// A look has a handful of colours and nothing else, at any hour, and shows
// enough of them for the tree to be seen.
func TestLooksUseTheirColoursOnly(t *testing.T) {
	offscreen(t)
	for _, look := range sim.Looks[1:] {
		for _, hour := range []float64{0, 6, 12, 19, 22} {
			for _, season := range []float64{1.5, 3.4} {
				s := scene{w: 320, h: 200, season: season, hour: hour, wind: 0.3, height: 0.75, age: 1, seed: 2, run: 60}
				w := s.world()
				w.P.Effects = allEffects()
				w.P.Effects.Look = look
				got := map[art.Color]int{}
				for _, c := range picture(t, s, w) {
					got[c]++
				}
				delete(got, art.Hex(0xff00ff))
				most := 0
				for _, n := range got {
					most = max(most, n)
				}
				if len(got) < 2 || len(got) > 5 || most > 320*200*8/10 {
					t.Errorf("%s at %.0f h, season %.1f: %d colours, one covers %d%%", look, hour, season, len(got), most*100/(320*200))
				}
			}
		}
	}
}

// The panel is only uploaded when it was drawn anew, but shows until it is closed.
func TestPanelStaysUntilClosed(t *testing.T) {
	offscreen(t)
	pink := art.Hex(0xff00ff)
	for _, e := range []sim.Effects{{}, allEffects()} {
		s := scene{w: 320, h: 200, season: 1.5, hour: 12, wind: 0.3, height: 0.75, age: 1, seed: 2, run: 10}
		w := s.world()
		w.P.Effects = e
		p, err := New(s.w, s.h)
		if err != nil {
			t.Fatal(err)
		}
		r, px := art.NewRenderer(s.w, s.h), make([]art.Color, s.w*s.h)
		for i, want := range []bool{false, true, true, true, false, true} {
			w.Step(1.0/60, w.Now, sim.Music{})
			f := r.Prepare(w)
			switch i {
			case 1:
				f.Overlay().Rect(5, 5, 9, 9, pink)
			case 2, 3:
				f.KeepOverlay()
			case 5: // opened again, elsewhere
				f.Overlay().Rect(50, 50, 9, 9, pink)
			}
			p.Paint(f)
			p.Read(px)
			at, other := 7*s.w+7, 52*s.w+52
			if i == 5 {
				at, other = other, at
			}
			if (px[at] == pink) != want || px[other] == pink {
				t.Errorf("effects %v, frame %d: %08x and %08x, panel wanted: %t", e.Beams, i, px[at], px[other], want)
			}
		}
		p.Free()
	}
}
