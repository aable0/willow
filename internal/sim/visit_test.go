package sim

import (
	"math"
	"testing"
	"time"
)

func visitWorld(width int, seed string, season, hour, wind float64) *World {
	p := DefaultParams()
	p.SeasonAuto, p.TimeAuto, p.Season, p.Time, p.Wind, p.Birds, p.Weather = false, false, season, hour, wind, 0, WeatherClear
	n, _, _ := SeedOf(seed)
	w := NewWorld(width, 200, p, n, time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC))
	w.Tree.SetMature(1, p.Height, w.Foliage())
	w.Step(0, w.Now, Music{})
	return w
}

// Everybody comes, keeps their feet on the ground, does what they came for and
// leaves; and the tree does not notice.
func TestEveryVisit(t *testing.T) {
	did := map[string]func(v *Visits) bool{
		"guitarist":    func(v *Visits) bool { return len(v.People) == 1 && v.People[0].Pose == Play },
		"photographer": func(v *Visits) bool { return len(v.People) == 1 && v.People[0].Pose == Aim },
		"picnic": func(v *Visits) bool {
			return len(v.People) == 2 && v.People[0].Pose == Sit && v.People[1].Pose == Sit && v.Blanket.Open == 1 && v.Blanket.Basket
		},
		"kite":    func(v *Visits) bool { return v.Kite != nil && v.Kite.Up && v.Kite.Y < 110 },
		"aviator": func(v *Visits) bool { return v.Plane.On && v.Plane.X > 100 && v.Plane.X < 110 },
		"snowman": func(v *Visits) bool { return v.Snowman != nil && v.Snowman.Stage == 3 && len(v.Balls) == 0 },
		"wish":    func(v *Visits) bool { return len(v.Wishes) == 1 },
		"otgw": func(v *Visits) bool {
			return len(v.People) == 2 && v.People[0].Pose == Play && v.Beatrice != nil && v.Beatrice.Perched
		},
		"swing": func(v *Visits) bool {
			return len(v.People) == 1 && v.People[0].Pose == SwingOn && v.People[0].Frame == 0
		},
		"newyear": func(v *Visits) bool {
			return len(v.People) == 2 && v.People[1].Pose == Cheer
		},
		"aliens": func(v *Visits) bool { return v.Saucer.Taking && v.Saucer.Beam == 1 },
	}
	for name, done := range did {
		for i, c := range []struct {
			width  int
			seed   string
			season float64
			wind   float64
		}{{320, "295160835", 1.5, 0.3}, {320, "KILOSU", 3.4, -0.4}, {356, "REPAGEN", 2.4, 0.7}, {200, "YIKUVIL", 1, 0}, {512, "GOYOPIS", 0.6, -0.8}} {
			t.Run(name+string(rune('0'+i)), func(t *testing.T) {
				t.Parallel()
				hour := 14.0
				if name == "aliens" {
					hour = 23.5
				}
				season := c.season
				if name == "snowman" {
					season = 3.4
				}
				w, plain := visitWorld(c.width, c.seed, season, hour, c.wind), visitWorld(c.width, c.seed, season, hour, c.wind)
				if name == "swing" && w.swingBranch() < 0 {
					t.Skip("no branch for a swing on this tree")
				}
				if _, err := w.Visit(name); err != nil {
					t.Fatal(err)
				}
				came, secs := false, 0.0
				was := map[Who]Figure{}
				for ; secs < 460 && (secs < 1 || w.Visits.Who != ""); secs += 1.0 / 30 {
					w.Step(1.0/30, w.Now, Music{})
					if secs < 60 {
						plain.Step(1.0/30, plain.Now, Music{})
					}
					came = came || done(&w.Visits)
					for _, f := range w.Visits.People {
						d := f.Y - w.ridgeAt(f.X)
						if f.X < -40 || f.X > float64(c.width)+40 || d > 9 || d < 2 && f.Pose != Climb && f.Pose != Tie && f.Pose != Cheer && f.Pose != SwingOn {
							t.Fatalf("%.1f s: %+v is %.1f below the ridge", secs, f, d)
						}
						if o, ok := was[f.Who]; ok && math.Hypot(f.X-o.X, f.Y-o.Y) > 2.5 && (f.Pose != SwingOn || math.Hypot(f.X-o.X, f.Y-o.Y) > 4) {
							t.Fatalf("%.1f s: jumps from %+v to %+v", secs, o, f)
						}
						was[f.Who] = f
					}
					if k := w.Visits.Kite; k != nil && !(k.X > -40 && k.X < float64(c.width)+40 && k.Y > 0) {
						t.Fatalf("%.1f s: lost the kite: %+v", secs, k)
					}
					if name != "aliens" && math.Abs(secs-59) < 0.01 {
						for j := range w.Tree.Nodes {
							if w.Tree.Nodes[j].X != plain.Tree.Nodes[j].X {
								t.Fatal("the tree moves differently")
							}
						}
					}
				}
				if !came {
					t.Error("did not do what they came for")
				}
				if w.Visits.Who != "" {
					t.Error("still here after", secs)
				}
			})
		}
	}
}

func TestRainSendsThemHome(t *testing.T) {
	for _, name := range []string{"guitarist", "photographer", "picnic", "kite"} {
		for _, after := range []int{4, 11, 60} { // on the way, just arriving, settled
			w := visitWorld(320, "1", 1.5, 14, 0.3)
			w.Visit(name)
			for range after * 30 {
				w.Step(1.0/30, w.Now, Music{})
			}
			w.P.Weather = WeatherWet
			secs := 0
			for ; secs < 60 && w.Visits.Who != ""; secs++ {
				for range 30 {
					w.Step(1.0/30, w.Now, Music{})
				}
			}
			if w.Visits.Who != "" {
				t.Errorf("%s after %d s: still sitting in the rain", name, after)
			}
			if _, err := w.Visit(name); err == nil {
				t.Errorf("%s comes in the rain", name)
			}
		}
	}
}

// Who comes without being called, looking once a minute for many days.
func TestWhoComesByThemselves(t *testing.T) {
	count := func(season, hour, wind float64, change func(w *World)) map[string]int {
		w := visitWorld(320, "1", season, hour, wind)
		w.seedVisits()
		w.Visits.Due = w.Now.Add(1000 * time.Hour)
		if change != nil {
			change(w)
		}
		got := map[string]int{}
		for range 60 * 300 { // hours of looking at the tree
			if w.invite(60); w.Visits.Who != "" {
				got[w.Visits.Who]++
				w.Visits.t = 0
				w.endVisit()
			}
		}
		return got
	}
	day := count(1.5, 15, 0.3, nil)
	n := 0
	for _, name := range []string{"guitarist", "photographer", "picnic", "kite", "aviator", "swing"} {
		if day[name] < 30 {
			t.Errorf("by day %s came only %d times", name, day[name])
		}
		n += day[name]
	}
	if len(day) != 6 || n < 250 || n > 330 {
		t.Errorf("%d visits in 300 hours: %v", n, day)
	}
	if got := count(1.5, 3, 0.3, nil); len(got) != 0 {
		t.Errorf("at night: %v", got)
	}
	if got := count(1.5, 15, 1, nil); len(got) != 0 {
		t.Errorf("in a storm: %v", got)
	}
	if got := count(1.5, 15, 0.3, func(w *World) { w.Wet = 0.6 }); len(got) != 0 {
		t.Errorf("in the rain: %v", got)
	}
	if got := count(3.3, 13, 0.3, nil); got["picnic"]+got["kite"] != 0 || got["photographer"] == 0 || got["snowman"] == 0 {
		t.Errorf("in winter: %v", got)
	}
	if got := count(3.3, 13, 0.3, func(w *World) { w.SetSnowman(&Snowman{At: 0.7, Whole: 1}) }); got["snowman"] != 0 || got["kite"] == 0 {
		t.Errorf("in winter with a snowman: %v", got)
	}
	if got := count(1.5, 15, 0.3, func(w *World) { w.P.Extras = Extras{} }); len(got) != 0 {
		t.Errorf("switched off: %v", got)
	}
	// A rare event takes the next turn once it is due, and only then.
	due := func(w *World) { w.Visits.Due = w.Now }
	if got := count(1.5, 15, 0.3, due); got["wish"] != 1 {
		t.Errorf("wishes when one is due: %v", got)
	}
	if got := count(1.5, 1, 0.3, due); got["aliens"] != 1 || len(got) != 1 {
		t.Errorf("aliens when they are due: %v", got)
	}
	if got := count(1.5, 15, 0.3, func(w *World) { due(w); w.Tree.Age = 0.3 }); got["wish"] != 0 || len(got) != 5 {
		t.Errorf("at a sapling: %v", got)
	}
}

func TestCalling(t *testing.T) {
	w := visitWorld(320, "1", 1.5, 3, 0.3) // in the middle of the night
	if _, err := w.Visit("nobody"); err == nil {
		t.Error("nobody came")
	}
	run := func(secs int) {
		for range secs * 30 {
			w.Step(1.0/30, w.Now, Music{})
		}
	}
	if _, err := w.Visit("Picnic"); err != nil {
		t.Fatal(err)
	}
	run(30)
	if w.Visits.Who != "picnic" || w.Visits.going {
		t.Fatalf("called for a picnic: %q", w.Visits.Who)
	}
	w.Visit("guitarist") // waits until the others have packed up
	run(1)
	if w.Visits.Who != "picnic" {
		t.Error("the picnic vanished")
	}
	run(40)
	if w.Visits.Who != "guitarist" {
		t.Errorf("called for the guitarist: %q", w.Visits.Who)
	}
	w.Visit("none")
	run(30)
	if w.Visits.Who != "" {
		t.Errorf("sent away: %q", w.Visits.Who)
	}
	if _, err := w.Visit(""); err != nil {
		t.Error(err)
	}
	run(2)
	if w.Visits.Who == "" {
		t.Error("nobody at all came")
	}
}

func TestGuitaristKeepsTheBeat(t *testing.T) {
	w := visitWorld(320, "1", 1.5, 15, 0.2)
	w.P.Music = true
	w.Visit("guitarist")
	const period = 0.5
	strums, last := 0, 0
	for i := range 40 * 60 {
		now := float64(i) / 60
		w.Step(1.0/60, w.Now, Music{Active: true, Intensity: 0.6, Period: period, Beat: now / period, Steady: 1, Parts: Parts{Kick: 1}})
		if now < 30 {
			continue
		}
		f := w.Visits.People[0]
		if f.Pose != Play {
			t.Fatalf("%.1f s: %+v", now, f)
		}
		if hand := f.Frame & 1; hand != last {
			last = hand
			strums += hand
			if off := math.Abs(math.Mod(now/period+0.5, 1) - 0.5); hand == 1 && off > 0.15 {
				t.Errorf("strums %.2f beats beside the beat", off)
			}
		}
	}
	if strums < 19 || strums > 21 {
		t.Errorf("%d strums in 20 beats", strums)
	}
}

func TestWishesCollect(t *testing.T) {
	w := visitWorld(320, "REPAGEN", 1.5, 15, 0.2)
	w.seedVisits()
	for i := range maxWishes + 1 {
		n := w.branch()
		if n < 0 {
			t.Fatalf("no room for cloth %d", i+1)
		}
		w.tie(Wish{Node: n, Dye: i % Dyes, Day: w.Now})
	}
	if len(w.Visits.Wishes) != maxWishes || !w.Visits.Fallen.On {
		t.Errorf("%d cloths, falling %t", len(w.Visits.Wishes), w.Visits.Fallen.On)
	}
	for range 30 * 30 {
		w.Step(1.0/30, w.Now, Music{})
	}
	if w.Visits.Fallen.On {
		t.Error("the old cloth never lands")
	}
	had := w.Visits.Wishes
	w.UseTree(7)
	if len(w.Visits.Wishes) != 0 {
		t.Error("cloths moved to another tree")
	}
	w.SetWishes(append([]Wish{{Node: 1 << 20}, {Node: 3, Dye: -1}, {Node: -4}}, had...))
	if len(w.Visits.Wishes) != maxWishes {
		t.Errorf("%d cloths taken from a damaged list", len(w.Visits.Wishes))
	}
}

// The real nights with many meteors have many meteors.
func TestShowers(t *testing.T) {
	seen := func(day time.Time) int {
		w := visitWorld(320, "1", 1.5, 23, 0.1)
		w.Now = day
		n, had := 0, 0
		for range 60 * 60 * 4 {
			w.Step(1.0/60, w.Now, Music{})
			if k := len(w.Wild.Meteors); k != had {
				n += max(0, k-had)
				had = k
			}
		}
		return n
	}
	plain := seen(time.Date(2027, 7, 20, 23, 0, 0, 0, time.UTC))
	perseids := seen(time.Date(2027, 8, 12, 23, 0, 0, 0, time.UTC))
	geminids := seen(time.Date(2027, 12, 15, 1, 0, 0, 0, time.UTC))
	if plain > 9 || perseids < 40 || geminids < 40 {
		t.Errorf("in four minutes: %d on a plain night, %d Perseids, %d Geminids", plain, perseids, geminids)
	}
}

// In a fast year visits are short, come often and fit into the day.
func TestFastYearVisits(t *testing.T) {
	for _, gentle := range []bool{false, true} {
		t.Run(map[bool]string{false: "plain", true: "gentle"}[gentle], func(t *testing.T) {
			t.Parallel()
			w := visitWorld(320, "REPAGEN", 0.5, 9, 0.3)
			w.P.Cycle, w.P.Gentle = true, gentle
			w.seedVisits()
			w.Visits.Due = w.Now.Add(1000 * time.Hour)
			visits, longest, long, dark, who := 0, 0.0, 0.0, 0.0, map[string]int{}
			const secs = 30 * 60
			for i := 0; i < secs*30; i++ {
				had := w.Visits.Who
				w.Step(1.0/30, w.Now, Music{})
				if now := w.Visits.Who; now != "" {
					if had == "" {
						visits++
						who[now]++
						long = 0
					}
					long += 1.0 / 30
					longest = math.Max(longest, long)
					// A winter day is shorter than it takes to build a snowman, and
					// nobody leaves half of one behind.
					if w.Daylight() < 0.05 && now != "guitarist" && now != "snowman" {
						dark += 1.0 / 30
					}
				}
			}
			t.Logf("gentle %t: %d visits, longest %.0f s, %.0f s in the dark, %v", gentle, visits, longest, dark, who)
			if visits < 6 || visits > 30 || len(who) < 4 {
				t.Errorf("gentle %t: %d visits in half an hour: %v", gentle, visits, who)
			}
			if longest > 50 || dark > 10 {
				t.Errorf("gentle %t: up to %.0f s long, %.0f s in the dark", gentle, longest, dark)
			}
		})
	}
}

// Gentle mode fades in, touches no setting and slows the days of a fast year.
func TestGentle(t *testing.T) {
	w := visitWorld(320, "1", 1.5, 6, 1)
	w.P.Cycle, w.P.Gentle = true, true
	want := w.P
	last := w.Hour
	for i := range 60 * 60 {
		w.Step(1.0/60, w.Now, Music{})
		if d := math.Mod(w.Hour-last+24, 24); d > 0.31/60*1.01 {
			t.Fatalf("the hour jumps by %.3f", d)
		}
		last = w.Hour
		if i == 30*60 && math.Abs(w.Wind.x) > 0.3 {
			t.Errorf("still blows with %.2f", w.Wind.x)
		}
	}
	if w.P != want {
		t.Errorf("settings changed: %+v", w.P)
	}
	if w.Hour > 12 || w.Hour < 10 {
		t.Errorf("after a minute it is %.1f o'clock", w.Hour)
	}
}

// The snowman stands all winter, melts in spring, sooner or later depending on
// how fast time passes, and keeps its place through a restart.
func TestSnowmanMelts(t *testing.T) {
	w := visitWorld(320, "1", 3.4, 13, 0.3)
	w.Visit("snowman")
	run := func(secs int) {
		for range secs * 30 {
			w.Step(1.0/30, w.Now, Music{})
		}
	}
	run(75)
	m := w.Visits.Snowman
	if w.Visits.Who != "" || m == nil || m.Whole != 1 {
		t.Fatalf("after building: %q %+v", w.Visits.Who, m)
	}
	if _, err := w.Visit("snowman"); err == nil {
		t.Error("they build a second one")
	}
	w.Replant(5)
	run(5)
	if w.Visits.Snowman == nil {
		t.Error("gone with the old tree")
	}
	w.P.Season = 0.26 // the end of March
	run(40)
	if m := w.Visits.Snowman; m == nil || m.Whole < 0.45 || m.Whole > 0.55 {
		t.Errorf("in the middle of the thaw: %+v", m)
	}
	kept := *w.Visits.Snowman
	w.P.Season = 1.5
	run(40)
	if w.Visits.Snowman != nil {
		t.Errorf("in summer: %+v", w.Visits.Snowman)
	}
	if _, err := w.Visit("snowman"); err == nil {
		t.Error("they build one without snow")
	}

	for _, c := range []struct {
		season, whole, want float64
	}{{3.5, 1, 1}, {3.5, 0.5, 0.5}, {0.26, 1, 0.5}, {1.5, 1, 0}, {3.5, math.NaN(), 0}, {3.5, 7, 1}} {
		w := visitWorld(320, "1", c.season, 13, 0.3)
		w.SetSnowman(&Snowman{At: kept.At, Whole: c.whole})
		got := 0.0
		if m := w.Visits.Snowman; m != nil {
			got = m.Whole
		}
		if math.Abs(got-c.want) > 0.01 {
			t.Errorf("%.2f of it stored, opened in season %.2f: %.2f left, want %.2f", c.whole, c.season, got, c.want)
		}
	}
	w = visitWorld(320, "1", 3.5, 13, 0.3)
	for _, at := range []float64{-1, 0, 1, math.NaN(), math.Inf(1)} {
		if w.SetSnowman(&Snowman{At: at, Whole: 1}); w.Visits.Snowman != nil {
			t.Errorf("stands at %v", at)
		}
	}
	if w.SetSnowman(nil); w.Visits.Snowman != nil {
		t.Error("made from nothing")
	}
}

// The advice in a refusal works at once, not only when the sky has changed.
func TestAdviceWorks(t *testing.T) {
	for name, change := range map[string]func(p *Params){
		"snowman": func(p *Params) { p.Season = 3.3 },
		"aliens":  func(p *Params) { p.Time = 23 },
		"meteors": func(p *Params) { p.Time = 23 },
	} {
		w := visitWorld(320, "1", 1.5, 13, 0.3)
		if _, err := w.Visit(name); err == nil {
			t.Errorf("%s on a summer day", name)
		}
		change(&w.P)
		if _, err := w.Visit(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		seen := false
		for range 60 * 30 {
			w.Step(1.0/30, w.Now, Music{})
			seen = seen || w.Visits.Saucer.Taking || w.Visits.Snowman != nil || len(w.Wild.Meteors) > 1
		}
		if !seen {
			t.Errorf("%s never came", name)
		}
	}
}

// Sent away halfway, they leave no half snowman behind; once it stands they
// finish it quickly.
func TestSnowmanInterrupted(t *testing.T) {
	for name, stop := range map[string]func(w *World){
		"sent away": func(w *World) { w.Visit("none") },
		"summer":    func(w *World) { w.P.Season = 1.5 },
		"storm":     func(w *World) { w.P.Weather, w.P.Wind = WeatherWet, 1 },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			stood, not := 0, 0
			for after := 3; after < 46; after += 3 {
				w := visitWorld(320, "1", 3.4, 13, 0.3)
				w.Visit("snowman")
				for range after * 30 {
					w.Step(1.0/30, w.Now, Music{})
				}
				if w.Visits.Who == "" {
					t.Fatalf("done after %d s", after)
				}
				had := w.Visits.Snowman != nil
				if had {
					stood++
				} else {
					not++
				}
				stop(w)
				var was []Ball
				secs := 0
				for ; secs < 50 && w.Visits.Who != ""; secs++ {
					for range 30 {
						w.Step(1.0/30, w.Now, Music{})
						if len(was) == len(w.Visits.Balls) {
							for i, b := range w.Visits.Balls {
								if math.Hypot(b.X-was[i].X, b.Y-was[i].Y) > 2 {
									t.Fatalf("after %d s: ball jumps from %v to %v", after, was[i], *b)
								}
							}
						}
						was = was[:0]
						for _, b := range w.Visits.Balls {
							was = append(was, *b)
						}
					}
				}
				m := w.Visits.Snowman
				if w.Visits.Who != "" || len(w.Visits.Balls) > 0 {
					t.Errorf("after %d s: %q still here, %d balls", after, w.Visits.Who, len(w.Visits.Balls))
				}
				if !had && (m != nil && name != "summer" || secs > 25) || m != nil && m.Stage != finished || had && m == nil && name != "summer" {
					t.Errorf("after %d s: left after %d s, snowman before %v, now %+v", after, secs, had, m)
				}
			}
			if stood < 2 || not < 8 {
				t.Errorf("stood %d times, not %d times", stood, not)
			}
		})
	}
}

// However early they are sent home, the bird goes with them and nobody is
// left behind.
func TestTravellersLeaveTogether(t *testing.T) {
	for _, after := range []int{1, 4, 8, 14, 30} {
		w := visitWorld(320, "295160835", 2.5, 17, 0.4)
		if _, err := w.Visit("otgw"); err != nil {
			t.Fatal(err)
		}
		for range after * 30 {
			w.Step(1.0/30, w.Now, Music{})
		}
		if w.Visits.Beatrice == nil {
			t.Fatalf("after %d s: no bird", after)
		}
		w.Visit("none")
		var x, y float64
		for range 60 * 30 {
			w.Step(1.0/30, w.Now, Music{})
			if b := w.Visits.Beatrice; b != nil {
				x, y = b.X, b.Y
			}
		}
		if w.Visits.Who != "" || w.Visits.Beatrice != nil {
			t.Errorf("sent away after %d s: %q is still here", after, w.Visits.Who)
		}
		if x > 4 && x < 316 {
			t.Errorf("sent away after %d s: the bird vanished at %.0f, %.0f", after, x, y)
		}
	}
}

// What the panel lists agrees with what calling does.
func TestGuests(t *testing.T) {
	find := func(w *World, name string) Guest {
		for _, g := range w.Guests() {
			if g.Name == name {
				return g
			}
		}
		t.Fatalf("%s is not listed", name)
		return Guest{}
	}
	for _, c := range []struct {
		season, hour, wind float64
	}{{1.5, 12, 0.3}, {1.5, 23, 0.3}, {3.4, 12, 0}, {3.4, 2, 0}, {2.4, 17, 1}} {
		for _, name := range VisitNames() {
			w := visitWorld(320, "1", c.season, c.hour, c.wind)
			g := find(w, name)
			if _, err := w.Visit(name); (err == nil) != (g.Why == "") {
				t.Errorf("%s at %+v: listed as %q, but calling says %v", name, c, g.Why, err)
			}
			if len(g.Why) > 30 || len(g.Title) > 30 {
				t.Errorf("%s: %q or %q is too long for the panel", name, g.Title, g.Why)
			}
		}
	}
	w := visitWorld(320, "1", 1.5, 23, 0.3)
	run := func(secs int) {
		for range secs * 30 {
			w.Step(1.0/30, w.Now, Music{})
		}
	}
	w.Visit("picnic")
	if g := find(w, "picnic"); !g.Coming || g.Here {
		t.Errorf("called: %+v", g)
	}
	run(30)
	w.Visit("meteors")
	w.Visit("kite")
	if p, k, m := find(w, "picnic"), find(w, "kite"), find(w, "meteors"); p.Here || !k.Coming || !m.Here {
		t.Errorf("picnic %+v, kite %+v, meteors %+v", p, k, m)
	}
	w.Dismiss("kite")
	w.Dismiss("meteors")
	if k, m := find(w, "kite"), find(w, "meteors"); k.Coming || m.Here {
		t.Errorf("dismissed: kite %+v, meteors %+v", k, m)
	}
	run(40)
	if w.Visits.Who != "" {
		t.Errorf("%s came anyway", w.Visits.Who)
	}
	w.Visit("guitarist")
	run(10)
	w.Dismiss("picnic") // not here: nothing happens
	if !find(w, "guitarist").Here {
		t.Error("the guitarist left for somebody else")
	}
	w.Dismiss("guitarist")
	run(30)
	if w.Visits.Who != "" {
		t.Errorf("%s stays", w.Visits.Who)
	}
}

func TestAnswersReadWell(t *testing.T) {
	w := visitWorld(320, "1", 2.4, 14, 0.3)
	for name, want := range map[string]string{"otgw": "Wirt, Greg and Beatrice are coming", "kite": "the child with the kite is coming"} {
		if got, err := w.Visit(name); err != nil || got != want {
			t.Errorf("%q %v, want %q", got, err, want)
		}
	}
}
