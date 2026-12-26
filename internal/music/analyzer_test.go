package music

import (
	"math"
	"math/cmplx"
	"testing"
)

type part struct {
	name string
	sec  float64
	gen  func(t, u float64) float64 // t seconds in part, u 0..1 through it
}

// white is repeatable noise in -1..1.
func white(t float64) float64 {
	x := math.Float64bits(t+1) * 0x9E3779B97F4A7C15
	x ^= x >> 29
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 32
	return float64(x>>11)/(1<<52) - 1
}

func beat(t, every float64) float64 { return math.Mod(t, every) }

func kick(t float64) float64 {
	b := beat(t, 0.5)
	return math.Sin(2*math.Pi*(52*b+6*(1-math.Exp(-b*30)))) * math.Exp(-b*9)
}
func hat(t float64) float64 {
	return white(t) * math.Exp(-beat(t, 0.125)*55)
}
func pad(t float64) float64 {
	return 0.5*math.Sin(2*math.Pi*220*t) + 0.35*math.Sin(2*math.Pi*277*t) + 0.3*math.Sin(2*math.Pi*330*t)
}
func saw(t, f float64) float64 { return 2*math.Mod(t*f, 1) - 1 }

func verse(t, u float64) float64     { return 0.8*kick(t) + 0.5*pad(t) }
func breakdown(t, u float64) float64 { return pad(t) }
func build(t, u float64) float64 {
	roll := math.Exp(-beat(t, 0.25-0.17*u) * 30)
	return 0.5*pad(t) + (0.1+0.9*u)*white(t)*(0.35+0.65*roll)
}
func drop(t, u float64) float64 {
	return kick(t) + 0.45*saw(t, 55) + 0.3*saw(t, 220) + 0.25*saw(t, 331) + 0.4*hat(t)
}

// song renders parts that all have the same RMS, so loudness says nothing.
func song(gain float64, parts ...part) ([]float32, map[string][2]float64) {
	var out []float32
	at := map[string][2]float64{}
	for _, p := range parts {
		n := int(p.sec * Rate)
		x := make([]float64, n)
		// Level each half second, like a heavily limited master.
		for i := range x {
			t := float64(i) / Rate
			x[i] = p.gen(t, t/p.sec)
		}
		const block = Rate / 2
		for s := 0; s < n; s += block {
			e := min(s+block, n)
			var sum float64
			for _, v := range x[s:e] {
				sum += v * v
			}
			g := 0.2 * gain / math.Sqrt(sum/float64(e-s))
			for _, v := range x[s:e] {
				out = append(out, float32(v*g))
			}
		}
		end := float64(len(out)) / Rate
		at[p.name] = [2]float64{end - p.sec, end}
	}
	return out, at
}

func analyse(x []float32) []Frame {
	a := NewAnalyzer()
	var fs []Frame
	for i := 0; i < len(x); i += 700 {
		fs = append(fs, a.Push(x[i:min(i+700, len(x))])...)
	}
	return fs
}

func mean(fs []Frame, from, to float64, f func(Frame) float64) float64 {
	var s, n float64
	for i := int(from / frameS); i < int(to/frameS) && i < len(fs); i++ {
		s += f(fs[i])
		n++
	}
	return s / n
}

func club(gain float64) ([]Frame, map[string][2]float64) {
	x, at := song(gain, part{"verse", 16, verse}, part{"break", 10, breakdown}, part{"build", 8, build}, part{"drop", 16, drop}, part{"outro", 12, breakdown})
	return analyse(x), at
}

func TestIntensityFollowsSongNotLoudness(t *testing.T) {
	t.Parallel()
	fs, at := club(1)
	in := func(f Frame) float64 { return f.Intensity }
	brk := mean(fs, at["break"][1]-4, at["break"][1], in)
	drp := mean(fs, at["drop"][0]+3, at["drop"][1], in)
	out := mean(fs, at["outro"][1]-5, at["outro"][1], in)
	t.Logf("break %.2f drop %.2f outro %.2f", brk, drp, out)
	if drp < 0.65 || brk > 0.35 || out > 0.35 {
		t.Errorf("want calm breakdown and strong drop: break %.2f drop %.2f outro %.2f", brk, drp, out)
	}
}

func TestBuildPullsAndDropLands(t *testing.T) {
	t.Parallel()
	fs, at := club(1)
	pull := mean(fs, at["build"][1]-2, at["build"][1]-0.1, func(f Frame) float64 { return f.Pull })
	if pull < 0.5 {
		t.Errorf("pull at the end of the build = %.2f, want > 0.5", pull)
	}
	var drops []float64
	for i, f := range fs {
		if f.Drop > 0 {
			drops = append(drops, float64(i)*frameS)
		}
	}
	t.Logf("pull %.2f, drops at %.2f, real drop %.2f", pull, drops, at["drop"][0])
	if len(drops) != 1 || math.Abs(drops[0]-at["drop"][0]) > 0.6 {
		t.Errorf("drops at %.2f, want one near %.2f", drops, at["drop"][0])
	}
}

func TestKicksAreCounted(t *testing.T) {
	t.Parallel()
	x, _ := song(1, part{"verse", 20, verse})
	n := 0
	for i, f := range analyse(x) {
		if float64(i)*frameS > 4 && f.KickHit > 0 {
			n++
		}
	}
	if n < 28 || n > 36 { // two a second for 16 seconds
		t.Errorf("found %d kicks, want about 32", n)
	}
}

func TestVolumeDoesNotMatter(t *testing.T) {
	t.Parallel()
	loud, at := club(1)
	quiet, _ := club(0.06)
	in := func(f Frame) float64 { return f.Intensity }
	a := mean(loud, at["drop"][0]+3, at["drop"][1], in)
	b := mean(quiet, at["drop"][0]+3, at["drop"][1], in)
	if math.Abs(a-b) > 0.12 {
		t.Errorf("loud %.2f, quiet %.2f", a, b)
	}
}

func TestSilenceIsNotHeard(t *testing.T) {
	t.Parallel()
	fs := analyse(make([]float32, Rate*3))
	for _, f := range fs {
		if f.Heard {
			t.Fatal("silence reported as music")
		}
	}
}

func TestFFT(t *testing.T) {
	t.Parallel()
	x := make([]complex128, 64)
	for i := range x {
		x[i] = complex(math.Cos(2*math.Pi*5*float64(i)/64), 0)
	}
	fft(x)
	for i := range x {
		want := 0.0
		if i == 5 || i == 59 {
			want = 32
		}
		if math.Abs(cmplx.Abs(x[i])-want) > 1e-9 {
			t.Fatalf("bin %d = %v, want %v", i, cmplx.Abs(x[i]), want)
		}
	}
}

// Beats must be predicted, not chased: whole beat counts must fall on the kicks.
func TestBeatLandsOnTheKick(t *testing.T) {
	t.Parallel()
	for _, bpm := range []float64{84, 97, 120, 128, 150} {
		every := 60 / bpm
		gen := func(t, u float64) float64 {
			b := math.Mod(t, every)
			k := math.Sin(2*math.Pi*(52*b+6*(1-math.Exp(-b*30)))) * math.Exp(-b*9)
			h := white(t) * math.Exp(-math.Mod(t, every/2)*60)
			return k + 0.2*h + 0.35*pad(t)
		}
		x, _ := song(1, part{"x", 16, gen})
		fs := analyse(x)
		worst, n, sure := 0.0, 0, 0.0
		for i, f := range fs {
			at := float64(i)*frameS + float64(fftSize)/Rate // when this frame is known
			if at < 9 || f.Period == 0 {
				continue
			}
			off := f.Beat - at/every
			off -= math.Round(off)
			worst = math.Max(worst, math.Abs(off*every))
			sure += f.Steady
			n++
		}
		if n == 0 {
			t.Errorf("%v bpm: no beat found", bpm)
			continue
		}
		last := fs[len(fs)-1]
		t.Logf("%v bpm: heard %.1f, worst error %.0f ms, steady %.2f", bpm, 60/last.Period, worst*1000, sure/float64(n))
		if math.Abs(60/last.Period-bpm) > bpm*0.02 || worst > 0.05 || sure/float64(n) < 0.5 {
			t.Errorf("%v bpm not followed", bpm)
		}
	}
}

func TestNoBeatInAPad(t *testing.T) {
	t.Parallel()
	x, _ := song(1, part{"x", 14, breakdown})
	fs := analyse(x)
	if s := mean(fs, 6, 14, func(f Frame) float64 { return f.Steady }); s > 0.25 {
		t.Errorf("sure of a beat (%.2f) in a held chord", s)
	}
}
