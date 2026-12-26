package sim

import (
	"math"
	"sort"
)

// The visits themselves. Distances are in pixels; a grown-up is 22 high.

// guitarist sits down against the trunk and plays, to the beat if there is one.
func (w *World) guitarist() {
	v := &w.Visits
	side, from := v.coin(), v.coin()
	v.from, v.settled = from, false
	seat := w.RootX() + side*(4+8*w.Tree.Scale)
	g := w.enter(Guitarist, w.edge(from), 5)
	g.walk(Walk, seat)
	outward := func() { g.Left = side < 0 }
	g.do(deed{pose: Crouch, secs: 0.4, begin: outward})
	own, playing := 0.0, false
	g.do(deed{pose: Play, spare: true, done: func() bool { return false }, begin: func() { v.settled = true; outward() }, during: func(dt float64) {
		beat := w.beat
		if w.playing > 0.4 && w.groove > 0.3 {
			playing = true
		} else { // alone: a slow song, a rest, another one
			own += dt * 1.2
			beat = own
			playing = math.Mod(own, 56) < 46
		}
		g.Frame = 0
		if !playing {
			return
		}
		if f := beat - math.Floor(beat); f < 0.5 {
			g.Frame |= 1
		}
		if f := beat/2 - math.Floor(beat/2); f < 0.2 {
			g.Frame |= 2
		}
		if int(math.Floor(beat/4))&1 == 1 {
			g.Frame |= 4
		}
	}})
	g.do(deed{pose: Crouch, secs: 0.4})
	g.walk(Walk, w.edge(v.coin()))
}

// photographer looks for the right place, three times.
func (w *World) photographer() {
	v := &w.Visits
	side, root := v.coin(), w.RootX()
	at := func(d float64) float64 { return w.aside(clamp(root+d, 14, float64(w.W)-14)) }
	p := w.enter(Photographer, w.edge(side), 5)
	shoot := func(x float64, how Pose) {
		p.do(deed{pose: Walk, to: &x, spare: true})
		tree := func() { p.face(root) }
		p.do(deed{pose: Stand, secs: 1.5 + 2*v.rng.Float64(), begin: tree, spare: true})
		for range 2 + v.rng.Intn(2) {
			p.do(deed{pose: how, secs: 4 + 4*v.rng.Float64(), begin: tree, spare: true})
			p.do(deed{pose: Look, secs: 2.5 + 2*v.rng.Float64(), spare: true})
		}
	}
	shoot(at(side*(95+20*v.rng.Float64())), Aim)
	shoot(at(side*(58+14*v.rng.Float64())), Kneel)
	shoot(at(-side*(70+20*v.rng.Float64())), Aim)
	out := w.edge(-side)
	if v.rng.Intn(3) == 0 {
		out = w.edge(side)
	}
	p.walk(Walk, out)
}

// picnic: they spread a blanket, eat, drink and talk.
func (w *World) picnic() {
	v := &w.Visits
	side := v.coin()
	c := clamp(w.RootX()+side*(64+8*v.rng.Float64()), 34, float64(w.W)-34)
	v.from, v.settled = side, false
	b := &Blanket{X: c, Y: w.ridgeAt(c) + 10, Side: side}
	her, him := w.enter(Woman, w.edge(side), 6), w.enter(Man, w.edge(side)+side*17, 6)
	her.depth, him.depth = 7, 7

	him.walk(Carry, c+side*27)
	him.do(deed{pose: Crouch, done: func() bool { return b.Open >= 1 }, begin: func() { v.Blanket, v.settled = b, true },
		during: func(dt float64) { b.Open = math.Min(1, b.Open+dt/2) }})
	him.walk(Walk, c+side*14)
	him.do(deed{pose: Crouch, secs: 0.4})

	her.walk(Carry, c-side*29)
	her.do(deed{pose: Carry, done: func() bool { return b.Open >= 1 }, begin: func() { her.face(c) }})
	her.walk(Carry, c-side*14)
	her.do(deed{pose: Crouch, secs: 0.4, begin: func() { b.Basket = true }})

	// They take turns.
	until, speaks := 0.0, 0
	chat := func(a *actor, me int) deed {
		return deed{pose: Sit, spare: true, done: func() bool { return false }, begin: func() { a.face(c) }, during: func(dt float64) {
			if v.t > until {
				until, speaks = v.t+2.5+4*v.rng.Float64(), v.rng.Intn(7)
			}
			a.Frame = 0
			switch {
			case speaks == me && math.Mod(v.t, 1.7) < 1.1:
				a.Frame = 1
			case speaks == me+2:
				a.Frame = 2
			}
		}}
	}
	her.do(chat(her, 0))
	him.do(chat(him, 1))

	her.do(deed{pose: Crouch, secs: 0.5})
	her.do(deed{pose: Carry, begin: func() { b.Basket = false }})
	her.walk(Carry, c-side*29)
	her.do(deed{pose: Carry, done: func() bool { return v.Blanket == nil }, begin: func() { her.face(c) }})
	her.walk(Carry, w.edge(side))
	him.do(deed{pose: Crouch, secs: 0.6})
	him.walk(Walk, c+side*27)
	him.do(deed{pose: Crouch, done: func() bool { return b.Open <= 0 }, begin: func() { him.face(c) },
		during: func(dt float64) {
			if math.Abs(her.X-c) > 26 {
				b.Open = math.Max(0, b.Open-dt/1.6)
			}
		}})
	him.do(deed{pose: Carry, begin: func() { v.Blanket = nil }})
	him.walk(Carry, w.edge(side))
}

// kiteDay: a child flies a kite on the lee side, so that it stands clear of
// the tree, and dad looks on.
func (w *World) kiteDay() {
	v := &w.Visits
	side := 1.0
	if w.Wind.x < 0 {
		side = -1
	}
	root := w.RootX()
	stand := root + side*62
	if side > 0 {
		stand = root + math.Min(80, 0.4*(float64(w.W)-root))
	}
	stand = w.aside(clamp(stand, 20, float64(w.W)-20))
	home := w.aside(clamp(stand+side*20, 12, float64(w.W)-12))
	dad, kid := w.enter(Dad, w.edge(side), 5), w.enter(Child, w.edge(side)+side*16, 7)
	kid.pace = 14
	k := &Kite{line: 6}
	v.Kite = k
	look := func(a *actor) func() { return func() { a.Left = side < 0 } }

	dad.walk(Walk, stand)
	for range 40 {
		dad.do(deed{pose: Stand, secs: 5 + 8*v.rng.Float64(), begin: look(dad), spare: true})
		dad.do(deed{pose: Point, secs: 1.5 + 2*v.rng.Float64(), begin: look(dad), spare: true})
	}
	dad.do(deed{pose: Stand, done: func() bool { return !k.Up }, begin: look(dad)})
	dad.walk(Walk, w.edge(side))

	fly := func(dt float64) { k.line = math.Min(k.line+dt*11, 0.4*float64(w.H)) }
	kid.walk(Carry, home-side*14)
	kid.do(deed{pose: Stand, secs: 1.2, begin: look(kid), spare: true})
	run := func(x float64) {
		kid.do(deed{pose: Run, to: &x, spare: true, begin: func() { k.Up, kid.pace = true, 26 }, during: fly})
	}
	run(home)
	for range 30 {
		kid.do(deed{pose: Fly, secs: 4 + 9*v.rng.Float64(), begin: look(kid), during: fly, spare: true})
		run(w.aside(clamp(home+side*(-12+22*v.rng.Float64()), 12, float64(w.W)-12)))
	}
	kid.do(deed{pose: Fly, done: func() bool { return k.line <= 6 }, begin: look(kid),
		during: func(dt float64) { k.line = math.Max(6, k.line-dt*22) }})
	kid.do(deed{pose: Carry, begin: func() { k.Up, kid.pace = false, 14 }})
	kid.walk(Carry, w.edge(side))
}

func (w *World) stepKite(dt float64) {
	v := &w.Visits
	k := v.Kite
	if k == nil {
		return
	}
	k.Clock += dt * (3 + 5*math.Abs(w.Wind.x))
	for _, a := range v.cast {
		if a.Who != Child {
			continue
		}
		dir := 1.0
		if a.Left {
			dir = -1
		}
		if !k.Up {
			k.X, k.Y = a.X-dir*5, a.Y-6
			return
		}
		k.HandX, k.HandY = a.X+dir*3, a.Y-14
		s := w.Wind.At(k.X)
		lean := 0.8 * math.Tanh(1.6*s)
		up := math.Sqrt(1-lean*lean) * clamp(0.5+1.4*math.Abs(s)+0.5*w.Wind.Up(k.X), 0.3, 1)
		free := k.line / (0.4 * float64(w.H)) // a short line leaves no room to dance
		x := k.HandX + k.line*lean + 7*free*(noise(w.T*0.55, 91)-0.5)
		y := k.HandY - k.line*up + 9*free*(noise(w.T*0.7, 92)-0.5)
		x, y = clamp(x, 6, float64(w.W)-6), clamp(y, 8, a.Y-10)
		k.X, k.Y = approach(k.X, x, 0.35+0.5*free, dt), approach(k.Y, y, 0.35+0.4*free, dt)
	}
}

// aviator only passes, far off.
func (w *World) aviator() {
	v := &w.Visits
	p := &v.Plane
	*p = Plane{On: true, X: -24, Y: float64(w.H) * (0.12 + 0.14*v.rng.Float64())}
	if v.coin() < 0 {
		p.Left, p.X = true, float64(w.W)+24
	}
}

func (w *World) stepPlane(dt float64) {
	p := &w.Visits.Plane
	if !p.On {
		return
	}
	p.Clock += dt
	dir := 1.0
	if p.Left {
		dir = -1
	}
	p.X += dir * (21 + 5*w.Wind.x*dir) * dt
	p.Y += 1.6 * math.Sin(p.Clock*0.7) * dt
	p.On = p.X > -26 && p.X < float64(w.W)+26
}

// branch finds a place for one more cloth: low, thin enough to tie around, in
// reach of a ladder and not beside another cloth. It is -1 if there is none.
func (w *World) branch() int {
	t := w.Tree
	type place struct {
		node int
		high float64
	}
	var ps []place
	for i := range t.Nodes {
		n := &t.Nodes[i]
		high := w.ridgeAt(n.X) - n.Y
		out := math.Abs(n.X - w.RootX())
		if r := n.Radius * t.Scale; i == 0 || n.Size < 0.9 || r < 0.5 || r > 3.2 || high < 24 || high > 82 || out < 5 || out > 74 || n.X < 20 || n.X > float64(w.W)-20 {
			continue
		}
		free := true
		for _, q := range w.Visits.Wishes {
			m := &t.Nodes[q.Node]
			free = free && math.Hypot(m.X-n.X, m.Y-n.Y) > 6
		}
		if free {
			ps = append(ps, place{i, high})
		}
	}
	if len(ps) == 0 {
		return -1
	}
	sort.SliceStable(ps, func(a, b int) bool { return ps[a].high < ps[b].high })
	pick := 0
	if v := &w.Visits; v.rng != nil {
		pick = v.rng.Intn(min(len(ps), 6))
	}
	return ps[pick].node
}

// wish: somebody leans a ladder against the tree and ties a cloth to a branch.
func (w *World) wish() {
	v := &w.Visits
	node := w.branch()
	if node < 0 {
		return
	}
	n := &w.Tree.Nodes[node]
	side := math.Copysign(1, n.X-w.RootX())
	foot := n.X + side*11
	dye := v.rng.Intn(Dyes)
	if k := len(v.Wishes); k > 0 && v.Wishes[k-1].Dye == dye {
		dye = (dye + 1) % Dyes
	}
	a := w.enter(Wisher, w.edge(side), 4)
	l := &Ladder{Carried: true}
	v.Ladder = l
	hold := func(float64) { l.X, l.Y = a.X, a.Y-15 }
	from := foot + side*5
	a.do(deed{pose: Carry, to: &from, during: hold})
	short, reach := 26.0, 0.0
	lean := func() {
		full := math.Max(8, w.ridgeAt(foot)+a.depth-n.Y+4)
		reach = clamp(reach, 0, full)
		l.X, l.Y = foot, w.ridgeAt(foot)+a.depth
		l.TX, l.TY = foot-side*11*reach/full, l.Y-reach
	}
	a.do(deed{pose: Stand, secs: 3.4, begin: func() { l.Carried, reach = false, short; a.face(foot) }, during: func(dt float64) {
		reach += 26 * dt
		lean()
	}})
	a.do(deed{pose: Walk, to: &foot, during: func(float64) { lean() }})
	top := func() float64 { return math.Max(4, w.ridgeAt(foot)+a.depth-n.Y-15) }
	climb := func(to func() float64) deed {
		return deed{pose: Climb, done: func() bool { return math.Abs(a.off-to()) < 0.3 }, during: func(dt float64) {
			lean()
			a.off += clamp(to()-a.off, -8*dt, 8*dt)
			a.X = foot - side*11*a.off/math.Max(8, l.Y-l.TY)
			a.Frame = int(a.off/3) & 1
		}}
	}
	a.do(climb(top))
	a.do(deed{pose: Tie, secs: 6, during: func(float64) { lean(); a.Frame = int(a.t*1.6) & 1 }})
	a.do(deed{pose: Tie, secs: 2.5, begin: func() { w.tie(Wish{Node: node, Dye: dye, Day: w.Now}) }, during: func(float64) { lean(); a.Frame = 0 }})
	a.do(climb(func() float64 { return 0 }))
	a.do(deed{pose: Walk, to: &from, during: func(float64) { lean() }, begin: func() { a.off = 0 }})
	a.do(deed{pose: Stand, secs: 3, begin: func() { a.face(foot) }, during: func(float64) { lean() }}) // looks up once more
	a.do(deed{pose: Stand, done: func() bool { return reach <= short }, during: func(dt float64) { reach -= 34 * dt; lean() }})
	a.do(deed{pose: Carry, begin: func() { l.Carried = true; hold(0) }})
	out := w.edge(side)
	a.do(deed{pose: Carry, to: &out, during: hold})
}

func (w *World) tie(q Wish) {
	v := &w.Visits
	if len(v.Wishes) >= maxWishes {
		old := v.Wishes[0]
		n := &w.Tree.Nodes[old.Node]
		v.Fallen = Cloth{On: true, X: n.X, Y: n.Y, Dye: old.Dye}
		v.Wishes = v.Wishes[1:]
	}
	v.Wishes = append(v.Wishes, q)
}

func (w *World) stepFallenCloth(dt float64) {
	c := &w.Visits.Fallen
	if !c.On {
		return
	}
	c.t += dt
	c.X += (30*w.Wind.At(c.X) + 7*math.Sin(c.t*2.3)) * dt
	c.Y += 11 * dt
	if c.Y > w.ridgeAt(c.X)+8 || c.X < -8 || c.X > float64(w.W)+8 {
		c.On = false
	}
}

// aliens: a small saucer looks at the tree and takes one leaf home.
func (w *World) aliens() { w.Visits.Saucer = Saucer{On: true, X: float64(w.W) + 20, Y: -10} }

func (w *World) stepSaucer(dt float64) {
	s := &w.Visits.Saucer
	if !s.On {
		return
	}
	s.Clock += dt
	t := s.Clock
	right := w.RootX() // of the crown
	for _, i := range w.Tree.leafy {
		right = math.Max(right, w.Tree.Nodes[i].X)
	}
	W, H := float64(w.W), float64(w.H)
	hx, hy := math.Min(right+26, W-22), 0.40*H
	hy += 1.6*math.Sin(t*1.1) + 0.8*math.Sin(t*1.9)
	const arrive, beam, taken, off, leave = 7.0, 10.0, 21.0, 23.5, 26.0
	switch {
	case t < arrive:
		u := 1 - math.Pow(1-t/arrive, 3)
		s.X, s.Y = W+20+(hx-W-20)*u, -10+(hy+10)*u
	case t < leave:
		s.X, s.Y = hx, hy
	default:
		u := (t - leave) / 1.8
		s.X, s.Y = hx+(W-hx+60)*u*u*u, hy-(hy+40)*u*u*u
		s.On = u < 1
	}
	s.Beam = smooth(beam, beam+2, t) * (1 - smooth(taken+0.5, off, t))
	ground := w.ridgeAt(s.X) + 2
	if t > beam+2 && !s.Taking && t < taken {
		s.Taking = true
		s.TX, s.TY, s.Leaf = s.X+2, ground, false
		best, near := -1, math.Inf(-1)
		for i := range w.Tree.Leaves {
			l := &w.Tree.Leaves[i]
			n := &w.Tree.Nodes[l.Node]
			if v := n.X - 0.6*math.Abs(n.Y-s.Y-22); l.Grow > 0.9 && v > near { // the closest one
				best, near = i, v
			}
		}
		if best >= 0 {
			l := &w.Tree.Leaves[best]
			n := &w.Tree.Nodes[l.Node]
			s.TX, s.TY, s.Leaf, s.Tone, s.Hue = n.X, n.Y, true, l.Tone, l.Hue
			l.Grow, l.wait = 0, 20
			w.Tree.LeafTicks++
		}
	}
	if s.Taking {
		// Into the beam first, then up.
		s.TX = approach(s.TX, s.X+2*math.Sin(t*2), 1.3, dt)
		if math.Abs(s.TX-s.X) < 6 {
			s.TY -= math.Min(9*dt, math.Max(0, s.TY-s.Y-3))
		} else {
			s.TY += 1.5 * math.Sin(t*1.7) * dt
		}
		if s.TY <= s.Y+4 || t > off {
			s.Taking = false
		}
	}
}
