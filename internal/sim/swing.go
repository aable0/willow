package sim

import "math"

// Swing hangs from a thick branch. The wind moves it, and now and then a child
// comes to use it.
type Swing struct {
	On     bool
	AX, AY [2]float64 // where the ropes are tied, left and right
	X, Y   float64    // middle of the seat
	Out    float64    // 0 rolled up .. 1 hanging, when it is put up
	Angle  float64    // positive to the right
	Speed  float64

	rider bool
	pump  float64 // how high the rider wants to go, in radians
	node  int
	tree  *Tree
	long  float64
}

const (
	swingHalf = 4.0 // half the distance between the ropes
	seatHigh  = 9.0 // above the grass
	seatDepth = 7.0
)

// swingBranch is the branch for it: strong, low, and far enough from the trunk
// to swing freely. It is -1 if there is none.
func (w *World) swingBranch() int {
	t, best, score := w.Tree, -1, 0.0
	for i := range t.Nodes {
		n := &t.Nodes[i]
		if i == 0 || n.Size < 0.9 || n.Parent <= 0 {
			continue
		}
		r, high, out := n.Radius*t.Scale, w.ridgeAt(n.X)-n.Y, math.Abs(n.X-w.RootX())
		if r < 1 || high < 34 || high > 84 || out < 24 || out > 66 || n.X < 30 || n.X > float64(w.W)-30 || math.Abs(math.Sin(n.restA)) > 0.9 {
			continue
		}
		// Low, so that the ropes cross no other branch.
		if s := 0.6*r - 0.12*high - 0.01*out; best < 0 || s > score {
			best, score = i, s
		}
	}
	return best
}

func (w *World) stepSwing(dt float64) {
	s := &w.Swing
	if s.tree != w.Tree {
		*s = Swing{tree: w.Tree, node: -1}
	}
	want := (w.P.Extras.Swing || w.Visits.Who == "swing") && w.Tree.Age > 0.7
	if s.Out == 0 {
		if s.On = false; !want {
			return
		}
		if s.node = w.swingBranch(); s.node < 0 {
			return
		}
	}
	if w.Tree.Nodes[s.node].Size < 0.8 {
		want = false
	}
	if want {
		s.Out = math.Min(1, s.Out+dt/1.5)
	} else if s.Out = math.Max(0, s.Out-dt/1.5); s.Out == 0 {
		return
	}
	n := &w.Tree.Nodes[s.node]
	p := &w.Tree.Nodes[n.Parent]
	ax := n.X
	for k, side := range [2]float64{-1, 1} { // the branch goes up or down between them
		x := ax + side*swingHalf
		s.AX[k], s.AY[k] = x, n.Y
		if d := p.X - n.X; math.Abs(d) > 1 {
			s.AY[k] = n.Y + clamp((x-n.X)/d, -0.5, 1)*(p.Y-n.Y)
		}
	}
	ay := (s.AY[0] + s.AY[1]) / 2
	long := math.Max(14, w.ridgeAt(ax)+seatDepth-seatHigh-ay)
	if !s.On {
		s.long = long
	}
	s.On = true
	s.long = approach(s.long, long, 0.8, dt)

	// A pendulum. The rider leans with it to go higher, or drags the feet.
	const pace = 2.3 // a swing and back in 2.7 seconds
	drag, push := 0.16, 3.2*w.Wind.At(ax)
	if s.rider {
		push *= 0.15
		reach := math.Hypot(s.Angle, s.Speed/pace)
		if s.pump > 0 && reach < 0.03 {
			s.Speed += 0.12 // off the ground
		}
		drag = clamp((reach-s.pump)*2.5, -0.35, 1.6)
	}
	acc := -pace*pace*math.Sin(s.Angle) - drag*s.Speed + push*0.8
	s.Speed += acc * dt
	s.Angle += s.Speed * dt
	if s.Angle > 0.75 || s.Angle < -0.75 {
		s.Angle, s.Speed = clamp(s.Angle, -0.75, 0.75), s.Speed*0.5
	}
	s.X = ax + s.long*s.Out*math.Sin(s.Angle)
	s.Y = ay + s.long*s.Out*math.Cos(s.Angle)
}

// swingTime: a child runs up, swings, and runs home.
func (w *World) swingTime() {
	v, s := &w.Visits, &w.Swing
	side := 1.0
	if s.On && s.X < w.RootX() {
		side = -1
	}
	v.from, v.settled = side, false
	kid := w.enter(Child, w.edge(side), seatDepth)
	kid.pace = 17
	seat := w.RootX() + side*40
	if s.node >= 0 && s.node < len(w.Tree.Nodes) {
		seat = w.Tree.Nodes[s.node].X
	}
	tree := func() { kid.Left = side > 0 }
	high := 0.40 * w.soften(0.4)

	kid.walk(Walk, seat)
	kid.do(deed{pose: Cheer, secs: 1, begin: func() { v.settled = true; tree() }})
	// It takes the seat when it hangs still; getting on and off is a short hop.
	sit := 0.0
	on := func(dt, to float64) {
		if !s.On { // it was taken away: down to the ground
			sit, kid.off = math.Max(0, sit-2.5*dt), math.Max(0, kid.off-30*dt)
			return
		}
		if s.rider = true; to > sit {
			sit = math.Min(to, sit+2.5*dt)
		} else {
			sit = math.Max(to, sit-2.5*dt)
		}
		kid.X = seat + (s.X-seat)*sit
		kid.off = sit * (w.ridgeAt(kid.X) + kid.depth - s.Y - 1)
		kid.Left = side < 0
	}
	kid.do(deed{pose: Stand, done: func() bool { return math.Hypot(s.Angle, s.Speed) < 0.05 || !s.On }, begin: tree,
		during: func(float64) { s.rider, s.pump = true, 0 }})
	kid.do(deed{pose: SwingOn, spare: true, done: func() bool { return v.t > 95 && !v.called || v.t > 160 || !s.On }, during: func(dt float64) {
		s.pump = high
		on(dt, 1)
		kid.Frame = legs(s, side < 0)
	}})
	kid.do(deed{pose: SwingOn, done: func() bool { return math.Hypot(s.Angle, s.Speed) < 0.08 || !s.On }, during: func(dt float64) {
		s.pump = 0
		on(dt, sit)
		kid.Frame = legs(s, side < 0)
	}})
	kid.do(deed{pose: SwingOn, done: func() bool { return sit <= 0 && kid.off < 0.5 }, during: func(dt float64) {
		if s.On {
			seat = s.X
		}
		on(dt, 0)
		kid.Frame = 1
	}})
	kid.do(deed{pose: Stand, secs: 0.6, begin: func() { s.rider, kid.off = false, 0 }})
	kid.walk(Walk, w.edge(side))
}

// legs: stretched on the way forward, down, or tucked in on the way back.
func legs(s *Swing, left bool) int {
	v := s.Speed
	if left {
		v = -v
	}
	switch {
	case v > 0.18:
		return 0
	case v < -0.18:
		return 2
	}
	return 1
}
