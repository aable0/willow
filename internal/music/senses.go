package music

import (
	"math"
	"slices"
)

// Listening happens in two steps. Senses are plain measurements of one moment.
// The ear decides from them, and from what the net hears, who is playing.

// Senses is what is measured in one frame. Levels are relative to Ref.
type Senses struct {
	Low   float64 // level at 40-110 Hz, where a kick and a bass live
	Body  float64 // level at 110-300 Hz
	Tone  float64 // level of the narrow peaks at 260-5000 Hz
	Note  float64 // how much new peaks have risen in this frame
	Pitch float64 // where they are, in octaves above 260 Hz
	Held  float64 // level of what has not moved for over half a second
	Loud  float64 // overall level
	Ref   float64 // the usual loud level

	Rise float64        // how much came up, as the tempo sees it
	Stir float64        // how bright and busy it is; it grows in a build-up
	Seen [nLook]float32 // the frame as the net gets it
}

// scale converts the levels to another Ref.
func (s *Senses) scale(k float64) {
	for _, v := range []*float64{&s.Low, &s.Body, &s.Tone, &s.Note, &s.Held, &s.Loud} {
		*v *= k
	}
}

const (
	binHz    = float64(Rate) / fftSize
	toneFrom = 11  // bins, 260 Hz
	toneTo   = 213 // 5 kHz
	heldLen  = 28  // frames, 0.6 s
)

// senser turns spectra into Senses.
type senser struct {
	peak float64 // recent loudest bin, for the tempo
	prev [fftSize / 2]float64
	ref  float64 // usual loud level; it belongs to the volume knob, not to a song
	past [heldLen][toneTo + 2]float64
	n    int
	tmp  []float64
}

// quantile returns the value below which a share q of xs lies.
func (s *senser) quantile(xs []float64, q float64) float64 {
	s.tmp = append(s.tmp[:0], xs...)
	slices.Sort(s.tmp)
	return s.tmp[int(q*float64(len(s.tmp)-1))]
}

func level(mag []float64, from, to float64) float64 {
	sum := 0.0
	for i := int(math.Ceil(from / binHz)); i <= int(to/binHz); i++ {
		sum += mag[i] * mag[i]
	}
	return math.Sqrt(sum)
}

func (s *senser) sense(mag []float64) Senses {
	loud := level(mag, 40, 11500)
	if loud > s.ref {
		s.ref += (loud - s.ref) * 0.3
	} else {
		s.ref += (loud - s.ref) * frameS / 90
	}
	k := 1 / math.Max(s.ref, 1e-9)
	out := Senses{
		Ref:  s.ref,
		Loud: loud * k,
		Low:  level(mag, 40, 112) * k,
		Body: level(mag, 112, 300) * k,
	}
	last, before := &s.past[(s.n+heldLen-1)%heldLen], &s.past[(s.n+heldLen-2)%heldLen]
	var tone, note, held, where float64
	for i := toneFrom; i < toneTo; i++ {
		m := mag[i]
		if m < mag[i-1] || m <= mag[i+1] {
			continue // only the tops of peaks
		}
		// How far it stands above its surroundings.
		lo, hi := max(i-9, 2), i+9
		around := s.quantile(mag[lo:hi+1], 0.3)
		peak := m - 3*around
		if peak <= 0 {
			continue
		}
		tone += peak * peak
		// Compare with the neighbours too, so a voice that slides is not
		// taken for a new note.
		was := 0.0
		for j := i - 2; j <= i+2; j++ {
			was = math.Max(was, math.Max(last[j], before[j]))
		}
		if rise := peak - 1.3*was; rise > 0 && s.n > 2 {
			note += rise * rise
			where += rise * rise * math.Log2(float64(i)/toneFrom)
		}
		stay := m
		for f := range s.past {
			stay = math.Min(stay, math.Max(s.past[f][i], math.Max(s.past[f][i-1], s.past[f][i+1])))
		}
		held += stay * stay
	}
	if note > 0 {
		out.Pitch = where / note
	}
	out.Tone, out.Note, out.Held = math.Sqrt(tone)*k, math.Sqrt(note)*k, math.Sqrt(held)*k
	copy(s.past[s.n%heldLen][:], mag[:toneTo+2])
	s.n++
	out.Seen = look(mag, s.ref)
	out.Rise, out.Stir = s.stir(mag)
	return out
}

// stir compares a compressed spectrum, relative to the recent peak, with the
// one before.
func (s *senser) stir(mag []float64) (rise, stir float64) {
	top := slices.Max(mag)
	if top > s.peak {
		s.peak = top
	} else {
		s.peak += (top - s.peak) * frameS / 6
	}
	const from, to, low = 2, 11000 * fftSize / Rate, 150 * fftSize / Rate
	var bass, all, sum, high float64
	for i := from; i <= to; i++ {
		v := math.Log1p(200*mag[i]/s.peak) / math.Log1p(200)
		d := math.Max(0, v-s.prev[i])
		s.prev[i] = v
		all += d
		if i <= low {
			bass += d
		}
		sum += v * v
		high += v * v * octave[i]
	}
	all /= to - from + 1
	bright := high / math.Max(sum, 1e-9) / 8
	return 2*bass/(low-from+1) + 2*all, 0.5*bright + 0.5*8*all
}

// octave is the height of each bin above 40 Hz.
var octave = func() (o [fftSize / 2]float64) {
	for i := 1; i < len(o); i++ {
		o[i] = math.Log2(float64(i) * binHz / 40)
	}
	return o
}()
