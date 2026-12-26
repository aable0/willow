package sim

import (
	"math"
	"math/rand"
	"time"
)

// Music is what the music listener reports. Zero value means no music.
type Music struct {
	Active bool
	Parts
	Intensity float64 // 0..1, how much the band is playing
	Pull      float64 // 0..1, a build-up is holding its breath
	Drop      float64 // 0..1, kick and bass came back since last read
	Beat      float64 // beats counted so far; whole numbers fall on the beat
	Period    float64 // seconds per beat, 0 if unknown
	Steady    float64 // 0..1, how sure the beat is
	NoDrums   bool    // no kick right now: sway in half-time
}

// Parts is what the band is doing. The first six say how much each part is
// playing, 0..1; the rest are single hits since the last read.
type Parts struct {
	Kick, Bass, Snare, Hats, Melody, Pads float64
	KickHit, SnareHit, HatHit, NoteHit    float64
}

// sane forces a report into range: one bad number would spread through the
// springs and make the tree vanish for good.
func (m Music) sane() Music {
	for _, v := range []*float64{&m.Intensity, &m.Pull, &m.Drop, &m.Steady,
		&m.Kick, &m.Bass, &m.Snare, &m.Hats, &m.Melody, &m.Pads, &m.KickHit, &m.SnareHit, &m.HatHit, &m.NoteHit} {
		if math.IsNaN(*v) {
			*v = 0
		}
		*v = clamp(*v, 0, 1)
	}
	if !(m.Period > 0.2 && m.Period < 3) || math.IsNaN(m.Beat) || math.IsInf(m.Beat, 0) {
		m.Period = 0
	}
	return m
}

type FallingLeaf struct {
	X, Y, vx, vy float64
	phase, spin  float64
	Tone         int
	Hue          float64
	Shape        int
	Landed       bool
	Season       float64 // when it fell
	floor        float64
	age, life    float64
}

// Frame gives a slowly changing pose number for drawing a tumbling leaf.
func (f *FallingLeaf) Frame() int    { return int(math.Floor(f.phase)) & 3 }
func (f *FallingLeaf) Fade() float64 { return clamp((f.life-f.age)/10, 0, 1) }

type Drop struct {
	X, Y, VX, VY float64
	Depth        float64 // 0 far .. 1 near
	phase        float64
}

type World struct {
	P    Params
	W, H int
	Tree *Tree
	Wind Wind

	Season, Hour float64 // in effect now
	Snow         float64 // snow lying on the ground, 0..1
	Wet          float64 // precipitation strength, 0..1
	Falling      []FallingLeaf
	Drops        []Drop
	Birds        []Bird
	Grass        []Patch
	Wild         Wild
	Train        Train
	Hurry        float64 // leaves and snow keep up with seasons this many times faster; 0 is the usual pace
	Storm        Storm
	Animals      Animals
	Meadow       Meadowlife
	Swing        Swing
	NewYear      NewYear
	Visits       Visits
	Mood         MoodMix
	CloudX       float64
	T            float64
	Now          time.Time

	rng      *rand.Rand
	acc      float64
	nextBird float64
	beat     float64    // follows Music.Beat without jumps
	dance    float64    // strength of the sway on the beat, eased
	groove   float64    // how much the wind turns with the music, eased
	playing  float64    // 1 while music blows the wind, eased
	windSet  [2]float64 // the wind setting last seen
	handled  float64    // 1 when that was just changed, fading
	half     float64    // 1 while the scene sways in half-time, eased
	turn     float64    // the beat on which the kick came in
	kicked   bool       // a kick was playing a moment ago
	snap     float64    // the crown shakes from a snare, fading
	snapTo   float64
	nod      float64   // which way the next snare flicks the twigs
	rings    []ring    // waves in the grass, one for each note
	cycleT   float64   // seconds of the fast year so far
	cycleH   float64   // hours of it
	gentle   float64   // 1 in gentle mode, eased
	ridge    []float64 // Ground at every column
}

const maxFalling = 1400

func NewWorld(w, h int, p Params, seed int64, now time.Time) *World {
	p.Clamp()
	wd := &World{P: p, Now: now, rng: rand.New(rand.NewSource(seed ^ now.UnixNano())), nextBird: 1}
	wd.Tree = NewTree(seed)
	wd.Tree.size = sizeFor(p.Height)
	wd.Wind.x, wd.Wind.y = p.Wind, p.Lift
	wd.windSet = [2]float64{p.Wind, p.Lift}
	wd.Resize(w, h)
	wd.clock(0)
	wd.Snow = snowTarget(wd.Season)
	return wd
}

func (w *World) Resize(width, height int) {
	if w.Visits.Who != "" {
		w.endVisit()
	}
	w.W, w.H = width, height
	w.Wind.scale = float64(width) / 320
	w.ridge = w.ridge[:0]
	for x := 0; x <= width; x++ {
		w.ridge = append(w.ridge, w.Ground(float64(x)))
	}
	w.Tree.place(w.RootX(), w.RootY())
	w.stepGrass(0)
}

func (w *World) RootX() float64 { return math.Round(float64(w.W) * 0.385) }
func (w *World) RootY() float64 { return w.Ground(w.RootX()) + 2 }

// Ground is the ridge line of the hill.
func (w *World) Ground(x float64) float64 {
	d := (x - w.RootX() - 6) / 105
	return float64(w.H)*0.865 - 13*math.Exp(-d*d) + 1.6*math.Sin(x/37+1) + 0.8*math.Sin(x/13)
}

// ridgeAt is Ground, looked up. It is meant for things that move.
func (w *World) ridgeAt(x float64) float64 {
	i := int(x)
	if !(x >= 0) || i+1 >= len(w.ridge) {
		return w.Ground(x)
	}
	return w.ridge[i] + (w.ridge[i+1]-w.ridge[i])*(x-float64(i))
}

// Replant starts a new tree from a sapling.
func (w *World) Replant(seed int64) {
	w.flush()
	w.clearTree()
	w.Tree = NewTree(seed)
	w.Tree.size = sizeFor(w.P.Height)
	w.Tree.Age = 0.02
	w.Tree.place(w.RootX(), w.RootY())
}

// UseTree switches to a known tree, already grown.
func (w *World) UseTree(seed int64) {
	w.flush()
	w.clearTree()
	w.Tree = NewTree(seed)
	w.Tree.SetMature(1, w.P.Height, w.Foliage())
	w.Tree.place(w.RootX(), w.RootY())
}

// Foliage is the share of leaves the season allows.
func (w *World) Foliage() float64 { return foliage(w.Season) }

func foliage(s float64) float64 {
	const last = 0.006 // a few stubborn leaves stay all winter
	switch {
	case s < 0.35:
		return last + (1-last)*smooth(0, 0.35, s)
	case s < 2.45:
		return 1
	}
	return last + (1-last)*(1-smooth(2.45, 3.0, s))
}

func snowTarget(s float64) float64 {
	if s < 0.15 {
		return 0.5 * (1 - s/0.15)
	}
	return smooth(2.95, 3.15, s) * (1 - 0.5*smooth(3.85, 4, s))
}

func (w *World) clock(dt float64) {
	if w.P.Cycle {
		w.cycleT += dt
		w.cycleH = math.Mod(w.cycleH+dt*w.dayPace(), 24)
		w.Season = math.Mod(w.P.Season+w.cycleT/60, 4) // a year in four minutes
		w.Hour = math.Mod(w.P.Time+w.cycleH, 24)
		return
	}
	w.cycleT, w.cycleH = 0, 0
	s, h := w.P.Season, w.P.Time
	if w.P.SeasonAuto {
		s = SeasonOf(w.Now)
	}
	if w.P.TimeAuto {
		h = HourOf(w.Now)
	}
	slow := 0.5
	if w.NewYear.eased > 0 { // night falls for the fireworks, and leaves again
		slow = 2.5
	}
	if w.NewYear.night {
		if h = 0; !w.NewYear.called {
			h = HourOf(w.Now)
		}
	}
	if dt == 0 {
		w.Season, w.Hour = s, h
		return
	}
	// Glide to a new setting instead of jumping, the short way round.
	w.Season = glide(w.Season, s, 4, 0.7, dt)
	w.Hour = glide(w.Hour, h, 24, slow, dt)
}

func glide(v, target, period, tau, dt float64) float64 {
	d := math.Mod(target-v+period*1.5, period) - period/2
	if math.Abs(d) < 1e-4 {
		return math.Mod(target, period)
	}
	return math.Mod(v+d*(1-math.Exp(-dt/tau))+period, period)
}

// Daylight is 0 at night and 1 in the day.
func (w *World) Daylight() float64 { return daylight(w.Season, w.Hour) }

func daylight(season, hour float64) float64 {
	rise, set := SunTimes(season)
	return smooth(rise-0.8, rise+0.8, hour) * (1 - smooth(set-0.8, set+0.8, hour))
}

// heading is the season and hour the world is gliding to after a change of the
// settings.
func (w *World) heading() (season, hour float64) {
	season, hour = w.Season, w.Hour
	if !w.P.Cycle && !w.P.SeasonAuto {
		season = w.P.Season
	}
	if !w.P.Cycle && !w.P.TimeAuto {
		hour = w.P.Time
	}
	if w.NewYear.night {
		hour = 0
	}
	return season, hour
}

func (w *World) growthRate() float64 {
	if w.P.Growth < 0.02 {
		return 0
	}
	return math.Pow(8, 2*w.P.Growth-1) // 1 at the middle of the slider
}

// Step advances the world by real seconds dt.
func (w *World) Step(dt float64, now time.Time, m Music) {
	dt = clamp(dt, 0, 0.1)
	w.Now = now
	w.T += dt
	w.stepGentle(dt)
	w.clock(dt)

	w.stepMood(dt)
	w.stepStorm(dt)
	// A hand on the setting is answered at once: the wind goes where it was
	// put, and only then starts to wander again.
	if set := [2]float64{w.P.Wind, w.P.Lift}; set != w.windSet {
		w.windSet, w.handled = set, 1
	}
	w.handled = approach(w.handled, 0, 2.5, dt)
	defer w.feel()()
	w.blow(dt, m)
	w.stepGrass(dt)

	t := w.Tree
	t.Age = clamp(t.Age+dt*w.growthRate()/170, 0, 1)
	t.size = approach(t.size, sizeFor(w.P.Height), 1.4, dt)

	const h = 1.0 / 120
	w.acc += dt
	for w.acc >= h {
		w.acc -= h
		t.place(w.RootX(), w.RootY())
		t.stepPhysics(w.Wind.At, w.Wind.Up, w.Wind.mouse, w.P.Gravity, h)
	}
	t.place(w.RootX(), w.RootY())

	w.stepLeaves(dt)
	w.stepFalling(dt)
	w.stepWeather(dt)
	w.stepBirds(dt)
	w.stepSwing(dt) // before whoever sits on it
	w.stepWild(dt)
	w.stepVisits(dt)
	w.stepNewYear(dt)
	w.stepTrain(dt)
	w.stepAnimals(dt)
	w.CloudX += (2.2*math.Copysign(1, w.P.Wind) + 16*w.Wind.x*(1+0.8*w.Storm.Power)) * dt
}

// blow turns the settings and the music into wind and sway.
//
// With music there are three plain links: energy makes the wind, the beat makes
// the sway, and treble makes the leaves shimmer. A drop is one great gust.
func (w *World) blow(dt float64, m Music) {
	p := &w.P
	m = m.sane()
	size := math.Min(1, math.Hypot(p.Wind, p.Lift))
	ux, uy := 1.0, 0.0
	if size > 0.02 {
		ux, uy = p.Wind/size, p.Lift/size
	}
	danceTo, grooveTo, playingTo, halfTo, leanTo := 0.0, 0.0, 0.0, 0.0, 0.0
	if p.Music && m.Active {
		playingTo = 1
		size = math.Min(1, (0.04+0.96*m.Intensity*math.Sqrt(m.Intensity))*(1-0.85*m.Pull)*w.windGain()*w.soften(0.65))
		if m.Period > 0 {
			w.beat += dt / m.Period
			err := m.Beat - w.beat
			err -= math.Round(err/2) * 2 // sway takes two beats, so match pairs
			w.beat += err * (1 - math.Exp(-dt/0.25))
			danceTo = p.Dance * m.Steady * (0.35 + 0.65*m.Intensity)
			grooveTo = smooth(0.15, 0.5, m.Steady)
			if m.NoDrums {
				halfTo = 1
			}
		}
		// Every part moves one thing, so the eye can follow the ear.
		w.Wind.Glint(m.Hats * w.soften(0.7))
		leanTo = m.Bass * math.Tanh(6*w.Wind.x) * w.soften(0.4)
		if m.SnareHit > 0 {
			w.flick(m.SnareHit * m.Snare * w.soften(0.9)) // a lone clap may be a mistake
		}
		if m.NoteHit > 0 && len(w.rings) < maxRings {
			w.rings = append(w.rings, ring{amp: m.NoteHit * (1 - 0.45*m.Kick) * w.soften(0.5)})
		}
		if on := m.Kick > 0.5; on != w.kicked {
			if w.kicked = on; on {
				w.turn = math.Round(w.beat)
			}
		}
		// Kick and bass together after a break: the one gust music sends, and
		// only if gusts are wanted.
		if g := math.Min(1, p.Gusts/0.6); m.Drop > 0 && g > 0 {
			w.Wind.Burst(w.RootX(), math.Copysign((0.8+0.5*m.Drop)*g, w.Wind.x))
			w.Scare(w.RootX(), 0, 1e9)
		}
	}
	w.Tree.Lean = approach(w.Tree.Lean, 0.085*leanTo, 0.3, dt)
	w.snapTo = approach(w.snapTo, 0, 0.12, dt)
	w.snap = approach(w.snap, w.snapTo, 0.04, dt)
	w.stepRings(dt)
	w.dance = approach(w.dance, danceTo, 0.6, dt)
	w.half = approach(w.half, halfTo, 0.7, dt)
	w.Tree.Dance = 1.6 * w.dance * (math.Cos(math.Pi*w.beat)*(1-w.half) + math.Cos(math.Pi/2*w.beat)*w.half)

	w.groove = approach(w.groove, grooveTo, 1.5, dt)
	w.playing = approach(w.playing, playingTo, 1, dt)

	// The wind wanders by itself. With music it turns with the bars instead,
	// sixteen beats one way and sixteen back, counted from where the kick came
	// in, because songs change there. When the beat is unknown it only turns
	// slowly.
	sx, sy := swing(w.T/5.5, 21), swing(w.T/4.1, 22)
	if w.playing > 0.01 {
		bar := w.beat - w.turn + 2.7 // arrives with the phrase, not after it
		mx := clamp(2*math.Sin(math.Pi*bar/16), -1, 1)
		my := math.Sin(math.Pi * bar / 8)
		lx, ly := swing(w.T/16, 21), 0.5*swing(w.T/13, 22)
		mx, my = lx+(mx-lx)*w.groove, ly+(my-ly)*w.groove
		sx, sy = sx+(mx-sx)*w.playing, sy+(my-sy)*w.playing
	}
	calm := 1 - 0.7*w.playing // random unevenness gives way to the song
	tx := ux*size*(1-p.Shift) + size*p.Shift*sx
	ty := uy*size*(1-p.Shift) + size*p.Shift*0.8*sy
	calm *= 1 - 0.8*smooth(0.2, 0.7, w.handled)*(1-w.playing)*(1-w.Storm.Power)
	w.Wind.lag = 0.25 + 0.15*w.playing + 1.45*w.gentle*(1-0.6*w.handled)
	w.Wind.step(tx, ty, p.Gusts*calm, size*p.Shift*calm, dt)
}

// flick answers a snare: the leaves shiver for a moment and the twigs, not the
// limbs, are pushed, one way and then the other.
func (w *World) flick(v float64) {
	w.snapTo = math.Max(w.snapTo, v)
	if w.nod = -w.nod; w.nod == 0 {
		w.nod = 1
	}
	for i := range w.Tree.Nodes {
		n := &w.Tree.Nodes[i]
		thin := smooth(0.03, 0.12, n.flex)
		n.om += w.nod * v * 0.16 * thin * n.flex * n.freq
	}
}

// BeatPulse is 1 on the beat and fades until the next.
func (w *World) BeatPulse() float64 {
	if w.dance < 0.01 && w.P.Dance > 0.01 {
		return 0
	}
	f := w.beat - math.Floor(w.beat)
	return math.Exp(-5 * f)
}

func (w *World) stepLeaves(dt float64) {
	t := w.Tree
	fol := w.Foliage()
	drift := 8e-3 * math.Pow(w.P.Leaves, 2.7)
	strip := math.Min(1, w.P.Leaves*4)
	hurry := math.Max(1, w.Hurry)
	grow := w.growthRate() * hurry
	stormy := w.Wind.Speed() > 0.6 // no new leaves in a storm's lulls
	crown := smooth(0.45, 0.85, t.Grown) * 0.7
	// Leaf marks never shrink below a pixel, so small trees need fewer.
	density := clamp(t.Scale*t.Scale*1.5+0.12, 0, 1)
	shake := w.snap

	for _, i := range t.leafy {
		n := &t.Nodes[i]
		a := &n.Air
		a.Wind, a.Up = w.Wind.Flow(n.X)
		a.Wind += mouseOnTree * w.Wind.mouse(n.X, n.Y)
		a.Sin, a.Cos = math.Sincos(n.Bend * 0.7)
		a.Shiver = min(1.25, 1.3*math.Abs(a.Wind)+1.1*shake)
	}
	// Leaves come and go slowly, so each frame looks at every third one and
	// counts three frames' time for it.
	const share = 3
	t.turn = (t.turn + 1) % share
	dt *= share
	lastNode, gale, local := -1, 0.0, 0.0
	for i := t.turn; i < len(t.Leaves); i += share {
		l := &t.Leaves[i]
		n := &t.Nodes[l.Node]
		if l.Node != lastNode {
			lastNode = l.Node
			local = n.Air.Wind
			g := math.Max(0, math.Hypot(n.Air.Wind, n.Air.Up)-0.62) / 0.4
			gale = g * g * 0.30 * strip * (1 - 0.93*w.Storm.Power) // a storm shall not run out of leaves
		}
		before := l.Grow
		allowed := l.Rank < fol && l.Rank < density && n.Size > 0.35
		if l.young {
			allowed = l.Rank < fol && n.Size > 0.35 && l.Rank > crown
		}
		l.wait -= dt
		if allowed && l.Grow < 1 && l.wait <= 0 && !stormy && math.Abs(local) < 0.8 {
			l.Grow = math.Min(1, l.Grow+dt*grow*(0.10+0.12*l.Hue))
		}
		if l.Grow > 0 {
			rate := drift + gale
			if !allowed {
				if l.Rank < fol {
					l.Grow = math.Max(0, l.Grow-dt*0.5) // tree shrank: draw it in
				} else {
					rate += 0.10 * hurry
				}
			}
			if l.Grow > 0.6 && w.rng.Float64() < rate*dt {
				if !l.back {
					w.shed(l)
				}
				l.Grow = 0
				l.wait = (4 + 14*w.rng.Float64()) / math.Max(grow, 0.2)
			}
		}
		if l.Grow != before {
			t.LeafTicks++
		}
	}
}

// LeafClock is the time for leaf shiver. It wraps where every leaf's cycle
// ends, so it stays exact however long the tree has been running.
func (w *World) LeafClock() float64 { return math.Mod(w.T, 128*math.Pi) }

// LeafFrame returns what all leaves share when they are placed.
func (w *World) LeafFrame() (spread, lift float64) {
	return math.Pow(w.Tree.Scale, 0.8), (1 - w.P.Gravity) * 0.6
}

func (w *World) placeLeaf(l *Leaf, clock, spread, lift float64) {
	n := &w.Tree.Nodes[l.Node]
	a := &n.Air
	ox, oy := l.dx*spread, l.dy*spread
	sway := wave(clock*l.slow+l.phase) * 0.35
	fast := wave(clock*l.fast+l.phase*3) * a.Shiver // grows with the wind
	l.X = n.X + ox*a.Cos + oy*a.Sin + sway + fast*0.7 + a.Wind*1.4
	l.Y = n.Y - oy*a.Cos + ox*a.Sin + fast*0.5 - lift - a.Up*1.2
}

// PlaceLeaves works out where every leaf is. Shaders do this themselves, so
// only the CPU painter needs it.
func (w *World) PlaceLeaves() {
	clock := w.LeafClock()
	spread, lift := w.LeafFrame()
	for i := range w.Tree.Leaves {
		if l := &w.Tree.Leaves[i]; l.Grow > 0 {
			w.placeLeaf(l, clock, spread, lift)
		}
	}
}

func (w *World) shed(l *Leaf) {
	spread, lift := w.LeafFrame()
	w.placeLeaf(l, w.LeafClock(), spread, lift)
	if len(w.Falling) >= maxFalling {
		// Drop the oldest landed leaf to make room.
		for i := range w.Falling {
			if w.Falling[i].Landed {
				w.Falling = append(w.Falling[:i], w.Falling[i+1:]...)
				break
			}
		}
		if len(w.Falling) >= maxFalling {
			return
		}
	}
	w.Falling = append(w.Falling, FallingLeaf{X: l.X, Y: l.Y, vx: w.Wind.At(l.X) * 30, vy: 0,
		phase: w.rng.Float64() * 4, spin: 2 + 4*w.rng.Float64(), Tone: 1 + w.rng.Intn(4), Hue: l.Hue, Shape: l.Shape, Season: w.Season,
		floor: math.Pow(w.rng.Float64(), 1.3), life: 60 + 70*w.rng.Float64()})
}

func (w *World) stepFalling(dt float64) {
	g := w.P.Gravity
	keep := w.Falling[:0]
	for _, f := range w.Falling {
		wind, up := w.Wind.Flow(f.X)
		wind += w.Wind.mouse(f.X, f.Y)
		ridge := w.ridgeAt(f.X)
		floorY := ridge + 1 + f.floor*(float64(w.H)-ridge-3)
		if f.Landed {
			f.age += dt * math.Max(1, w.Hurry)
			f.Y = floorY
			lift := math.Max(0, math.Abs(wind)+0.8*math.Max(0, up)-0.45)
			if w.rng.Float64() < lift*lift*2.5*dt || g < -0.15 && w.rng.Float64() < dt*0.5*-g {
				f.Landed = false
				f.vy = -12 - 22*math.Abs(wind)*w.rng.Float64()
				f.vx = wind * 40
			}
		} else {
			f.phase += f.spin * dt * (0.6 + math.Abs(wind))
			flutter := math.Sin(f.phase*1.7) * 13
			f.vx = approach(f.vx, wind*88+flutter, 0.35, dt)
			fall := 17*g + 5*math.Cos(f.phase*3.4)*math.Min(1, math.Abs(g))
			fall -= 20 * math.Abs(wind) * (noise(f.X/26-w.T*0.9, 9) - 0.42)
			fall -= 62 * up
			f.vy = approach(f.vy, fall, 0.4, dt)
			f.X += f.vx * dt
			f.Y += f.vy * dt
			if f.Y >= floorY && f.vy > 0 {
				f.Landed, f.Y = true, floorY
			}
		}
		if f.age < f.life && f.X > -12 && f.X < float64(w.W)+12 && f.Y > -20 {
			keep = append(keep, f)
		}
	}
	w.Falling = keep
}

func (w *World) stepWeather(dt float64) {
	winter := w.Season > 2.9 || w.Season < 0.08
	want := 0.0
	switch w.P.Weather {
	case WeatherWet:
		want = 0.85
	case WeatherAuto:
		// Showers come and go over tens of minutes and follow the clock, so a
		// restart does not change the weather.
		n := noise(float64(w.Now.Unix())/1500, 77)
		cut := 0.74
		if winter {
			cut = 0.42
		}
		want = clamp((n-cut)*3.2, 0, 0.8)
		want = math.Max(want, 0.4*w.Mood[1]) // a drizzle suits it
	}
	want = math.Max(want, w.Storm.Power)
	if w.NewYear.night {
		want = 0 // the sky clears for the fireworks
	}
	storm := w.Storm.Power
	w.Wet = approach(w.Wet, want, 4-2.5*storm, dt)

	snowTo := snowTarget(w.Season)
	w.Snow = approach(w.Snow, snowTo, 3/math.Max(1, w.Hurry), dt)

	area := float64(w.W*w.H) / 64000
	limit := int(area * 130 * w.Wet)
	if winter {
		limit = int(area * 170 * w.Wet)
	}
	limit += int(float64(limit) * 2.4 * storm)
	for tries := 0; len(w.Drops) < limit && tries < 4+int(12*storm); tries++ {
		d := Drop{X: w.rng.Float64()*float64(w.W)*1.6 - float64(w.W)*0.3, Y: -4 - 30*w.rng.Float64(), Depth: w.rng.Float64(), phase: w.rng.Float64() * 6}
		w.Drops = append(w.Drops, d)
	}
	g := w.P.Gravity
	keep := w.Drops[:0]
	for _, d := range w.Drops {
		wind := w.Wind.At(d.X)
		if winter {
			d.phase += dt * 2
			d.VX = wind*(40+45*d.Depth)*(1+1.8*storm) + 5*math.Sin(d.phase)
			d.VY = (11+13*d.Depth)*math.Max(g, 0.1)*(1+storm) - 30*w.Wind.Up(d.X)
		} else {
			d.VX = wind * (110 + 90*storm)
			d.VY = (190 + 90*d.Depth) * clamp(g, 0.25, 1.3)
		}
		d.X += d.VX * dt
		d.Y += d.VY * dt
		ridge := w.ridgeAt(d.X)
		end := ridge + d.Depth*d.Depth*(float64(w.H)-ridge)
		if d.Y < end && d.Y > -60 && d.X > -float64(w.W)*0.4 && d.X < float64(w.W)*1.4 {
			keep = append(keep, d)
		} else if !winter && d.Y >= end && d.Depth > 0.3 {
			w.splash(d.X, end)
		}
	}
	w.Drops = keep

	// Snow sits on branches until the wind shakes it off.
	slow := 25.0
	if w.Wet > 0.2 && winter {
		slow = 8
	}
	off, settle, melt := math.Exp(-dt/0.8), math.Exp(-dt*math.Max(1, w.Hurry)/slow), math.Exp(-dt*math.Max(1, w.Hurry)/3)
	for i := range w.Tree.Nodes {
		n := &w.Tree.Nodes[i]
		switch {
		case math.Abs(n.om) > 0.5:
			n.Snow *= off
		case snowTo < n.Snow:
			n.Snow = snowTo + (n.Snow-snowTo)*melt
		default:
			n.Snow = snowTo + (n.Snow-snowTo)*settle
		}
	}
}

// SettleSnow puts the season's snow on the branches at once, for start-up.
func (w *World) SettleSnow() {
	w.Snow = snowTarget(w.Season)
	for i := range w.Tree.Nodes {
		w.Tree.Nodes[i].Snow = w.Snow
	}
}

// Shake rustles the part of the tree around a point, as a tap would.
func (w *World) Shake(x, y float64) {
	const reach = 15.0
	near := func(px, py float64) float64 {
		d := ((px-x)*(px-x) + (py-y)*(py-y)) / (reach * reach)
		return math.Exp(-d)
	}
	for i := range w.Tree.Nodes {
		n := &w.Tree.Nodes[i]
		f := near(n.X, n.Y)
		n.om += f * 0.12 * n.flex * n.freq * clamp((n.X-x)/8, -1, 1)
		n.Snow *= 1 - 0.8*f
	}
	w.PlaceLeaves()
	left := 5
	for try := 0; try < 400 && left > 0; try++ {
		l := &w.Tree.Leaves[w.rng.Intn(len(w.Tree.Leaves))]
		if l.Grow > 0.6 && w.rng.Float64() < near(l.X, l.Y) {
			w.shed(l)
			l.Grow, l.wait = 0, 5
			w.Tree.LeafTicks++
			left--
		}
	}
	w.Scare(x, y, 25)
}

// Crown is a point in the middle of the foliage.
func (w *World) Crown() (x, y float64) {
	for i := range w.Tree.Nodes {
		x += w.Tree.Nodes[i].X
		y += w.Tree.Nodes[i].Y
	}
	n := float64(len(w.Tree.Nodes))
	return x / n, y / n
}

// Skip accounts for time that passed while nothing was drawn: growth carries
// on, motion does not.
func (w *World) Skip(sec float64, now time.Time) {
	w.Now = now
	w.Tree.Age = clamp(w.Tree.Age+sec*w.growthRate()/170, 0, 1)
	if w.P.Cycle {
		w.cycleT += math.Mod(sec, 240*80)
		w.cycleH = math.Mod(w.cycleH+math.Mod(sec, 240*80)*w.dayPace(), 24)
	}
	w.clock(0)
	w.Tree.LeafTicks++
	fol := w.Foliage()
	if sec > 40 {
		for i := range w.Tree.Leaves {
			l := &w.Tree.Leaves[i]
			if l.Rank >= fol {
				l.Grow = 0
			} else if !l.young && w.growthRate() > 0 {
				l.Grow, l.wait = 1, 0
			}
		}
		w.Tree.size = sizeFor(w.P.Height)
	}
	keep := w.Falling[:0]
	for _, f := range w.Falling {
		if f.age += sec; f.age < f.life && f.Landed {
			keep = append(keep, f)
		}
	}
	w.Falling = keep
	w.Tree.place(w.RootX(), w.RootY())
}
