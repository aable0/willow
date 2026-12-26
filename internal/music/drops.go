package music

import "math"

// drops finds the moments a song has been waiting for: while a kick and a bass
// play, the low end becomes clearly stronger than anything in the last 12 s.
// Drums that come in without a bass are not a drop, to the listener's ear, and
// a bass line going up and down is none either: it was as strong a bar ago.
type drops struct {
	n      int
	latest [nowLen][2]float64 // power of the low end, and how much bass the net hears
	sum    [2]float64         // of the latest
	before [pastLen][2]float64
	bass   float64 // sum of what the net heard from pastLen to gapLen frames ago
	quiet  float64 // seconds since the latest drop
}

const (
	nowLen   = 28 // 0.6 s
	gapLen   = 47 // a second between what is compared
	pastLen  = gapLen + 562
	breakLen = gapLen + 140 // three seconds before that
	jump     = 1.6
)

func (d *drops) find(e *ear, p Parts, s Senses) float64 {
	v := s.Low * s.Ref // as it is, not relative to Ref, which moves
	x := [2]float64{v * v, float64(e.sure[0][3])}
	now := &d.latest[d.n%nowLen]
	for i := range x {
		d.sum[i] = math.Max(0, d.sum[i]+x[i]-now[i])
	}
	*now = x
	low, bass := d.sum[0]/nowLen, d.sum[1]/nowLen

	at := func(back int) *[2]float64 { return &d.before[(d.n-back+pastLen)%pastLen] }
	if d.n >= pastLen {
		d.bass -= at(pastLen)[1]
	}
	if d.n >= gapLen {
		d.bass += at(gapLen)[1]
	}
	most, lately := 0.0, 0.0
	for back := gapLen; back < min(d.n, pastLen); back++ {
		if most = math.Max(most, at(back)[0]); back < breakLen {
			lately = most
		}
	}
	usual := d.bass / float64(max(1, min(d.n, pastLen)-gapLen))
	*at(0) = [2]float64{low, x[1]}
	d.n++
	d.quiet += frameS
	if d.quiet < 10 || d.n < gapLen+300 {
		return 0
	}
	// When a kick the song has had before returns after a break without any low
	// end, that is enough: waiting for the bass would be late.
	if p.KickHit > 0 && e.kicked > 8 && e.gap > 4 && low > 4*lately {
		d.quiet = 0
		return 0.8
	}
	if !e.kickOn || low < jump*most || p.Bass < 0.5 && bass < 1.6*usual {
		return 0
	}
	d.quiet = 0
	return clamp(0.4+math.Log2(low/(most+1e-12))/8, 0, 1)
}
