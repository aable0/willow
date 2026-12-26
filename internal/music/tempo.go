package music

import "math"

const (
	envLen = 400 // frames remembered, about eight seconds
	minLag = 17  // 165 beats a minute
	maxLag = 41  // 69 beats a minute
	// Hits are noticed a little after they happen: half an analysis window plus
	// the hop in which they stand out.
	noticeLag = 0.03 + nAhead*frameS
	// How much a drum adds to the rise the beat is found from.
	kickRise, snareRise, hatRise = 1.0, 0.8, 0.3
	barWeight                    = 0.8
)

// tempo finds the beat from how the sound rises, and predicts it, so motion
// can arrive together with the beat instead of after it.
type tempo struct {
	env    [envLen]float64
	n      int
	mean   float64
	period float64 // frames per beat, 0 if unknown
	count  float64 // beats so far
	conf   float64

	// A song keeps its tempo when the drums pause, so the tracker does too.
	trust float64 // seconds this tempo has been confirmed
	best  float64 // how sure it was at its best, fading over minutes
	lost  float64 // seconds without any clear beat
	home  float64 // the period it has settled on; small drift stays close to it
	rival float64 // another period that keeps turning up
	doubt float64 // seconds it has done so
	known bool    // this song has a kick
	out   bool    // it pauses
	late  bool    // it should have come by now
	since int     // frames since it left or came back
}

const (
	stepS   = 10 * frameS // time between estimates
	holdFor = 60          // seconds to wait for the kick before starting over
)

// kick tells the tracker whether a kick is playing, whether the next one is
// overdue, and how many were heard in this song. The kick sets the tempo; while it pauses the tempo is held.
func (t *tempo) kick(on, late bool, total int) {
	t.since++
	t.late = late
	if on && !t.known && total >= 4 {
		t.known, t.since = true, 0
		t.trust = math.Min(t.trust, 2) // the kick knows better than a melody
	}
	if t.known && on == t.out {
		t.out, t.since = !on, 0
	}
	if t.out && float64(t.since)*frameS > holdFor { // this is the song now
		t.known, t.out, t.trust = false, false, 0
	}
}

func (t *tempo) at(back float64) float64 { // env value some frames ago
	i := math.Floor(back)
	f := back - i
	a := t.env[((t.n-1-int(i))%envLen+envLen)%envLen]
	b := t.env[((t.n-2-int(i))%envLen+envLen)%envLen]
	return a + (b-a)*f
}

func (t *tempo) push(rise float64) {
	t.mean += (rise - t.mean) * frameS / 1.5
	t.env[t.n%envLen] = math.Max(0, rise-t.mean)
	t.n++
	if t.period > 0 {
		t.count += 1 / t.period
	}
	if t.n > 150 && t.n%10 == 0 {
		t.estimate()
	}
}

func (t *tempo) corr(lag, span int) float64 {
	s := 0.0
	for i := 0; i < span; i++ {
		s += t.env[(t.n-1-i+4*envLen)%envLen] * t.env[(t.n-1-i-lag+4*envLen)%envLen]
	}
	return s / float64(span)
}

func (t *tempo) estimate() {
	have := min(t.n, envLen)
	const longest = 4*maxLag + 4
	span := have - longest - 1
	reach := longest
	if span < 60 { // early on, use only short lags
		reach = 2*maxLag + 2
		span = have - reach - 1
	}
	if span < 40 {
		return
	}
	zero := t.corr(0, span) + 1e-12
	var ac [longest + 2]float64
	for l := minLag / 2; l <= reach; l++ {
		ac[l] = t.corr(l, span) / zero
	}
	// Whole bars repeat better than anything else. A syncopated rhythm looks
	// like another tempo from beat to beat, but not from bar to bar.
	whole := func(l int) float64 {
		v := 0.0
		for i := 4*l - 2; i <= 4*l+2 && i < reach; i++ {
			v = math.Max(v, ac[i])
		}
		return v
	}
	near := func(l int) float64 { return math.Max(ac[l], math.Max(ac[l-1], ac[l+1])) }
	best, score := 0, 0.0
	for l := minLag; l <= maxLag; l++ {
		// People feel tempos near two beats a second most strongly.
		oct := math.Log2(float64(l) * frameS / 0.5)
		s := (ac[l] + 0.7*near(min(2*l, reach-1)) + barWeight*whole(l)) * math.Exp(-0.5*oct*oct/0.45)
		if s > score {
			best, score = l, s
		}
	}
	if best == 0 {
		t.fade()
		return
	}
	if t.out || t.known && t.late {
		t.doubt = 0
		return // whatever plays now does not set the tempo: count on
	}
	// A multiple of the lag pins the period down more finely.
	period := peakNear(ac[:], best, 1)
	for _, m := range []int{2, 4} {
		if c := int(math.Round(period * float64(m))); c+3 < reach {
			period = peakNear(ac[:], c, 2) / float64(m)
		}
	}
	sure := clamp((0.5*(ac[best]+near(min(2*best, reach-1)))-0.12)/0.35, 0, 1)
	sure *= smoothstep(0.006, 0.025, math.Sqrt(zero)) // faint ripples are not a beat
	if sure < 0.15 {
		t.fade()
		return
	}
	// Weak evidence never moves a tempo that was once clear: syncopation and
	// voices suggest other tempos all the time, but only faintly.
	t.best *= 1 - stepS/120
	if t.trust > 2 && sure < 0.7*t.best {
		t.lost = 0
		t.conf += (math.Max(sure, 0.4*t.best) - t.conf) * 0.05
		return
	}
	t.lost = 0
	heard := float64(t.since) * frameS // seconds of drums in a row
	switch {
	case t.period == 0:
		t.period, t.home = period, period
	case math.Abs(period-t.period)/t.period < 0.05:
		// The longer a tempo has held, the less one odd moment can bend it.
		k := 0.3 / (1 + t.trust/6)
		if t.trust > 6 && heard < 8 {
			k = 0 // the memory still holds the part without drums
		}
		t.period += (period - t.period) * k
		t.home += (t.period - t.home) * stepS / 6
		t.period = clamp(t.period, t.home*0.985, t.home*1.015)
		most := 3.0 // without a kick little is settled
		if t.known {
			most = 30
		} else if t.best > 0.7 {
			most = 8
		}
		t.trust = math.Min(most, t.trust+stepS)
		t.doubt = math.Max(0, t.doubt-2*stepS)
	default:
		if t.trust > 6 && heard < 6 {
			return // the memory still holds the part without drums
		}
		if !t.known && t.best > 0.6 && related(period/t.period) {
			t.conf *= 0.99 // syncopation; only a kick may settle that
			return
		}
		if math.Abs(period-t.rival) > 0.03*period {
			t.rival, t.doubt = period, 0
		}
		t.doubt += stepS
		need := clamp(1.2+t.trust*0.3, 1.2, 7)
		if related(period / t.period) {
			need *= 2 // the same song counted another way
		}
		if t.doubt < need {
			t.conf *= 0.98
			return
		}
		t.period, t.home, t.doubt, t.trust, t.conf, t.best = period, period, 0, 0, 0, 0
	}
	span = have - 2
	if t.trust > 4 { // line up with the drums only, not with what came before them
		span = min(span, t.since)
		if float64(span) < 3*t.period {
			return
		}
	}
	// Where in the beat are we? Try every offset and see which lines up. In a
	// syncopated song several do, so the present one has an advantage: without
	// it the beat was pulled to and fro.
	bestO, top := 0.0, -1.0
	here, loyal := (t.count-math.Floor(t.count))*t.period, 0.4*t.trust/(t.trust+4)
	if t.conf < 0.1 {
		loyal = 0
	}
	for o := 0.0; o < t.period; o += 0.5 {
		s, w := 0.0, 1.0
		for b := o; b < math.Min(float64(span), 200); b += t.period {
			s += w * math.Sqrt(t.at(b)) // many hits count more than a loud one
			w *= 0.92
		}
		s *= 1 + loyal*math.Cos(2*math.Pi*(o-here)/t.period)
		if s > top {
			bestO, top = o, s
		}
	}
	err := t.count - math.Floor(t.count) - bestO/t.period
	err -= math.Round(err)
	if t.conf < 0.1 {
		t.count -= err
	} else {
		t.count -= err * 0.3
	}
	t.conf += (sure - t.conf) * 0.25
	t.best = math.Max(t.best, t.conf)
}

// related reports whether two periods can belong to one rhythm.
func related(ratio float64) bool {
	for _, r := range []float64{2, 1.5, 4.0 / 3, 5.0 / 4} { // the last from groups of five
		near := 0.04
		if r < 1.3 {
			near = 0.02
		}
		if math.Abs(ratio-r) < near*r || math.Abs(ratio-1/r) < near/r {
			return true
		}
	}
	return false
}

func (t *tempo) fade() {
	if t.out {
		return
	}
	if t.lost += stepS; t.trust > 6 && t.lost < holdFor {
		t.conf = math.Max(t.conf*0.98, math.Min(t.conf, 0.3*t.best))
		return
	}
	if t.conf *= 0.85; t.conf < 0.03 {
		t.period, t.conf, t.trust, t.best = 0, 0, 0, 0
	}
}

// peakNear returns the refined position of the highest point around c.
func peakNear(ac []float64, c, reach int) float64 {
	p := c
	for i := max(1, c-reach); i <= min(len(ac)-2, c+reach); i++ {
		if ac[i] > ac[p] {
			p = i
		}
	}
	a, b, d := ac[p-1], ac[p], ac[p+1]
	if den := a - 2*b + d; den < -1e-9 {
		return float64(p) + clamp(0.5*(a-d)/den, -0.5, 0.5)
	}
	return float64(p)
}
