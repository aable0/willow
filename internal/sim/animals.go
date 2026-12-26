package sim

import (
	"errors"
	"math"
	"math/rand"
	"sort"
)

// Animals live here: a nest with chicks in spring, a squirrel with its nuts in
// autumn, an owl at night and a fox in the snow. They mind the season, the hour
// and the weather, not the visitors.
type Animals struct {
	Nest     Nest
	Squirrel Beast
	Owl      Beast
	Fox      Beast
	Hedgehog Beast
	Tracks   []Track // of the fox, oldest first

	rng *rand.Rand
}

// Act is what an animal is doing.
type Act int

const (
	Going   Act = iota // running or walking; Frame counts steps
	Resting            // sitting: the squirrel eats, the owl looks about
	Digging            // the fox puts its nose into the snow
	Climbing
	Flying
	Curled // the hedgehog, when startled
)

// Beast is one animal, ready to be drawn. X, Y is the ground under its feet.
type Beast struct {
	On          bool
	X, Y        float64
	Left        bool
	Down        bool // climbing head first
	Act         Act
	Frame       int
	ClipL, Clip float64 // seen only between these, when Clip > ClipL: it slips behind the trunk

	plan    []chore
	home    func() // fills plan with the way out
	leaving bool
	called  bool
	next    float64 // seconds until it comes by itself
	went    float64
}

// chore does a bit of work and reports whether it is finished.
type chore func(dt float64) bool

// Track is one paw mark in the snow.
type Track struct{ X, Y, Age float64 }

// TrackLife is how long a mark can be seen, in seconds.
const TrackLife = 150

// Nest sits on a thick branch from early spring until the chicks have flown.
type Nest struct {
	Built  float64 // 0 none .. 1
	X, Y   float64 // the branch under it
	Chicks int
	Gape   bool // beaks open: food is coming
	Clock  float64
	Parent Parent

	node   int
	tree   *Tree
	called bool
	off    bool // sent away
}

// Parent is the bird that feeds the chicks and covers them at night.
type Parent struct {
	On, Sitting bool
	X, Y        float64
	Left        bool
	Wing        int

	state          int
	t, u, far      float64
	fromX, fromY   float64
	leaveX, leaveY float64
}

const (
	parentAway = iota
	parentComing
	parentFeeding
	parentCovering
	parentGoing
)

func isAnimal(name string) bool {
	return name == "nest" || name == "squirrel" || name == "owl" || name == "fox" || name == "hedgehog"
}

func (w *World) beast(name string) *Beast {
	a := &w.Animals
	return map[string]*Beast{"squirrel": &a.Squirrel, "owl": &a.Owl, "fox": &a.Fox, "hedgehog": &a.Hedgehog}[name]
}

// shies says why an animal cannot come now, whoever asks.
func (w *World) shies(name string) error {
	season, hour := w.heading()
	season = math.Mod(season, 4)
	dark := daylight(season, hour) < 0.08
	switch name {
	case "nest":
		if season < 0.15 || season > 1.2 {
			return errors.New("chicks hatch in spring (try: willow set season spring)")
		}
		if w.Tree.Age < 0.7 || w.nestBranch() < 0 {
			return errors.New("the tree is still too small")
		}
		return nil
	case "squirrel":
		switch {
		case season > 2.92 || season < 0.1:
			return errors.New("it sleeps through the winter (try: willow set season autumn)")
		case dark:
			return errors.New("the squirrel sleeps at night (try: willow set time 12)")
		case w.Tree.Age < 0.7 || w.trunkHeight() < 24:
			return errors.New("the tree is still too small")
		}
	case "owl":
		switch {
		case !dark:
			return errors.New("the owl sleeps by day (try: willow set time 23)")
		case w.Tree.Age < 0.7 || len(w.owlBranches()) == 0:
			return errors.New("the tree is still too small")
		}
	case "hedgehog":
		if err := w.hedgehogShies(season, hour); err != nil {
			return err
		}
	case "fox":
		if math.Max(w.Snow, snowTarget(season)) < 0.5 {
			return errors.New("the fox comes with the snow (try: willow set season winter)")
		}
	}
	if w.stormy() || w.P.Storm || w.Wet > 0.5 && !w.snowy() {
		return errors.New("not in this weather")
	}
	return nil
}

// callAnimal is Visit for animals: they need not wait for anybody.
func (w *World) callAnimal(name, title string) string {
	if name == "nest" {
		n := &w.Animals.Nest
		n.called, n.off = true, false
		if n.Parent.state == parentAway {
			n.Parent.t = 0
		}
		return "a bird is on its way to the nest"
	}
	b := w.beast(name)
	if b.On && !b.leaving {
		b.called = true
		return title + " is here already"
	}
	b.On, b.called, b.next = false, true, 0
	return title + " is coming"
}

func (w *World) dismissAnimal(name string) {
	if name == "nest" {
		w.Animals.Nest.off, w.Animals.Nest.called = true, false
		return
	}
	if b := w.beast(name); b.On {
		b.leave()
	} else if b.called {
		b.called, b.next = false, 600
	}
}

func (b *Beast) leave() {
	if b.On && !b.leaving {
		b.leaving, b.plan = true, nil
		b.home()
	}
}

// startle is for a mouse or a click close by.
func (w *World) startle(x, y, reach float64) {
	for _, b := range []*Beast{&w.Animals.Squirrel, &w.Animals.Owl} {
		if b.On && math.Hypot(b.X-x, b.Y-5-y) < reach {
			b.leave()
		}
	}
	if b := &w.Animals.Hedgehog; math.Hypot(b.X-x, b.Y-3-y) < reach {
		b.rollUp()
	}
}

func (w *World) stepAnimals(dt float64) {
	a := &w.Animals
	if a.rng == nil {
		a.rng = rand.New(rand.NewSource(w.Now.UnixNano() ^ 0xa11))
		for _, b := range []*Beast{&a.Squirrel, &a.Owl, &a.Fox, &a.Hedgehog} {
			b.next = 40 + 400*a.rng.Float64()
		}
	}
	w.stepNest(dt)
	rise, set := SunTimes(w.Season)
	alone := w.Visits.Who == "" // they keep away from people
	w.stepBeast(&a.Squirrel, "squirrel", alone && w.Season > 2 && w.Season < 2.9 && w.Hour > rise+1 && w.Hour < set-0.6, w.squirrel, dt)
	w.stepBeast(&a.Owl, "owl", !w.NewYear.night && w.Daylight() < 0.03, w.owl, dt)
	w.stepBeast(&a.Fox, "fox", alone, w.fox, dt)
	dusk := w.Hour > set-0.2 || w.Hour < rise
	w.stepBeast(&a.Hedgehog, "hedgehog", alone && dusk && w.Season > 0.4 && w.Season < 2.8, w.hedgehog, dt)
	w.stepMeadow(dt, w.P.Extras.Animals)

	keep := a.Tracks[:0]
	for _, t := range a.Tracks {
		t.Age += dt * (1 + 2*w.Wet)
		if t.Age < TrackLife && w.Snow > 0.3 {
			keep = append(keep, t)
		}
	}
	a.Tracks = keep
}

func (w *World) stepBeast(b *Beast, name string, comes bool, start func(*Beast), dt float64) {
	rng := w.Animals.rng
	if !b.On {
		if w.P.Cycle {
			b.next = math.Min(b.next, 15)
		}
		if b.next -= dt; b.next > 0 {
			return
		}
		if w.shies(name) != nil || !b.called && (!comes || !w.P.Extras.Animals) {
			b.next, b.called = 5, false // look again soon
			return
		}
		*b = Beast{On: true, called: b.called}
		start(b)
	}
	if !b.leaving && (w.shies(name) != nil || !b.called && !w.P.Extras.Animals) {
		b.leave()
	}
	if b.leaving || w.P.Cycle && !b.called {
		dt *= 1.6
	}
	for len(b.plan) > 0 {
		if !b.plan[0](dt) {
			return
		}
		b.plan, dt = b.plan[1:], 0
		if len(b.plan) == 0 && !b.leaving {
			b.leaving = true
			b.home()
		}
	}
	*b = Beast{next: 480 + 900*rng.Float64()}
	if w.P.Cycle {
		b.next = 5 + 10*rng.Float64()
	}
}

func (b *Beast) add(c ...chore) { b.plan = append(b.plan, c...) }

// rest keeps still for some seconds; the frame changes every beat seconds.
func (b *Beast) rest(act Act, secs, beat float64) chore {
	t := 0.0
	return func(dt float64) bool {
		b.Act, t = act, t+dt
		b.Frame = int(t/beat) & 1
		return t >= secs
	}
}

// ground takes the animal along the hill, depth pixels in front of the ridge.
func (w *World) ground(b *Beast, to, pace, depth, hop float64, step func()) chore {
	return func(dt float64) bool {
		left := to - b.X
		d := math.Min(math.Abs(left), pace*dt)
		if d > 0 {
			b.Left = left < 0
		}
		b.X += math.Copysign(d, left)
		b.went += d
		b.Act, b.Frame = Going, int(b.went/4)&3
		b.Y = w.ridgeAt(b.X) + depth - hop*math.Abs(math.Sin(b.went/8*math.Pi))
		if step != nil {
			step()
		}
		w.shoo(b.X)
		return math.Abs(to-b.X) < 0.01
	}
}

// trunkAt is the middle and the half width of the trunk at a height above its
// foot, following the thickest limb. It moves with the wind.
func (w *World) trunkAt(high float64) (x, half float64) {
	t := w.Tree
	y := w.RootY() - high
	px, py, i := w.RootX(), w.RootY(), 0
	for {
		next := t.thickest(i)
		if next < 0 {
			return px, t.Nodes[i].Radius * t.Scale
		}
		n := &t.Nodes[next]
		if n.Y <= y && n.Y < py {
			f := clamp((py-y)/(py-n.Y), 0, 1)
			return px + (n.X-px)*f, n.Radius * t.Scale
		}
		px, py, i = n.X, n.Y, next
	}
}

// thickest is the child that carries on the trunk, or -1.
func (t *Tree) thickest(i int) int {
	best := -1
	for k := i + 1; k < len(t.Nodes); k++ {
		if n := &t.Nodes[k]; n.Parent == i && n.Size > 0.5 && (best < 0 || n.Radius > t.Nodes[best].Radius) {
			best = k
		}
	}
	return best
}

// trunkHeight is how far up the trunk is wide enough to climb.
func (w *World) trunkHeight() float64 {
	t, i, high := w.Tree, 0, 0.0
	for {
		if i = t.thickest(i); i < 0 || t.Nodes[i].Radius*t.Scale < 3.2 {
			return high
		}
		high = math.Max(high, w.RootY()-t.Nodes[i].Y)
	}
}

// squirrel: down the trunk, a nut to eat, a nut to hide, and up again.
func (w *World) squirrel(b *Beast) {
	const depth = 5
	rng := w.Animals.rng
	top := math.Min(w.trunkHeight()-6, 62)
	high, slip := top, 1.0
	place := func() {
		x, half := w.trunkAt(high)
		b.X, b.Y = x+slip*(half+4), w.RootY()+depth-high
		b.ClipL, b.Clip = 0, 0
		if slip > 0 {
			b.ClipL, b.Clip = x-half, x+half
		}
	}
	around := func(to float64) chore { // the back of the trunk
		return func(dt float64) bool {
			b.Act, b.Left = Climbing, slip > to
			step := math.Min(math.Abs(to-slip), dt*2)
			slip += math.Copysign(step, to-slip)
			place()
			return math.Abs(to-slip) < 1e-6
		}
	}
	climb := func(to, pace float64) chore {
		wait, t := 0.0, 0.0
		return func(dt float64) bool {
			b.Act, b.Down = Climbing, to < high
			if t += dt; wait > 0 { // it stops to listen
				wait -= dt
			} else {
				high += math.Copysign(math.Min(math.Abs(to-high), pace*dt), to-high)
				if b.Frame = int(high/3) & 1; rng.Float64() < 0.5*dt && !b.leaving {
					wait = 0.4 + 0.9*rng.Float64()
				}
			}
			place()
			return math.Abs(to-high) < 0.01
		}
	}
	place()
	b.Act, b.Down = Climbing, true
	b.add(around(0), climb(0, 26))
	side := 1.0
	if rng.Intn(2) == 0 {
		side = -1
	}
	rounds := 2 + rng.Intn(2)
	if w.P.Cycle && !b.called {
		rounds = 1
	}
	for range rounds {
		root := w.RootX()
		at := func(from, to float64) float64 {
			return w.aside(clamp(root+side*(from+(to-from)*rng.Float64()), 14, float64(w.W)-14))
		}
		b.add(w.ground(b, at(26, 50), 44, depth, 2.2, nil), b.rest(Resting, 5+4*rng.Float64(), 0.28),
			w.ground(b, at(60, 100), 44, depth, 2.2, nil), b.rest(Digging, 2.6, 0.16), b.rest(Resting, 2+2*rng.Float64(), 9))
		side = -side
	}
	b.home = func() {
		if b.Act != Climbing {
			foot, _ := w.trunkAt(0)
			b.add(w.ground(b, foot, 52, depth, 2.2, nil))
			b.add(func(float64) bool { high, slip = 0, 0; return true })
		}
		b.add(climb(top, 30), around(1))
	}
}

// owlBranches are the thick, not too steep branches an owl would choose.
func (w *World) owlBranches() (is []int) {
	t := w.Tree
	for i := range t.Nodes {
		n := &t.Nodes[i]
		r, high, out := n.Radius*t.Scale, w.RootY()-n.Y, math.Abs(n.X-w.RootX())
		if i == 0 || n.Size < 0.9 || r < 1 || r > 5 || high < 34 || high > 100 || out < 10 || out > 70 || math.Abs(math.Sin(n.restA)) > 0.85 {
			continue
		}
		if q := &w.Animals.Nest; q.Built > 0 && math.Hypot(n.X-q.X, n.Y-q.Y) < 18 {
			continue
		}
		is = append(is, i)
	}
	// The lowest ones, where the crown does not hide it.
	sort.SliceStable(is, func(a, b int) bool { return t.Nodes[is[a]].Y > t.Nodes[is[b]].Y })
	return is[:min(len(is), 3)]
}

// owl glides in, looks about for a few minutes and glides away.
func (w *World) owl(b *Beast) {
	rng := w.Animals.rng
	is := w.owlBranches()
	node, tree := is[rng.Intn(len(is))], w.Tree
	perch := func() (x, y float64, ok bool) {
		if w.Tree != tree || node >= len(tree.Nodes) {
			return b.X, b.Y, false
		}
		n := &tree.Nodes[node]
		return n.X, n.Y - math.Max(1, n.Radius*tree.Scale) + 1, true
	}
	fly := func(to func() (x, y float64)) chore {
		t, x0, y0, long := 0.0, 0.0, 0.0, 0.0
		return func(dt float64) bool {
			x1, y1 := to()
			if long == 0 {
				x0, y0 = b.X, b.Y
				long = math.Max(0.5, math.Hypot(x1-x0, y1-y0)/62)
			}
			t += dt
			u := math.Min(t/long, 1)
			b.Act, b.Left = Flying, x1 < x0
			b.X, b.Y = x0+(x1-x0)*u, y0+(y1-y0)*u*u*(3-2*u)+9*math.Sin(math.Pi*u)
			b.Frame = 0 // gliding, but it flaps when it starts and lands
			if (u < 0.3 || u > 0.85) && math.Mod(t, 0.5) < 0.25 {
				b.Frame = 1
			}
			return u >= 1
		}
	}
	side := 1.0
	if rng.Intn(2) == 0 {
		side = -1
	}
	b.X, b.Y = w.edge(side), 30+30*rng.Float64()
	b.add(fly(func() (float64, float64) { x, y, _ := perch(); return x, y }))
	stay, turn, blink, shut, look := 150+180*rng.Float64(), 2.0, 3.0, 0.0, 0
	if w.P.Cycle && !b.called {
		stay = 12
	}
	b.add(func(dt float64) bool {
		x, y, ok := perch()
		b.Act, b.X, b.Y = Resting, x, y
		if turn -= dt; turn <= 0 {
			turn, look = 2.5+6*rng.Float64(), rng.Intn(4)
		}
		b.Frame, b.Left = 0, look == 1
		if look == 1 || look == 2 {
			b.Frame = 2
		}
		if blink -= dt; blink <= 0 {
			blink, shut = 2.5+6*rng.Float64(), 0.22
		}
		if shut -= dt; shut > 0 {
			b.Frame = 1
		}
		stay -= dt
		return stay <= 0 || !ok
	})
	b.home = func() {
		y := 20 + 25*rng.Float64()
		b.add(fly(func() (float64, float64) { return w.edge(-side), y }))
	}
}

// fox trots across the hill, smells something, sits down and trots on.
func (w *World) fox(b *Beast) {
	const depth, pace = 11, 17
	rng, last, odd := w.Animals.rng, math.Inf(1), 0.0
	step := func() {
		if math.Abs(b.X-last) < 5 && !math.IsInf(last, 1) || w.Snow < 0.4 {
			return
		}
		a := &w.Animals
		last, odd = b.X, 2-odd
		if len(a.Tracks) < 400 {
			a.Tracks = append(a.Tracks, Track{X: b.X, Y: w.ridgeAt(b.X) + depth - 1 + odd})
		}
	}
	from, wide := 1.0, float64(w.W)
	if rng.Intn(2) == 0 {
		from = -1
	}
	b.X = w.edge(from)
	b.Y = w.ridgeAt(b.X) + depth
	at := func(share float64) float64 { return wide/2 + from*wide*(0.5-share) }
	walk := func(x float64) chore { return w.ground(b, x, pace, depth, 0, step) }
	b.add(walk(at(0.18+0.12*rng.Float64())), b.rest(Digging, 2.5+2*rng.Float64(), 0.45))
	if !w.P.Cycle || b.called {
		b.add(walk(at(0.40+0.1*rng.Float64())), b.rest(Resting, 6+6*rng.Float64(), 9),
			walk(at(0.66+0.12*rng.Float64())), b.rest(Digging, 2+3*rng.Float64(), 0.45))
	}
	b.home = func() {
		out := w.edge(-from)
		if b.leaving && len(b.plan) == 0 && (b.X-wide/2)*from > 0 {
			out = w.edge(from) // not half way yet
		}
		b.add(walk(out))
	}
}

// nestBranch is the thickest branch that is low and flat enough for a nest.
func (w *World) nestBranch() int {
	t, best, score := w.Tree, -1, 0.0
	for i := range t.Nodes {
		n := &t.Nodes[i]
		r, high, out := n.Radius*t.Scale, w.RootY()-n.Y, math.Abs(n.X-w.RootX())
		if i == 0 || n.Size < 0.9 || r < 1.2 || r > 6 || high < 30 || high > 90 || out < 9 || out > 48 || math.Abs(math.Sin(n.restA)) > 0.85 {
			continue
		}
		if s := r - 0.04*high; best < 0 || s > score {
			best, score = i, s
		}
	}
	return best
}

func (w *World) stepNest(dt float64) {
	n, p := &w.Animals.Nest, &w.Animals.Nest.Parent
	if n.tree != w.Tree {
		*n = Nest{tree: w.Tree, node: -1, called: n.called, off: n.off}
	}
	season := math.Mod(w.Season, 4)
	want := (w.P.Extras.Animals || n.called) && !n.off && season > 0.15 && season < 1.2 && w.Tree.Age > 0.7
	if season > 1.3 {
		n.called, n.off = false, false // next year is a new year
	}
	if n.Built == 0 {
		if !want {
			return
		}
		if n.node = w.nestBranch(); n.node < 0 {
			return
		}
	}
	to := 0.0
	if want {
		to = 1
	}
	n.Built = clamp(n.Built+math.Copysign(dt/3, to-n.Built), 0, 1)
	if n.Built == 0 {
		*n = Nest{tree: w.Tree, node: -1, called: n.called, off: n.off}
		return
	}
	b := &w.Tree.Nodes[n.node]
	n.X, n.Y = b.X, b.Y-math.Max(1, b.Radius*w.Tree.Scale)+1
	n.Clock += dt
	n.Chicks = 0
	if season > 0.35 && season < 1.1 && n.Built == 1 {
		n.Chicks = 3
	}
	w.stepParent(n, p, want, dt)
	n.Gape = n.Chicks > 0 && (p.state == parentFeeding || p.state == parentComing && math.Hypot(p.X-n.X, p.Y-n.Y) < 60)
}

func (w *World) stepParent(n *Nest, p *Parent, want bool, dt float64) {
	rng := w.Animals.rng
	cover := want && (n.Chicks == 0 || w.Daylight() < 0.15 || w.Wet > 0.4 || w.P.Storm)
	hurry := w.P.Cycle
	depart := func() {
		p.state, p.u, p.fromX, p.fromY = parentGoing, 0, p.X, p.Y
		p.leaveX, p.leaveY = w.edge(1), 20+60*rng.Float64()
		if rng.Intn(2) == 0 {
			p.leaveX = w.edge(-1)
		}
	}
	fly := func(x, y float64) bool {
		if p.u == 0 {
			p.far = math.Max(20, math.Hypot(x-p.fromX, y-p.fromY))
		}
		p.t += dt
		p.u = math.Min(1, p.u+58*dt/p.far)
		s := p.u * p.u * (3 - 2*p.u)
		p.On, p.Sitting, p.Left = true, false, x < p.fromX
		p.X, p.Y = p.fromX+(x-p.fromX)*p.u, p.fromY+(y-p.fromY)*s+7*math.Sin(math.Pi*p.u)+1.5*math.Sin(p.t*5)*(1-p.u)
		p.Wing = int(p.t*9) & 3
		if p.Wing == 3 {
			p.Wing = 1
		}
		return p.u >= 1
	}
	rim := func() (float64, float64) { return n.X + 10, n.Y - 5 }
	switch p.state {
	case parentAway:
		p.On = false
		if p.t -= dt; want && (p.t <= 0 || cover) {
			p.state, p.t, p.u = parentComing, 0, 0
			p.fromX, p.fromY = w.edge(1), 25+60*rng.Float64()
			if rng.Intn(2) == 0 {
				p.fromX = w.edge(-1)
			}
		}
	case parentComing:
		x, y := rim()
		if cover {
			x, y = n.X, n.Y-5
		}
		if fly(x, y) {
			if p.state, p.t = parentFeeding, 0; cover {
				p.state = parentCovering
			}
		} else if !want {
			depart()
		}
	case parentFeeding:
		p.t += dt
		p.Sitting, p.Left = true, true
		p.X, p.Y = rim()
		if math.Mod(p.t, 0.9) > 0.55 { // down to a beak and up again
			p.X, p.Y = p.X-1, p.Y+1
		}
		if p.t > 3.2 || !want {
			depart()
		}
	case parentCovering:
		p.On, p.Sitting = true, true
		p.X, p.Y = n.X, n.Y-4
		if !cover {
			depart()
		}
	case parentGoing:
		if fly(p.leaveX, p.leaveY) {
			p.state, p.On, p.t = parentAway, false, 9+18*rng.Float64()
			if hurry {
				p.t = 2 + 4*rng.Float64()
			}
		}
	}
}
