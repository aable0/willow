package sim

import (
	"errors"
	"math"
)

// Small life in the grass: butterflies on fine days, mushrooms after autumn
// rain and a hedgehog at dusk. They belong to the animals.

type Butterfly struct {
	X, Y  float64
	Kind  int // colour
	Left  bool
	Rest  float64 // seconds left on a flower
	Clock float64 // of the wings

	id     int64
	vx, vy float64
	tx, ty float64
	hurry  float64
}

// Open is 0 with the wings up .. 2 flat.
func (b *Butterfly) Open() int {
	return int(math.Round(1 - math.Cos(b.Clock)))
}

// Mushroom stands where it always comes up on this hill.
type Mushroom struct {
	X, Y float64
	Size float64 // 0..1
	Red  bool
}

type Meadowlife struct {
	Butterflies []Butterfly
	Mushrooms   []Mushroom
	damp        float64 // 0..1, how wet the ground still is
}

func (w *World) stepMeadow(dt float64, on bool) {
	m, rng := &w.Meadow, w.Animals.rng
	season, area := math.Mod(w.Season, 4), float64(w.W)/320

	want := 0
	if on && season > 0.45 && season < 2.0 && w.Wet < 0.15 {
		want = int(math.Round(4 * area * smooth(0.4, 0.8, w.Daylight()) * smooth(0.85, 0.55, w.Wind.Speed())))
	}
	if len(m.Butterflies) < want && rng.Float64() < 0.3*dt {
		b := Butterfly{X: w.edge(1) - 8, Kind: rng.Intn(3), id: rng.Int63n(1 << 30)}
		if rng.Intn(2) == 0 {
			b.X = w.edge(-1) + 8
		}
		b.Y = w.ridgeAt(b.X) - 14
		b.tx, b.ty = w.flower(rng.Float64(), rng.Float64())
		m.Butterflies = append(m.Butterflies, b)
	}
	keep := m.Butterflies[:0]
	for i, b := range m.Butterflies {
		leaving := i >= want
		if math.Abs(w.Wind.mouse(b.X, b.Y)) > 0.1 {
			b.Rest, b.hurry = 0, 1.5
			b.tx, b.ty = w.flower(rng.Float64(), rng.Float64())
		}
		b.hurry = math.Max(0, b.hurry-dt)
		if b.Rest > 0 && !leaving {
			b.Rest -= dt
			b.Clock = math.Mod(b.Clock+1.6*dt, 2*math.Pi) // slowly up and down
			if b.Rest <= 0 {
				b.tx, b.ty = w.flower(rng.Float64(), rng.Float64())
			}
			keep = append(keep, b)
			continue
		}
		b.Clock = math.Mod(b.Clock+17*dt*w.soften(0.4), 2*math.Pi)
		tx, ty := b.tx, b.ty
		if leaving {
			if tx = w.edge(1); b.X < float64(w.W)/2 {
				tx = w.edge(-1)
			}
			ty = w.ridgeAt(b.X) - 30
		}
		dx, dy := tx-b.X, ty-b.Y
		far := math.Hypot(dx, dy)
		if far < 2 && !leaving {
			b.Rest = 3 + 7*rng.Float64()
			b.X, b.Y = tx, ty
			keep = append(keep, b)
			continue
		}
		// It wanders up and down on its way, less so when it is nearly there.
		side, up := w.Wind.Flow(b.X)
		pace, loose := 13+16*b.hurry, math.Min(1, far/24)
		vx := dx/far*pace + loose*(34*(noise(w.T*0.9, b.id)-0.5)+22*side)
		vy := dy/far*pace + loose*(46*(noise(w.T*1.1, b.id+1)-0.5)-7-16*up)
		b.vx, b.vy = approach(b.vx, vx, 0.18, dt), approach(b.vy, vy, 0.18, dt)
		b.X += b.vx * dt
		b.Y = math.Min(b.Y+b.vy*dt, w.ridgeAt(b.X)+26)
		if math.Abs(b.vx) > 3 {
			b.Left = b.vx < 0
		}
		if !leaving || b.X > -8 && b.X < float64(w.W)+8 {
			keep = append(keep, b)
		}
	}
	m.Butterflies = keep

	// Mushrooms need autumn and rain, and outlast it by some minutes.
	if w.Wet > 0.3 {
		m.damp = math.Min(1, m.damp+dt*w.Wet/35)
	} else {
		m.damp = math.Max(0, m.damp-dt/900)
	}
	autumn := smooth(1.95, 2.15, season) * (1 - smooth(2.8, 2.92, season))
	if !on {
		autumn = 0
	}
	if autumn == 0 && len(m.Mushrooms) == 0 {
		return
	}
	if n := int(9 * area); len(m.Mushrooms) != n {
		m.Mushrooms = make([]Mushroom, n)
		for i := range m.Mushrooms {
			q, k := &m.Mushrooms[i], int64(i/3) // in threes
			mid := w.RootX() + (hash01(k*7+3)-0.45)*float64(w.W)*0.55
			q.X = clamp(mid+float64(i%3)*5-5+2*hash01(int64(i)*5+1), 6, float64(w.W)-6)
			q.Y = w.ridgeAt(q.X) + 5 + 13*hash01(k*11+5) + 3*hash01(int64(i)*13+2)
			q.Red = hash01(k*17+9) < 0.55
		}
	}
	left := false
	for i := range m.Mushrooms {
		q := &m.Mushrooms[i]
		// A few are always out in autumn; the rest wait for the rain.
		to := autumn * clamp((0.32+m.damp)*1.5-hash01(int64(i)*29+4), 0, 1)
		q.Size = clamp(q.Size+clamp(to-q.Size, -dt/6, dt/12), 0, 1)
		left = left || q.Size > 0
	}
	if !left && autumn == 0 {
		m.Mushrooms = nil
	}
}

// flower is a place in the grass where a butterfly would sit.
func (w *World) flower(a, b float64) (x, y float64) {
	x = float64(w.W) * (0.06 + 0.88*a)
	return x, w.ridgeAt(x) + 2 + 16*b
}

func (w *World) hedgehogShies(season, hour float64) error {
	switch {
	case season > 2.92 || season < 0.1:
		return errors.New("it sleeps through the winter (try: willow set season autumn)")
	case daylight(season, hour) > 0.6:
		return errors.New("it comes out at dusk (try: willow set time 21)")
	}
	return nil
}

// hedgehog shuffles across the hill with its nose down.
func (w *World) hedgehog(b *Beast) {
	const depth, pace = 14, 9
	rng, from, wide := w.Animals.rng, 1.0, float64(w.W)
	if rng.Intn(2) == 0 {
		from = -1
	}
	b.X = w.edge(from)
	b.Y = w.ridgeAt(b.X) + depth
	stops := 3 + rng.Intn(2)
	if w.P.Cycle && !b.called {
		stops = 1
	}
	for i := range stops {
		x := wide/2 + from*wide*(0.5-(float64(i)+0.5+0.5*rng.Float64())/float64(stops+1))
		b.add(w.ground(b, x, pace, depth, 0, nil), b.rest(Digging, 2+3*rng.Float64(), 0.5))
	}
	b.home = func() {
		out := w.edge(-from)
		if (b.X-wide/2)*from > 0 {
			out = w.edge(from)
		}
		b.add(w.ground(b, out, pace*1.4, depth, 0, nil))
	}
}

// rollUp is what a hedgehog does instead of running away.
func (b *Beast) rollUp() {
	if b.On && b.Act != Curled {
		b.plan = append([]chore{b.rest(Curled, 4.5, 9)}, b.plan...)
	}
}
