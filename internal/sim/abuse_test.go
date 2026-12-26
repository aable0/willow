package sim

import (
	"math"
	"math/rand"
	"testing"
	"time"
)

// Random settings, actions, clock jumps and screen sizes in random order must
// never leave a broken number or an endless pile of anything behind.
func TestAbuse(t *testing.T) {
	for seed := int64(1); seed <= 16; seed++ {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewSource(seed))
			now := noon
			w := NewWorld(320, 200, DefaultParams(), seed, now)
			for i := 0; i < 6000; i++ {
				act := -1
				if r.Intn(20) == 0 {
					act = r.Intn(14)
				}
				p := &w.P
				switch act {
				case 0:
					p.Wind, p.Lift, p.Shift, p.Gusts = 2*r.Float64()-1, 2*r.Float64()-1, r.Float64(), r.Float64()
				case 1:
					p.Leaves, p.Height, p.Gravity, p.Growth = r.Float64(), r.Float64(), 4*r.Float64()-1, 10*r.Float64()
				case 2:
					p.SeasonAuto, p.TimeAuto, p.Cycle = r.Intn(2) == 0, r.Intn(2) == 0, r.Intn(4) == 0
					p.Season, p.Time = 4*r.Float64(), 24*r.Float64()
				case 3:
					p.Birds, p.Flock, p.Perch = r.Float64(), r.Float64(), r.Float64()
				case 4:
					w.Shake(400*r.Float64()-40, 260*r.Float64()-30)
				case 5:
					w.Scare(320*r.Float64(), 200*r.Float64(), 100)
				case 6:
					if r.Intn(5) == 0 {
						w.Replant(r.Int63())
					}
				case 7:
					w.Skip(math.Pow(10, 6*r.Float64()), now)
				case 8:
					w.Resize(80+r.Intn(700), 60+r.Intn(400))
				case 9:
					w.Wind.Gust(2*r.Float64() - 1)
				case 10:
					now = now.Add(time.Duration(r.Int63n(int64(400 * 24 * time.Hour))))
				case 13:
					p.Mood = Moods[r.Intn(4)]
					if r.Intn(4) == 0 {
						p.Mood = ""
					}
				case 12:
					*p.Extras.Get(ExtraNames[r.Intn(len(ExtraNames))]) = r.Intn(4) > 0
					names := append(VisitNames(), "", "none")
					w.Visit(names[r.Intn(len(names))])
				case 11:
					p.Weather = Weather(r.Intn(3))
				}
				p.Clamp()
				now = now.Add(time.Second / 60)
				w.Step(r.Float64()*0.05, now, Music{Active: r.Intn(2) == 0, Intensity: r.Float64(), Beat: float64(i) / 30, Period: 0.5, Steady: r.Float64(), Drop: r.Float64(),
					Parts: Parts{Kick: r.Float64(), Bass: r.Float64(), Hats: r.Float64(), SnareHit: r.Float64(), NoteHit: r.Float64()}})
				check := func(what string, vs ...float64) {
					for _, v := range vs {
						if math.IsNaN(v) || math.Abs(v) > 5000 {
							t.Fatalf("seed %d step %d, last action %d: %s is %v", seed, i, act, what, vs)
						}
					}
				}
				if i%10 == 0 || act >= 0 {
					for k := range w.Tree.Nodes {
						n := &w.Tree.Nodes[k]
						check("branch", n.X, n.Y, n.Bend, n.Snow, n.Air.Wind, n.Air.Up)
					}
					for k := range w.Grass {
						g := &w.Grass[k]
						check("grass", g.Lean, g.Stand, g.Sheen, g.Phase, g.Beat)
					}
					for k := range w.Birds {
						check("bird", w.Birds[k].X, w.Birds[k].Y)
					}
					for k := range w.Falling {
						check("falling leaf", w.Falling[k].X, w.Falling[k].Y)
					}
					v := &w.Wild
					for k := range v.Fireflies {
						check("firefly", v.Fireflies[k].X, v.Fireflies[k].Y)
					}
					for k := range v.Seeds {
						check("seed", v.Seeds[k].X, v.Seeds[k].Y)
					}
					for k := range v.Geese {
						check("goose", v.Geese[k].X, v.Geese[k].Y)
					}
					check("mist", v.Mist)
					for _, f := range w.Visits.People {
						check("visitor", f.X, f.Y)
					}
					if k := w.Visits.Kite; k != nil {
						check("kite", k.X, k.Y, k.HandX, k.HandY)
					}
					if l := w.Visits.Ladder; l != nil {
						check("ladder", l.X, l.Y, l.TX, l.TY)
					}
					for _, b := range w.Visits.Balls {
						check("snowball", b.X, b.Y, b.R)
					}
					if b := w.Visits.Beatrice; b != nil {
						check("bird", b.X, b.Y)
					}
					if s := w.Visits.Snowman; s != nil {
						check("snowman", s.At, s.Whole)
					}
					check("saucer and plane", w.Visits.Saucer.X, w.Visits.Saucer.Y, w.Visits.Saucer.TY, w.Visits.Plane.X, w.Visits.Plane.Y)
					for _, m := range v.Meteors {
						check("meteor", m.X, m.Y)
					}
					if len(v.Fireflies) > 100 || len(v.Seeds) > 100 || len(v.Geese) > 20 || len(v.Splashes) > 200 {
						t.Fatalf("extras pile up: %d %d %d %d", len(v.Fireflies), len(v.Seeds), len(v.Geese), len(v.Splashes))
					}
					check("sky", w.Season, w.Hour, w.Wet, w.Snow)
					if w.Season < 0 || w.Season >= 4.0001 || w.Hour < 0 || w.Hour > 24 {
						t.Fatalf("season %v hour %v", w.Season, w.Hour)
					}
					if len(w.Falling) > maxFalling+50 || len(w.Birds) > 60 || len(w.Drops) > 4000 {
						t.Fatalf("too many: %d leaves, %d birds, %d drops", len(w.Falling), len(w.Birds), len(w.Drops))
					}
				}
			}
		})
	}
}
