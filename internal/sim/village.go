package sim

import (
	"math"
	"math/rand"
)

// Train runs through the valley now and then.
type Train struct {
	On    bool
	Left  bool    // which way it goes
	X     float64 // its left end
	Clock float64 // for the steam

	rng  *rand.Rand
	next float64
}

// TrainLength is in pixels.
const TrainLength = 32

func (w *World) stepTrain(dt float64) {
	t := &w.Train
	t.seed(w)
	if !w.P.Extras.Village {
		t.On = false
		return
	}
	if !t.On {
		if t.next -= dt; t.next < 0 && w.Hour > 5.5 && w.Hour < 23.5 {
			w.callTrain()
		}
		return
	}
	t.Clock += dt
	speed := 11.0
	if t.Left {
		speed = -speed
	}
	t.X += speed * dt
	if t.X < -TrainLength-20 || t.X > float64(w.W)+20 {
		t.On, t.next = false, 300+600*t.rng.Float64()
	}
}

func (t *Train) seed(w *World) {
	if t.rng == nil {
		t.rng = rand.New(rand.NewSource(w.Now.UnixNano() ^ 0x7ea1))
		t.next = 60 + 240*t.rng.Float64()
	}
}

func (w *World) callTrain() {
	t := &w.Train
	t.seed(w)
	t.On, t.Left, t.X, t.Clock = true, t.rng.Intn(2) == 0, -TrainLength, 0
	if t.Left {
		t.X = float64(w.W)
	}
}

// WindowLit says whether somebody in the village has the light on. Windows
// light up one after the other at dusk and go out before midnight; a few are
// up early, and one or two never sleep.
func (w *World) WindowLit(i int) bool {
	n := int64(i)
	rise, set := SunTimes(w.Season)
	in := func(from, to float64) bool { // hours, from noon on
		return math.Mod(w.Hour+12, 24) > math.Mod(from+12, 24) && math.Mod(w.Hour+12, 24) < math.Mod(to+12, 24)
	}
	end := 21.6 + 2.2*hash01(n*3+1)
	if w.NewYear.evening {
		end = 25.5 + 2*hash01(n*3+1)
	}
	if hash01(n*3+2) < 0.06 {
		end = rise + 24
	}
	if hash01(n*3+3) < 0.3 && in(rise-1.8*hash01(n*3+1), rise) {
		return true
	}
	return in(set-0.9+1.5*hash01(n*3), end)
}
