package sim

import (
	"math"
	"math/rand"
	"time"
)

// NewYear is the last evening of the year. Lanterns hang in the tree from noon
// and are lit at dusk; at midnight the village sets off fireworks, and dad and
// child come to watch. Called on another day, it all happens in two minutes.
type NewYear struct {
	Lanterns []Lantern
	Rockets  []Rocket

	evening bool // lanterns are up
	night   bool // it is dark now, whatever the clock in the settings says
	show    bool // fireworks
	eased   float64
	came    bool // dad and child, this year
	called  bool
	t       float64 // since it was called
	wait    float64 // until the next lantern
	next    float64 // until the next rocket
	tree    *Tree
	rng     *rand.Rand
}

type Lantern struct {
	Node  int
	Dye   int     // 0 to 2
	Light float64 // 0 off .. 1
	Phase float64
	lit   bool
}

// Rocket climbs for RocketRise seconds, then opens and falls for RocketFall.
type Rocket struct {
	X, Y float64 // where it opens
	From float64 // where it starts, below that
	Size float64 // radius
	Kind int
	Seed int
	T    float64
}

const (
	RocketRise = 1.4
	RocketFall = 3.2

	calledDark  = 118.0 // seconds of a called New Year
	calledFirst = 24.0
	calledLast  = 102.0
)

// newYear works out what is due at a time of the real clock.
func newYear(now time.Time) (lanterns, lights, night, show bool) {
	last, first := now.Month() == time.December && now.Day() == 31, now.YearDay() == 1
	h := HourOf(now)
	lanterns = last && h >= 12 || first && h < 8
	lights = last && h >= 17 || first && h < 8
	night = last && h >= 23.85 || first && h < 0.15
	show = first && h < 0.1
	return
}

// midnight is how many seconds dad and child stay when they come now, or 0
// when it is not the time.
func (w *World) midnight() float64 {
	if _, _, night, _ := newYear(w.Now); !night {
		return 0
	}
	h := HourOf(w.Now)
	if h > 12 {
		h -= 24
	}
	return (0.12 - h) * 3600
}

func (w *World) stepNewYear(dt float64) {
	n, v := &w.NewYear, &w.Visits
	if n.rng == nil {
		n.rng = rand.New(rand.NewSource(w.Now.UnixNano() ^ 0x2027))
	}
	var lights bool
	n.evening, lights, n.night, n.show = newYear(w.Now)
	if !w.P.Extras.Wonders || w.P.Cycle {
		n.evening, lights, n.night, n.show = false, false, false, false
	}
	lights = lights || n.evening && w.Daylight() < 0.4
	if n.called {
		n.t += dt
		if v.Who != "newyear" && v.waits != "newyear" { // they went home, or were sent
			n.t = math.Max(n.t, calledDark)
		}
		n.evening, lights = true, n.t > 5 && n.t < calledDark || lights
		n.night = n.night || n.t < calledDark
		n.show = n.show || n.t > calledFirst && n.t < calledLast
		if n.t > calledDark+20 {
			n.called = false
		}
	}
	if n.eased -= dt; n.night {
		n.eased = 20
	} else {
		n.came = false
	}
	// Whoever is there makes room for dad and child.
	if stay := w.midnight(); stay > 60 && v.Who != "" && v.Who != "newyear" && !n.came && w.comes("newyear") {
		v.going = true
	}
	w.stepLanterns(dt, lights)
	w.stepRockets(dt)
}

func (w *World) stepLanterns(dt float64, lights bool) {
	n := &w.NewYear
	if n.tree != w.Tree {
		n.Lanterns, n.tree = nil, w.Tree
	}
	if n.evening && len(n.Lanterns) == 0 && w.Tree.Scale > 0.45 {
		w.hangLanterns()
	}
	// One after the other, in no particular order.
	n.wait -= dt
	dark := true
	for i := range n.Lanterns {
		l := &n.Lanterns[i]
		if l.lit != lights && n.wait <= 0 {
			l.lit = lights
			n.wait = 1 + 1.6*n.rng.Float64()
		}
		to := 0.0
		if l.lit {
			to = 1
		}
		l.Light += clamp(to-l.Light, -dt/1.5, dt/1.5)
		dark = dark && l.Light == 0
	}
	if !n.evening && dark {
		n.Lanterns = nil
	}
}

// hangLanterns looks for branches with room below them, low ones first.
func (w *World) hangLanterns() {
	n, t := &w.NewYear, w.Tree
	order := n.rng.Perm(len(t.Nodes))
	free := func(i int) bool {
		a := &t.Nodes[i]
		if a.Size < 0.6 || a.Radius > 2.6 || a.Y > w.RootY()-34*t.Scale || a.Y < 12 || a.X < 8 || a.X > float64(w.W)-8 {
			return false
		}
		for _, q := range w.Visits.Wishes {
			if b := &t.Nodes[q.Node]; math.Hypot(a.X-b.X, a.Y-b.Y) < 9 {
				return false
			}
		}
		for _, l := range n.Lanterns {
			if b := &t.Nodes[l.Node]; math.Hypot(a.X-b.X, a.Y-b.Y) < 12.5 {
				return false
			}
		}
		for k := range t.Nodes {
			b := &t.Nodes[k]
			if dy := b.Y - a.Y; b.Size > 0.3 && dy > 2 && dy < 10 && math.Abs(b.X-a.X) < 2+b.Radius*t.Scale {
				return false
			}
		}
		return true
	}
	for len(n.Lanterns) < 11 {
		best := -1
		for _, i := range order {
			if (best < 0 || t.Nodes[i].Y > t.Nodes[best].Y) && free(i) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		n.Lanterns = append(n.Lanterns, Lantern{Node: best, Dye: len(n.Lanterns) % 3, Phase: 6 * n.rng.Float64()})
	}
	n.rng.Shuffle(len(n.Lanterns), func(a, b int) { n.Lanterns[a], n.Lanterns[b] = n.Lanterns[b], n.Lanterns[a] })
}

func (w *World) stepRockets(dt float64) {
	n := &w.NewYear
	keep := n.Rockets[:0]
	for _, r := range n.Rockets {
		if r.T += dt; r.T < RocketRise+RocketFall {
			keep = append(keep, r)
		}
	}
	n.Rockets = keep
	if n.next -= dt; !n.show || n.next > 0 {
		return
	}
	n.next = 0.45 + 1.0*n.rng.Float64()
	if w.P.Gentle {
		n.next *= 2
	}
	W, H := float64(w.W), float64(w.H)
	r := Rocket{X: W - (12+0.30*W*n.rng.Float64())*math.Min(1, 320/W), Y: H * (0.38 + 0.24*n.rng.Float64()), From: H * 0.78,
		Size: 10 + 8*n.rng.Float64(), Kind: n.rng.Intn(4), Seed: n.rng.Intn(1 << 20)}
	if n.rng.Intn(5) == 0 { // another village, further away
		r.X, r.Y, r.Size = W*(0.02+0.6*n.rng.Float64()), H*(0.5+0.12*n.rng.Float64()), 7+4*n.rng.Float64()
	}
	n.Rockets = append(n.Rockets, r)
}

// watchFireworks brings dad and child out for the show.
func (w *World) watchFireworks() {
	v, n := &w.Visits, &w.NewYear
	v.stay = w.midnight()
	n.came = true
	if v.stay <= 0 {
		n.called, n.t = true, 0
		v.stay = calledLast + 8
	}
	v.from = 1
	spot := w.aside(clamp(w.RootX()+72, 20, float64(w.W)-40))
	dad, kid := w.enter(Dad, w.edge(1), 5), w.enter(Child, w.edge(1)+16, 7)
	kid.pace = 14
	dad.walk(Walk, spot)
	kid.walk(Walk, spot+17)
	see := func(a *actor) func() { return func() { a.Left = false } }
	up := func() bool { return len(n.Rockets) > 0 }
	for range 60 {
		dad.do(deed{pose: Stand, secs: 6 + 8*v.rng.Float64(), begin: see(dad), spare: true})
		dad.do(deed{pose: Stand, done: up, begin: see(dad), spare: true})
		dad.do(deed{pose: Point, secs: 2 + 2*v.rng.Float64(), begin: see(dad), spare: true})
		dad.do(deed{pose: Stand, secs: 9 + 8*v.rng.Float64(), begin: see(dad), spare: true})
	}
	for range 200 {
		kid.do(deed{pose: Stand, done: up, begin: see(kid), spare: true})
		kid.do(deed{pose: Stand, secs: RocketRise + 0.3, begin: see(kid), spare: true})
		kid.do(deed{pose: Cheer, secs: 2 + 1.5*v.rng.Float64(), begin: see(kid), spare: true,
			during: func(float64) { kid.off = 2 * math.Abs(math.Sin(kid.t*math.Pi/0.5)) }})
		kid.do(deed{pose: Stand, secs: 1.5 + 4*v.rng.Float64(), begin: func() { kid.off = 0; kid.Left = false }, spare: true})
	}
	for _, a := range []*actor{dad, kid} {
		a.do(deed{pose: Stand, secs: 0.6 + v.rng.Float64(), begin: func() { a.off = 0 }})
		a.walk(Walk, w.edge(1))
	}
}
