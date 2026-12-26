package sim

import (
	"math"
	"testing"
	"time"
)

var noon = time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC)

func world(p Params) *World {
	p.SeasonAuto, p.TimeAuto, p.Weather, p.Shift = false, false, WeatherClear, 0
	w := NewWorld(320, 200, p, 1, noon)
	w.Tree.SetMature(1, p.Height, w.Foliage())
	return w
}

func run(w *World, sec float64) {
	for t := 0.0; t < sec; t += 1.0 / 60 {
		w.Step(1.0/60, noon, Music{})
	}
}

func leafShare(w *World) float64 {
	n, all := 0.0, 0.0
	for _, l := range w.Tree.Leaves {
		if !l.young {
			all++
			n += l.Grow
		}
	}
	return n / all
}

func crownX(w *World) float64 {
	s := 0.0
	for _, n := range w.Tree.Nodes {
		s += n.X
	}
	return s/float64(len(w.Tree.Nodes)) - w.RootX()
}

func TestSameSeedSameTree(t *testing.T) {
	t.Parallel()
	a, b := NewTree(42), NewTree(42)
	if len(a.Nodes) != len(b.Nodes) || len(a.Leaves) != len(b.Leaves) {
		t.Fatal("sizes differ")
	}
	for i := range a.Nodes {
		if a.Nodes[i] != b.Nodes[i] {
			t.Fatalf("node %d differs", i)
		}
	}
}

func TestEverySeedMakesAReasonableTree(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 60; seed++ {
		w := world(DefaultParams())
		w.UseTree(seed)
		top, left, right := 1e9, 1e9, -1e9
		for _, n := range w.Tree.Nodes {
			top, left, right = math.Min(top, n.Y), math.Min(left, n.X), math.Max(right, n.X)
		}
		if h := w.RootY() - top; h < 85 || h > 150 || left < 5 || right > 250 {
			t.Errorf("seed %d: height %.0f, from x %.0f to %.0f", seed, h, left, right)
		}
		if n := len(w.Tree.Leaves); n < 2500 || n > 14000 {
			t.Errorf("seed %d: %d leaves", seed, n)
		}
	}
}

func TestExtremesStayFinite(t *testing.T) {
	t.Parallel()
	for _, wind := range []float64{-1, 1} {
		for _, g := range []float64{-1, 2} {
			for _, height := range []float64{0, 1} {
				p := DefaultParams()
				p.Wind, p.Gravity, p.Height, p.Leaves = wind, g, height, 1
				w := world(p)
				for i := 0; i < 1200; i++ {
					w.Wind.Gust(wind * 1.4)
					if i%100 == 0 {
						w.Shake(w.Crown())
					}
					w.Step(1.0/30, noon, Music{})
				}
				for _, n := range w.Tree.Nodes {
					if math.IsNaN(n.X) || math.Abs(n.X-w.RootX()) > 250 || math.Abs(n.Bend) > 2.6 {
						t.Fatalf("wind %v gravity %v: node at %.0f,%.0f bend %.2f", wind, g, n.X, n.Y, n.Bend)
					}
				}
				if len(w.Falling) > maxFalling {
					t.Fatalf("%d falling leaves", len(w.Falling))
				}
			}
		}
	}
}

func TestWindBendsBothWays(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Wind = 0
	still := world(p)
	run(still, 6)
	p.Wind = 1
	right := world(p)
	run(right, 6)
	p.Wind = -1
	left := world(p)
	run(left, 6)
	if crownX(right) < crownX(still)+8 || crownX(left) > crownX(still)-8 {
		t.Errorf("crown at %.1f left, %.1f still, %.1f right", crownX(left), crownX(still), crownX(right))
	}
}

func TestGaleStripsThenLeavesRegrow(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Wind = 1
	w := world(p)
	run(w, 60)
	bare := leafShare(w)
	w.P.Wind = 0.1
	run(w, 60)
	back := leafShare(w)
	t.Logf("after gale %.2f, after calm %.2f", bare, back)
	if bare > 0.15 || back < 0.85 {
		t.Errorf("after gale %.2f of leaves, after calm %.2f", bare, back)
	}
}

func TestZeroLeafRateKeepsLeaves(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Leaves, p.Wind = 0, 1
	w := world(p)
	run(w, 20)
	if len(w.Falling) != 0 {
		t.Errorf("%d leaves fell with the rate at zero", len(w.Falling))
	}
}

func TestNegativeGravityLiftsLeaves(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Gravity, p.Leaves, p.Wind = -1, 1, 0
	w := world(p)
	run(w, 8)
	up := 0
	for _, f := range w.Falling {
		if f.vy < 0 {
			up++
		}
	}
	if len(w.Falling) == 0 || up < len(w.Falling)*9/10 {
		t.Errorf("%d of %d leaves rising", up, len(w.Falling))
	}
}

func TestSaplingGrowsUp(t *testing.T) {
	t.Parallel()
	w := world(DefaultParams())
	w.Replant(3)
	small := w.Tree.Scale
	run(w, 200)
	if w.Tree.Age < 1 || w.Tree.Scale < small*2.5 {
		t.Errorf("age %.2f, scale %.2f from %.2f", w.Tree.Age, w.Tree.Scale, small)
	}
}

func TestSeasonOf(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		m    time.Month
		d    int
		want float64
	}{{3, 1, 0}, {6, 1, 1}, {9, 1, 2}, {12, 1, 3}, {12, 23, 3.244}, {2, 28, 3.98}} {
		got := SeasonOf(time.Date(2026, c.m, c.d, 0, 0, 0, 0, time.UTC))
		if math.Abs(got-c.want) > 0.02 {
			t.Errorf("%v %d: %.3f, want %.3f", c.m, c.d, got, c.want)
		}
	}
}

func TestMusicDrivesWindAndLetsGo(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Music, p.Wind = true, 0.5
	w := world(p)
	for i := 0; i < 300; i++ {
		w.Step(1.0/60, noon, Music{Active: true, Intensity: 1})
	}
	loud := w.Wind.x
	for i := 0; i < 300; i++ {
		w.Step(1.0/60, noon, Music{Active: true, Intensity: 0.2, Pull: 1})
	}
	held := w.Wind.x
	run(w, 6) // nothing playing: back to the slider
	if loud < 0.7 || held > 0.1 || math.Abs(w.Wind.x-0.5) > 0.03 {
		t.Errorf("full %.2f, build-up %.2f, silence %.2f", loud, held, w.Wind.x)
	}
}

func TestClampRepairsBadValues(t *testing.T) {
	t.Parallel()
	p := Params{Wind: 9, Gravity: math.NaN(), Season: -3, Weather: 12}
	p.Clamp()
	if p.Wind != 1 || p.Gravity != 1 || p.Season != 0 || p.Weather != WeatherAuto {
		t.Errorf("%+v", p)
	}
}

func BenchmarkStep(b *testing.B) {
	p := DefaultParams()
	p.Wind = 0.6
	w := world(p)
	for i := 0; i < b.N; i++ {
		w.Step(1.0/60, noon, Music{})
	}
}

func TestShiftBlowsEveryWay(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Wind = 1
	w := world(p)
	w.P.Shift = 1
	var l, r, u, d float64
	for i := 0; i < 60*60; i++ {
		w.Step(1.0/60, noon, Music{})
		l, r = math.Min(l, w.Wind.x), math.Max(r, w.Wind.x)
		d, u = math.Min(d, w.Wind.y), math.Max(u, w.Wind.y)
	}
	if l > -0.6 || r < 0.6 || u < 0.4 || d > -0.4 {
		t.Errorf("in a minute: left %.2f right %.2f up %.2f down %.2f", l, r, u, d)
	}
}

func TestUpwindLiftsBranchesAndLeaves(t *testing.T) {
	t.Parallel()
	mid := func(lift float64) (float64, *World) {
		p := DefaultParams()
		p.Wind, p.Lift, p.Leaves = 0, lift, 0.6
		w := world(p)
		run(w, 6)
		_, y := w.Crown()
		return y, w
	}
	up, w := mid(1)
	down, _ := mid(-1)
	if up > down-3 {
		t.Errorf("crown at %.1f with updraft, %.1f with downdraft", up, down)
	}
	rising := 0
	for _, f := range w.Falling {
		if f.vy < 0 {
			rising++
		}
	}
	if len(w.Falling) == 0 || rising < len(w.Falling)/2 {
		t.Errorf("%d of %d leaves rise in an updraft", rising, len(w.Falling))
	}
}

func TestClickIsGentle(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Wind, p.Leaves, p.Dance = 0, 0, 0
	a, b := world(p), world(p)
	run(a, 1)
	run(b, 1)
	b.Shake(b.Crown())
	fell, worst := len(b.Falling), 0.0
	for i := 0; i < 90; i++ {
		run(a, 1.0/61)
		run(b, 1.0/61)
		for k := range a.Tree.Nodes {
			worst = math.Max(worst, math.Hypot(a.Tree.Nodes[k].X-b.Tree.Nodes[k].X, a.Tree.Nodes[k].Y-b.Tree.Nodes[k].Y))
		}
	}
	t.Logf("%d leaves fell, largest movement %.1f px", fell, worst)
	if fell < 2 || fell > 5 || worst < 0.4 || worst > 2.5 {
		t.Errorf("%d leaves fell, largest movement %.1f px", fell, worst)
	}
}

func TestBirdsComeSitAndGo(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Birds, p.Perch, p.Wind = 0.8, 0.8, 0.1
	w := world(p)
	sat, most := 0, 0
	for i := 0; i < 60*90; i++ {
		w.Step(1.0/60, noon, Music{})
		n := 0
		for k := range w.Birds {
			b := &w.Birds[k]
			if b.Sitting() {
				n++
				if b.node >= 0 && math.Hypot(b.X-w.Tree.Nodes[b.node].X, b.Y-w.Tree.Nodes[b.node].Y) > 9 {
					t.Fatalf("bird floats beside its branch")
				}
			}
			if math.IsNaN(b.X) || b.state == flying && i > 600 && (b.Y < -30 || b.Y > 200) {
				t.Fatalf("bird at %.0f,%.0f", b.X, b.Y)
			}
		}
		sat += n
		most = max(most, n)
	}
	if most < 4 {
		t.Errorf("at most %d birds sat down", most)
	}
	w.Scare(w.RootX(), 0, 1e9)
	for k := range w.Birds {
		if w.Birds[k].Sitting() {
			t.Error("a scared bird stayed")
		}
	}
	w.Replant(9) // must not leave birds on branches that are gone
	run(w, 1)
	w.P.Birds = 0
	run(w, 90)
	if len(w.Birds) != 0 {
		t.Errorf("%d birds left with the slider at zero", len(w.Birds))
	}
}

func TestCrownLeansOnTheBeat(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Music, p.Leaves, p.Dance, p.Gusts = true, 0, 1, 0
	a, b := world(p), world(p)
	b.P.Dance = 0
	const period = 0.5
	var bestT, best float64
	for i := 0; i < 60*8; i++ {
		now := float64(i) / 60
		m := Music{Active: true, Intensity: 0.6, Beat: now / period, Period: period, Steady: 1}
		a.Step(1.0/60, noon, m)
		b.Step(1.0/60, noon, m)
		if now > 6 && now < 7 {
			if d := crownX(a) - crownX(b); d > best {
				best, bestT = d, now+1.0/60
			}
		}
	}
	off := bestT/period - math.Round(bestT/period)
	t.Logf("crown sways %.1f px, furthest %.0f ms from the beat", best, off*period*1000)
	if best < 1.5 || math.Abs(off*period) > 0.05 {
		t.Errorf("crown sways %.1f px, furthest %.0f ms from the beat", best, off*period*1000)
	}
}

func TestBadMusicCannotBreakTheTree(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Music = true
	w := world(p)
	for _, bad := range []float64{math.NaN(), math.Inf(1), -5, 1e300} {
		w.Step(1.0/60, noon, Music{Active: true, Intensity: bad, Pull: bad, Parts: Parts{Hats: bad, Bass: bad, SnareHit: bad, NoteHit: bad, Kick: bad}, Drop: bad, Beat: bad, Period: bad, Steady: bad})
	}
	run(w, 2)
	if x := crownX(w); math.IsNaN(x) || math.Abs(x) > 100 {
		t.Errorf("crown at %v", x)
	}
}

func TestBirdsStayInThePicture(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			p := DefaultParams()
			p.Birds, p.Perch, p.Flock, p.Wind = 1, float64(seed%3)/2, float64(seed%4)/3, float64(seed%5)/2-1
			w := NewWorld(320, 200, p, seed, noon.Add(time.Duration(seed)))
			for i := 0; i < 60*60; i++ {
				w.Step(1.0/60, noon, Music{})
				for k := range w.Birds {
					if b := &w.Birds[k]; b.state == flying && i > 600 && !(b.Y > -30 && b.Y < 200) {
						t.Fatalf("seed %d, second %d: bird at %.0f,%.0f", seed, i/60, b.X, b.Y)
					}
				}
			}
		})
	}
}

// The sampled wind and ridge must be as good as the exact ones.
func TestLookupsMatchExact(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Wind, p.Lift, p.Gusts = 1, 0.6, 1
	w := world(p)
	worst, ground := 0.0, 0.0
	for i := 0; i < 600; i++ {
		run(w, 1.0/61)
		if i%100 == 0 {
			w.Wind.Gust(0.8)
		}
		w.Wind.sample(w.W)
		for x := -60.0; x < 440; x += 1.7 {
			side, up := w.Wind.Flow(x)
			worst = math.Max(worst, math.Abs(side-clamp(w.Wind.air(x), -1.7, 1.7)))
			worst = math.Max(worst, math.Abs(up-w.Wind.lift(x)))
			ground = math.Max(ground, math.Abs(w.ridgeAt(x)-w.Ground(x)))
		}
	}
	t.Logf("largest error: wind %.4f, ridge %.4f px", worst, ground)
	if worst > 0.03 || ground > 0.01 {
		t.Errorf("largest error: wind %.4f, ridge %.4f px", worst, ground)
	}
}

// The mouse stirs a small circle, not the whole scene, and hardly moves the tree.
func TestMouseStirsLittle(t *testing.T) {
	t.Parallel()
	p := DefaultParams()
	p.Wind, p.Gusts, p.Shift, p.Leaves, p.Dance = 0, 0, 0, 0, 0
	for _, c := range []struct {
		name string
		at   func(w *World) (x, y float64)
	}{{"crown", (*World).Crown}, {"grass", func(w *World) (float64, float64) { return 250, 185 }}, {"sky", func(w *World) (float64, float64) { return 250, 60 }}} {
		a, b := world(p), world(p)
		run(a, 1)
		run(b, 1)
		x0, y := c.at(b)
		tree, grass, wide := 0.0, 0.0, map[int]bool{}
		for i := range 120 {
			if i < 40 { // to and fro at 900 pixels a second
				v := 900.0
				if i/4%2 == 1 {
					v = -v
				}
				b.Wind.Sweep(x0, y, v)
			}
			run(a, 1.0/61)
			run(b, 1.0/61)
			for k := range a.Tree.Nodes {
				tree = math.Max(tree, math.Hypot(a.Tree.Nodes[k].X-b.Tree.Nodes[k].X, a.Tree.Nodes[k].Y-b.Tree.Nodes[k].Y))
			}
			for k := range a.Grass {
				d := math.Abs(a.Grass[k].Lean - b.Grass[k].Lean)
				if grass = math.Max(grass, d); d > 0.1 {
					wide[k] = true
				}
			}
		}
		t.Logf("%s: tree moves %.2f px, grass leans %.2f over %d px", c.name, tree, grass, len(wide)*GrassCell)
		if tree > 2.6 || len(wide)*GrassCell > 70 {
			t.Errorf("%s: too much", c.name)
		}
		if c.name == "grass" && grass < 0.15 || c.name == "sky" && (grass > 0.05 || tree > 0.05) {
			t.Errorf("%s: grass leans %.2f, tree moves %.2f", c.name, grass, tree)
		}
	}
}
