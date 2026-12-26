package sim

import (
	"math"
	"math/rand"
	"time"
)

// Extras are small things that come and go by themselves. None touches the
// rest of the scene.
type Extras struct {
	Fireflies bool `json:"fireflies"` // still summer nights
	Seeds     bool `json:"seeds"`     // dandelion seeds on the air, spring and summer days
	Geese     bool `json:"geese"`     // far flocks on the move, autumn and early spring
	Meteors   bool `json:"meteors"`   // clear nights
	Mist      bool `json:"mist"`      // in the valley around sunrise
	Splashes  bool `json:"splashes"`  // where rain lands
	Visitors  bool `json:"visitors"`  // people who come by, see visit.go
	Wonders   bool `json:"wonders"`   // rare events: a wish, aliens, meteor showers, New Year
	Village   bool `json:"village"`   // in the valley, with a train now and then
	Animals   bool `json:"animals"`   // nest, squirrel, owl and fox, see animals.go; small life, see meadow.go
	Swing     bool `json:"swing"`     // on the tree
}

// ExtraNames are the names used in commands, in display order.
var ExtraNames = []string{"fireflies", "seeds", "geese", "meteors", "mist", "splashes", "visitors", "wonders", "village", "animals", "swing"}

// Get returns the switch with a name from ExtraNames, or nil.
func (e *Extras) Get(name string) *bool {
	switch name {
	case "fireflies":
		return &e.Fireflies
	case "seeds":
		return &e.Seeds
	case "geese":
		return &e.Geese
	case "meteors":
		return &e.Meteors
	case "mist":
		return &e.Mist
	case "splashes":
		return &e.Splashes
	case "visitors":
		return &e.Visitors
	case "wonders":
		return &e.Wonders
	case "village":
		return &e.Village
	case "animals":
		return &e.Animals
	case "swing":
		return &e.Swing
	}
	return nil
}

// Wild is the state of the extras.
type Wild struct {
	Fireflies []Firefly
	Seeds     []Seed
	Geese     []Goose
	Meteors   []Meteor
	Splashes  []Splash
	Mist      float64 // 0..1
	MistX     float64 // how far it has drifted

	rng        *rand.Rand // its own, so extras never change what the tree does
	skein      skein
	nextSkein  float64
	nextMeteor float64
}

type Firefly struct {
	X, Y   float64
	id     int64
	clock  float64 // turns over once per blink
	period float64
}

// Light is 2 when it shines, 1 when it fades, 0 when dark.
func (f *Firefly) Light() int {
	switch p := f.clock; {
	case p < 0.03 || p >= 0.21 && p < 0.35:
		return 1
	case p < 0.21:
		return 2
	}
	return 0
}

type Seed struct {
	X, Y   float64
	vx, vy float64
	id     int64
	age    float64
}

// Tilt is -1, 0 or 1: which way the seed hangs under its tuft.
func (s *Seed) Tilt() int { return int(math.Round(1.2 * math.Sin(s.age*1.7+float64(s.id%7)))) }

type Goose struct {
	X, Y float64
	Wing int // 0 up, 1 level, 2 down
}

type skein struct {
	x, y, dir float64
	n         int
	id        int64
}

// Meteor is a streak from its head back towards where it came from.
type Meteor struct {
	X, Y, DX, DY float64 // head, and direction of one pixel of tail
	Tail         int     // 0 when there is none
	age, speed   float64
}

type Splash struct {
	X, Y float64
	Age  float64 // 0..1
}

func (w *World) stepWild(dt float64) {
	e, v := &w.P.Extras, &w.Wild
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(w.Now.UnixNano() ^ 0x5eed))
		v.nextSkein, v.nextMeteor = 4+20*v.rng.Float64(), 4+12*v.rng.Float64()
	}
	area := float64(w.W) / 320
	w.stepFireflies(dt, area, e.Fireflies)
	w.stepSeeds(dt, area, e.Seeds)
	w.stepGeese(dt, e.Geese)
	w.stepMeteors(dt, e.Meteors)

	mist := 0.0
	if e.Mist {
		rise, _ := SunTimes(w.Season)
		mist = smooth(rise-1.2, rise-0.1, w.Hour) * (1 - smooth(rise+0.9, rise+2.4, w.Hour)) *
			clamp(1.15-w.Wind.Speed(), 0, 1) * (0.7 + 0.3*math.Cos((w.Season-2.4)*math.Pi/2))
	}
	if e.Mist { // a dreamy valley keeps some all day
		mist = math.Max(mist, 0.95*w.Mood[3]*clamp(1.15-w.Wind.Speed(), 0, 1))
	}
	v.Mist = approach(v.Mist, mist, 2, dt)
	v.MistX += (1.5 + 9*w.Wind.x) * dt

	keep := v.Splashes[:0]
	for _, s := range v.Splashes {
		if s.Age += dt / 0.16; s.Age < 1 {
			keep = append(keep, s)
		}
	}
	v.Splashes = keep
}

func (w *World) splash(x, y float64) {
	if w.P.Extras.Splashes && len(w.Wild.Splashes) < 200 {
		w.Wild.Splashes = append(w.Wild.Splashes, Splash{X: x, Y: y})
	}
}

func (w *World) stepFireflies(dt, area float64, on bool) {
	v := &w.Wild
	want := 0
	if on && w.Season > 0.8 && w.Season < 2.15 && w.Wet < 0.3 {
		dark := 1 - smooth(0.05, 0.4, w.Daylight())
		want = int(28 * area * dark * clamp(1.3-1.2*w.Wind.Speed(), 0, 1)) // wind keeps them in the grass
	}
	if dream := w.Mood[3]; on && dream > 0.1 && w.Season < 2.9 { // out from dusk to dawn, and many
		dark := 1 - smooth(0.3, 0.95, w.Daylight())
		want = max(want, int(48*area*dark*dream))
	}
	if len(v.Fireflies) < want && v.rng.Float64() < 3*dt {
		x := v.rng.Float64() * float64(w.W)
		v.Fireflies = append(v.Fireflies, Firefly{X: x, Y: w.ridgeAt(x) + v.rng.Float64()*20 - 6, id: v.rng.Int63n(1 << 30),
			clock: 0.4, period: 3.5 + 4*v.rng.Float64()})
	}
	keep := v.Fireflies[:0]
	for i := range v.Fireflies {
		f := v.Fireflies[i]
		f.clock = math.Mod(f.clock+dt/f.period, 1)
		side, up := w.Wind.Flow(f.X)
		side += w.Wind.mouse(f.X, f.Y)
		f.X += (16*(noise(w.T*0.35, f.id)-0.5) + 10*side) * dt
		home := w.ridgeAt(f.X) - 12 + 34*hash01(f.id)
		f.Y += (12*(noise(w.T*0.5, f.id+1)-0.5) + (home-f.Y)*0.25 - 6*up) * dt
		gone := f.X < -4 || f.X > float64(w.W)+4
		if !gone && (i < want || f.Light() > 0) { // leave only while dark
			keep = append(keep, f)
		}
	}
	v.Fireflies = keep
}

func (w *World) stepSeeds(dt, area float64, on bool) {
	v := &w.Wild
	want := 0
	if on && w.Season > 0.35 && w.Season < 2.0 && w.Wet < 0.3 {
		want = int(16 * area * w.Daylight())
	}
	if on && w.Season < 2.9 {
		want = max(want, int(30*area*w.Mood[3]))
	}
	if len(v.Seeds) < want && v.rng.Float64() < 1.4*dt {
		s := Seed{X: v.rng.Float64() * float64(w.W), id: v.rng.Int63n(1 << 30)}
		s.Y = w.ridgeAt(s.X) + 2 + 20*v.rng.Float64() // let go by the grass
		s.vy = -14
		v.Seeds = append(v.Seeds, s)
	}
	keep := v.Seeds[:0]
	for _, s := range v.Seeds {
		s.age += dt
		side, up := w.Wind.Flow(s.X)
		side += w.Wind.mouse(s.X, s.Y)
		// Light enough to follow every eddy, up as easily as sideways.
		vx := 48*side + 14*(noise(w.T*0.4, s.id)-0.5)
		vy := 3.2*w.P.Gravity - 40*up - 26*(noise(s.X/40-w.T*0.35, 31)-0.47) - 9*math.Exp(-s.age/2)
		s.vx, s.vy = approach(s.vx, vx, 0.5, dt), approach(s.vy, vy, 0.6, dt)
		s.X += s.vx * dt
		s.Y += s.vy * dt
		landed := s.age > 3 && s.Y > w.ridgeAt(s.X)+4+22*hash01(s.id)
		if !landed && s.age < 60 && s.X > -6 && s.X < float64(w.W)+6 && s.Y > -6 && s.Y < float64(w.H) {
			keep = append(keep, s)
		}
	}
	v.Seeds = keep
}

func (w *World) stepGeese(dt float64, on bool) {
	v := &w.Wild
	k := &v.skein
	season := w.Season > 2.05 && w.Season < 2.95 || w.Season < 0.4
	if k.n == 0 {
		if v.nextSkein -= dt; on && season && v.nextSkein <= 0 && w.Daylight() > 0.4 && w.Wet < 0.4 {
			*k = skein{x: -10, y: float64(w.H) * (0.10 + 0.22*v.rng.Float64()), dir: 1, n: 5 + v.rng.Intn(8), id: v.rng.Int63n(1 << 30)}
			if w.Season > 1 && v.rng.Intn(4) > 0 || w.Season < 1 && v.rng.Intn(4) == 0 { // south in autumn, back in spring
				k.x, k.dir = float64(w.W)+10, -1
			}
		}
	}
	v.Geese = v.Geese[:0]
	if k.n == 0 {
		return
	}
	k.x += k.dir * (15 + 4*w.Wind.x*k.dir) * dt
	for i := 0; i < k.n; i++ {
		rank := float64((i + 1) / 2)
		side := float64(i%2*2 - 1)
		id := k.id + int64(i)
		g := Goose{X: k.x - k.dir*rank*6.5 + 3*(noise(w.T*0.15, id)-0.5),
			Y: k.y + side*rank*2.6 + 5*(noise(w.T*0.11-rank*0.12, k.id+99)-0.5) + 2.4*(noise(w.T*0.2, id+50)-0.5)}
		// The beat runs back along the line; now and then a bird glides.
		beat := w.T*2.1 - rank*0.35 + hash01(id)*0.5
		g.Wing = 1
		if noise(w.T*0.25, id+7) < 0.72 {
			g.Wing = [4]int{0, 1, 2, 1}[int(beat*4)&3]
		}
		v.Geese = append(v.Geese, g)
	}
	last := k.x - k.dir*float64(k.n/2)*6.5
	if k.dir > 0 && last > float64(w.W)+10 || k.dir < 0 && last < -10 {
		k.n, v.nextSkein = 0, 70+160*v.rng.Float64()
	}
	if !on {
		k.n = 0
	}
}

// showers are the nights with the most meteors, by month and day.
var showers = [...]struct{ month, day int }{
	{4, 22},  // Lyrids
	{8, 12},  // Perseids
	{10, 21}, // Orionids
	{11, 17}, // Leonids
	{12, 14}, // Geminids
}

// showering is how strong a meteor shower is, 0..1.
func (w *World) showering() float64 {
	if w.Visits.shower > 0 {
		return 1
	}
	if !w.P.Extras.Wonders {
		return 0
	}
	for _, s := range showers {
		peak := time.Date(w.Now.Year(), time.Month(s.month), s.day+1, 0, 0, 0, 0, w.Now.Location()) // the midnight after
		switch away := math.Abs(w.Now.Sub(peak).Hours()); {
		case away < 13:
			return 1
		case away < 37:
			return 0.4
		}
	}
	return 0
}

func (w *World) stepMeteors(dt float64, on bool) {
	v := &w.Wild
	r := v.rng
	shower := w.showering()
	W, H := float64(w.W), float64(w.H)
	limit := 1
	if shower > 0 {
		limit = 3
		v.nextMeteor = math.Min(v.nextMeteor, 7/shower)
	}
	v.nextMeteor -= dt
	called := w.Visits.shower > 0
	if (on || called) && v.nextMeteor <= 0 && len(v.Meteors) < limit && w.Daylight() < 0.1 && w.Wet < 0.2 {
		a := 0.35 + 0.5*r.Float64()
		dir := 1.0
		if r.Intn(2) == 0 {
			dir = -1
		}
		m := Meteor{X: W * (0.15 + 0.7*r.Float64()), Y: H * (0.03 + 0.25*r.Float64()), DX: -dir * math.Cos(a), DY: -math.Sin(a), speed: 150 + 90*r.Float64()}
		v.nextMeteor = 25 + 90*r.Float64()
		if shower > 0 { // all from one point in the sky
			fx, fy := m.X-W*0.3, m.Y+H*0.25
			far := math.Hypot(fx, fy)
			m.DX, m.DY = -fx/far, -fy/far
			v.nextMeteor = (0.15 + 7.5*r.Float64()*r.Float64()) / shower // now and then two at once
		}
		v.Meteors = append(v.Meteors, m)
	}
	const life = 0.55
	keep := v.Meteors[:0]
	for _, m := range v.Meteors {
		m.age += dt
		m.X -= m.DX * m.speed * dt
		m.Y -= m.DY * m.speed * dt
		m.Tail = int(18 * math.Sin(math.Pi*math.Min(1, m.age/life)))
		if m.age <= life {
			keep = append(keep, m)
		}
	}
	v.Meteors = keep
}
