package sim

import (
	"math"
	"math/rand/v2"
)

// Storm mode: the wind roars and turns round, rain or snow drives across the
// hill, leaves are torn off and lightning stands over the valley. It takes the
// place of the settings while it lasts and touches none of them.
type Storm struct {
	Power float64 // 0 calm .. 1 raging, eased
	Bolts []Bolt

	next  float64 // seconds to the next gust
	flash float64 // seconds to the next bolt
	turn  float64 // seconds until the wind turns round
	side  float64 // where it blows, -1..1, eased
	sideT float64
	rng   *rand.Rand
}

// Bolt is lightning far away. It goes out slowly instead of flashing.
type Bolt struct {
	X, T float64 // where it leaves the clouds, and its age
	Seed int
}

// BoltLife is how long a bolt can be seen, in seconds.
const BoltLife = 1.5

func (w *World) stepStorm(dt float64) {
	s := &w.Storm
	on := w.P.Storm && !w.NewYear.night // the sky clears for the fireworks
	to := 0.0
	if on {
		to = 1
	}
	if s.rng == nil {
		s.rng = rand.New(rand.NewPCG(uint64(w.W), 4711))
	}
	if on && s.sideT == 0 {
		if s.sideT = math.Copysign(1, w.P.Wind); s.Power < 0.05 {
			s.side = s.sideT
		}
		s.next, s.flash, s.turn = 1.2, 5, 14
		w.Scare(w.RootX(), 0, 1e9)
	}
	if !on {
		s.sideT = 0
	}
	if s.Power = approach(s.Power, to, 1.6, dt); math.Abs(s.Power-to) < 0.002 {
		s.Power = to
	}
	keep := s.Bolts[:0]
	for _, b := range s.Bolts {
		if b.T += dt; b.T < BoltLife {
			keep = append(keep, b)
		}
	}
	s.Bolts = keep
	if !on {
		return
	}
	s.side = approach(s.side, s.sideT, 0.7, dt)
	if s.turn -= dt; s.turn <= 0 {
		s.sideT, s.turn = -s.sideT, 9+12*s.rng.Float64()
		s.next = 0.5 // it comes from there with a blow
	}
	if s.next -= dt; s.next <= 0 {
		s.next = 1.8 + 3.2*s.rng.Float64()
		w.Wind.Gust((0.5 + 0.6*s.rng.Float64()) * s.sideT)
	}
	if s.flash -= dt; s.flash <= 0 && s.Power > 0.8 {
		s.flash = (5 + 9*s.rng.Float64()) / w.soften(0.5)
		x := (0.05 + 0.9*s.rng.Float64()) * float64(w.W)
		if len(s.Bolts) == 0 {
			s.Bolts = append(s.Bolts, Bolt{X: x, Seed: s.rng.IntN(1 << 20)})
		}
	}
}

// stormed is how the storm bends the settings.
func (w *World) stormed(p *Params) {
	k, s := w.Storm.Power, &w.Storm
	to := func(v *float64, want float64) { *v += (want - *v) * k }
	to(&p.Wind, 0.95*s.side)
	to(&p.Lift, 0.25*swing(w.T/2.3, 31))
	to(&p.Gusts, 1)
	to(&p.Shift, 0.12)
	p.Birds *= 1 - k
}
