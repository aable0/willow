// Package music listens to what the computer is playing and tells which parts
// of the band are heard: kick, bass, snare, hi-hats, melody and pads. How strong
// a song feels follows from who is playing, not from loudness: modern songs are
// mastered so evenly that a verse and a chorus can measure the same.
package music

import (
	"math"
	"math/cmplx"
)

const (
	Rate    = 24000
	fftSize = 1024
	hop     = 512
	frameS  = float64(hop) / Rate
)

// Frame describes the song at one moment.
type Frame struct {
	Heard bool
	Parts
	Intensity float64 // 0..1, how much the band is playing
	Pull      float64 // 0..1, build-up
	Drop      float64 // 0..1, kick and bass hit together in this frame, after a while without
	Beat      float64 // beats so far; whole numbers fall on the beat
	Period    float64 // seconds per beat, 0 if unknown
	Steady    float64 // 0..1, how sure the beat is
	NoDrums   bool    // no kick right now; the beat is only counted on
}

type Analyzer struct {
	buf    []float64
	win    [fftSize]float64
	senser senser
	silent float64

	tune
}

// tune is everything that is forgotten when another song begins.
type tune struct {
	ear                ear
	tempo              tempo
	age                float64
	rises              [nAhead + 1]float64 // the latest rises, newest first
	riseFast, riseSlow float64
	thin               float64 // seconds without kick and bass
	pull, intensity    float64
	drops              drops
}

func NewAnalyzer() *Analyzer {
	a := &Analyzer{}
	for i := range a.win {
		a.win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/fftSize)
	}
	return a
}

// NewSong forgets the song. What stays is the usual loud level: it belongs to
// the volume knob, so a quiet beginning is not taken for a loud one.
func (a *Analyzer) NewSong() { a.tune = tune{} }

// Push adds samples and returns one Frame per hop.
func (a *Analyzer) Push(samples []float32) []Frame {
	for _, s := range samples {
		v := float64(s)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		a.buf = append(a.buf, v)
	}
	var out []Frame
	n := 0
	for len(a.buf)-n >= fftSize {
		out = append(out, a.frame(a.buf[n:n+fftSize]))
		n += hop
	}
	a.buf = append(a.buf[:0], a.buf[n:]...)
	return out
}

func (a *Analyzer) frame(x []float64) Frame {
	var sum float64
	var c [fftSize]complex128
	for i, v := range x {
		sum += v * v
		c[i] = complex(v*a.win[i], 0)
	}
	rms := math.Sqrt(sum / fftSize)
	if rms < 2e-4 {
		a.silent += frameS
		if a.silent > 1.5 && a.age > 0 {
			a.NewSong()
		}
		if a.age == 0 {
			return Frame{}
		}
		// A short gap belongs to the song: the beat goes on through it.
	} else {
		a.silent = 0
	}
	fft(c[:])
	var mag [fftSize / 2]float64
	for i := range mag {
		mag[i] = cmplx.Abs(c[i])
	}
	return a.judge(a.senser.sense(mag[:]))
}

// judge makes up its mind about one frame. It only knows the measurements, so
// a song can be kept as numbers and judged again.
func (a *Analyzer) judge(s Senses) Frame {
	a.age += frameS
	ema(&a.riseFast, s.Stir, 0.8, a.age)
	ema(&a.riseSlow, s.Stir, 5, a.age)
	p := a.ear.hear(s)
	k := &a.ear.kick
	a.tempo.kick(a.ear.kickOn, k.last(a.ear.n) > k.rest(1.3), k.total)
	// The net judges a frame a little later, so the rise waits for it.
	copy(a.rises[1:], a.rises[:nAhead])
	a.rises[0] = s.Rise
	sure := &a.ear.sure[0]
	a.tempo.push(a.rises[nAhead] + kickRise*float64(sure[0]) + snareRise*float64(sure[1]) + hatRise*float64(sure[2]))

	// Who plays decides how strong it feels. The kick counts most: without it
	// notes are a breeze, claps and hats make it a wind, and only a wall of
	// sound does something by loudness alone.
	raw := 0.06 + 0.12*p.Pads + 0.05*p.Melody + 0.10*p.Bass + 0.10*smoothstep(0.6, 0.95, s.Loud)*(1-p.Kick)
	raw += 0.13*p.Snare + 0.12*p.Hats
	raw += p.Kick * (0.36 + 0.10*p.Bass)
	raw *= 0.75 + 0.25*clamp(s.Loud*1.4, 0, 1)
	tau := 0.5
	if raw > a.intensity {
		tau = 0.1
	}
	a.intensity += (clamp(raw, 0, 1) - a.intensity) * (1 - math.Exp(-frameS/tau))

	// Build-up: the low end is gone after a part with drums, yet the rest keeps
	// climbing.
	if !a.ear.kickOn && p.Bass < 0.3 {
		a.thin += frameS
	} else if p.Bass > 0.5 || a.ear.kickOn {
		a.thin = 0
	}
	if a.thin > 1.2 && a.riseFast > a.riseSlow+0.012 && a.ear.kick.total >= 8 {
		a.pull = math.Min(1, a.pull+frameS/2.2)
	} else {
		a.pull = math.Max(0, a.pull-frameS/1.2)
	}

	drop := a.drops.find(&a.ear, p, s)
	if drop > 0 {
		a.pull, a.thin = 0, 0
	}
	f := Frame{Heard: true, Parts: p, Intensity: a.intensity, Pull: a.pull, Steady: a.tempo.conf,
		Drop: drop, NoDrums: a.tempo.period > 0 && !a.ear.kickOn}
	if a.tempo.period > 0 {
		f.Period = a.tempo.period * frameS
		f.Beat = a.tempo.count + noticeLag/f.Period
	}
	return f
}

// ema smooths v towards x. Early on it averages, so it starts from the song
// and not from zero.
func ema(v *float64, x, tau, age float64) {
	*v += (x - *v) * math.Max(1-math.Exp(-frameS/tau), math.Min(1, frameS/age))
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func smoothstep(a, b, x float64) float64 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}
