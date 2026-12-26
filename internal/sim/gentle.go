package sim

import "math"

// Gentle mode is for tired eyes. A detailed crown that moves fast flickers on
// a pixel grid, so everything moves less and slower: at the strongest wind the
// tree sways as it does in a light breeze. No setting is touched.

// feel puts the weather as it is felt, with mood and gentle mode, in place of
// the settings until the returned function is called.
func (w *World) feel() func() {
	user := w.P
	if w.Mood != (MoodMix{}) {
		w.P = w.mooded()
	}
	if w.Storm.Power > 0 {
		w.stormed(&w.P)
	}
	if k := w.gentle; k > 0 {
		p := &w.P
		if size := math.Hypot(p.Wind, p.Lift); size > 0.02 {
			f := 1 + (0.24*math.Tanh(size/0.5)/size-1)*k
			p.Wind, p.Lift = p.Wind*f, p.Lift*f
		}
		p.Gusts *= 1 - 0.65*k
		p.Shift *= 1 - 0.3*k
		p.Dance *= 1 - 0.7*k
	}
	return func() { w.P = user }
}

func (w *World) stepGentle(dt float64) {
	to := 0.0
	if w.P.Gentle {
		to = 1
	}
	if w.gentle = approach(w.gentle, to, 1.2, dt); math.Abs(w.gentle-to) < 0.002 {
		w.gentle = to
	}
	w.Wind.soft = 0.65 * w.gentle
}

// soften is what gentle mode leaves of something, when it takes away the
// given share.
func (w *World) soften(share float64) float64 { return 1 - share*w.gentle }

// dayPace is how many hours pass in a second of a fast year: a day takes
// eighty seconds, or five minutes in gentle mode, because light and dark in
// turns tire the eyes most.
func (w *World) dayPace() float64 { return 24.0 / 80 * w.soften(0.75) }
