package sim

import (
	"math"
	"slices"
)

// Snowman stands on the hill once dad and child have built it, until spring.
type Snowman struct {
	At    float64 `json:"at"`    // share of the width of the picture
	Whole float64 `json:"whole"` // 1 .. 0 molten
	Stage int     `json:"-"`     // 1 a face and arms, 2 nose and scarf, 3 a hat: finished
}

// Ball of snow, while they build. Y is its lowest point.
type Ball struct{ X, Y, R float64 }

const (
	snowmanDepth = 5
	finished     = 3
)

// SnowmanAt is the ground under the snowman.
func (w *World) SnowmanAt() (x, y float64) {
	x = w.Visits.Snowman.At * float64(w.W)
	return x, w.ridgeAt(x) + snowmanDepth
}

// thaw is how much of a snowman the season leaves: all until early March,
// nothing after the first week of April.
func thaw(season float64) float64 {
	if season > 2.9 {
		return 1
	}
	return clamp((0.42-season)/0.32, 0, 1)
}

func (w *World) stepSnowman(dt float64) {
	s := w.Visits.Snowman
	if s == nil || s.Stage < finished {
		return
	}
	if to := thaw(w.Season); to < s.Whole {
		s.Whole = math.Max(to, s.Whole-dt/25)
	}
	if s.Whole <= 0 {
		w.Visits.Snowman = nil
	}
}

// meltBalls takes away what lies about when they were sent home halfway, and
// reports whether something is left.
func (w *World) meltBalls(dt float64) bool {
	v := &w.Visits
	if !v.hurry || v.Snowman != nil {
		return false
	}
	v.Balls = slices.DeleteFunc(v.Balls, func(b *Ball) bool {
		b.R -= dt
		b.Y += (w.ridgeAt(b.X) + snowmanDepth - b.Y) * min(1, 8*dt) // one may be in the air
		return b.R < 1.2
	})
	return len(v.Balls) > 0
}

// SetSnowman puts back the one that stood here before, as the season left it.
func (w *World) SetSnowman(s *Snowman) {
	w.Visits.Snowman = nil
	if s == nil || !(s.At > 0 && s.At < 1) || !(s.Whole > 0) {
		return
	}
	if whole := min(s.Whole, thaw(w.Season), 1); whole > 0 {
		w.Visits.Snowman = &Snowman{At: s.At, Whole: whole, Stage: finished}
	}
}

// aside moves a place to stand off the snowman.
func (w *World) aside(x float64) float64 {
	if w.Visits.Snowman == nil {
		return x
	}
	if m, _ := w.SnowmanAt(); math.Abs(x-m) < 16 {
		return clamp(m+math.Copysign(18, x-m), 12, float64(w.W)-12)
	}
	return x
}

// buildSnowman: dad rolls the two big balls, the child the head. The snowman
// gets dad's hat.
func (w *World) buildSnowman() {
	v := &w.Visits
	side := 1.0
	if v.rng.Intn(3) == 0 {
		side = -1
	}
	v.from, v.settled = side, false
	at := clamp(w.RootX()+side*100, 24, float64(w.W)-24)
	man := &Snowman{At: at / float64(w.W), Whole: 1}
	dad, kid := w.enter(Dad, w.edge(side), 5), w.enter(Child, w.edge(side)+side*16, 7)
	kid.pace = 14
	ready := 0 // how far they are together
	wait := func(a *actor, n int) {
		a.do(deed{pose: Stand, done: func() bool { return ready >= n }, begin: func() { a.face(at) }})
	}
	next := func(a *actor) { a.do(deed{pose: Stand, begin: func() { ready++; a.face(at) }}) }

	// roll pushes a growing ball until it lies at to.
	roll := func(a *actor, b *Ball, from, to, size float64) {
		dir := math.Copysign(1, to-from)
		stop, pace := to-dir*(6+size), a.pace
		a.walk(Walk, from)
		a.do(deed{pose: Push, to: &stop, begin: func() {
			v.Balls, v.settled, a.pace = append(v.Balls, b), true, 9
		}, during: func(float64) {
			b.R = size - (size-1.5)*clamp((stop-a.X)/(stop-from), 0, 1)
			b.X = a.X + dir*(6+b.R)
			b.Y = w.ridgeAt(b.X) + a.depth
		}})
		a.do(deed{pose: Stand, begin: func() { a.pace = pace }})
	}
	// lift puts it on top of the others.
	lift := func(a *actor, how Pose, b *Ball, high float64) {
		var x, y float64
		a.do(deed{pose: how, secs: 1.1, begin: func() { x, y = b.X, b.Y; a.face(at) }, during: func(float64) {
			b.X = x + (at-x)*smooth(0.3, 1, a.t)
			b.Y = y + (w.ridgeAt(at)+snowmanDepth-high-y)*smooth(0, 0.7, a.t)
		}})
	}
	body, chest, head := &Ball{}, &Ball{}, &Ball{}
	roll(dad, body, at-side*48, at, 5)
	roll(dad, chest, at-side*44, at-side*11, 4)
	lift(dad, Push, chest, 5)
	next(dad)
	roll(kid, head, at+side*46, at+side*12, 3)
	wait(kid, 1)
	lift(kid, Fly, head, 10)
	kid.do(deed{pose: Fly, secs: 1.4, during: func(float64) {}})
	kid.do(deed{pose: Fly, secs: 1.8, begin: func() { v.Balls, v.Snowman, man.Stage = nil, man, 1 }})
	kid.do(deed{pose: Fly, secs: 0.6, begin: func() { man.Stage = 2 }})
	next(kid)

	wait(dad, 2)
	dad.do(deed{pose: Point, secs: 0.8})
	dad.do(deed{pose: Point, secs: 0.6, begin: func() { man.Stage, dad.Bare = finished, true }})
	next(dad)
	dad.be(Stand, 7)

	wait(kid, 3)
	kid.do(deed{pose: Cheer, secs: 3.2, during: func(float64) { kid.off = 3 * math.Abs(math.Sin(kid.t*math.Pi/0.4)) }})
	kid.do(deed{pose: Stand, secs: 2.5, begin: func() { kid.off = 0; kid.face(at) }})
	for _, a := range v.cast {
		for i := range a.deeds {
			a.deeds[i].build = true
		}
		a.walk(Walk, w.edge(side))
	}
}
