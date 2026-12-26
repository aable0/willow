package art

import (
	"github.com/aable0/willow/internal/sim"
	"math"
	"math/rand"
	"slices"
	"sort"
	"strings"
	"time"
)

// blade is one curved blade of grass. Neighbours share a phase, so tufts move
// together.
type blade struct {
	x, y   int
	h      int
	tone   int
	splay  float64 // built-in lean, for tufts that fan out
	phase  float64
	flower int     // 0 none, 1 white, 2 yellow
	rank   float64 // grows from this density on, or this many flowers
}

type cloud struct {
	x, y float64
	w, h int
	mask []uint8 // 0 none, 1..3 tone
	far  float64
}

// Renderer keeps what does not change between frames.
type Renderer struct {
	C        *Canvas
	bg       []Color
	bands    []uint8 // which sky colour each pixel of bg has
	hillPix  []Color // distant hills, 0 where the sky shows
	hillTop  int
	key      paletteKey
	seed     int64
	pal      Palette
	ready    bool
	blades   []blade
	clouds   []cloud
	stars    [][3]int
	depthMap []int16 // hill tone 0..3, -1 above the ridge
	ridge    []int
	soil     []int      // lowest row where wood shows
	grain    [][3]uint8 // fixed randomness per hill pixel
	treeMask []uint8
	leafMask []bool
	turf     sim.Turf // what the grass was made for
	tallest  int      // blade
	laid     int      // counts layouts
	rails    []int    // row of the railway, by column; see village.go
	houses   []bool   // pixels of houses in front of the train
	room     bool     // for a village
	site     int      // where it ends on the right
	chimneys []spot
	gpu      *Frame // set while preparing a frame for the shaders
	order    int32
	clouded  []float64
	frame    *Frame
	leafTree *sim.Tree
	built    int // counts palettes, so also skies
	lastFX   float64
	hadFX    bool
}

func NewRenderer(w, h int) *Renderer {
	r := &Renderer{C: NewCanvas(w, h), bg: make([]Color, w*h), hillPix: make([]Color, w*h), treeMask: make([]uint8, w*h), leafMask: make([]bool, w*h)}
	rng := rand.New(rand.NewSource(11))
	for i := 0; i < w*h/900; i++ {
		y := int(math.Pow(rng.Float64(), 1.4) * float64(h) * 0.66)
		r.stars = append(r.stars, [3]int{rng.Intn(w), y, rng.Intn(100)})
	}
	for i := 0; i < 5; i++ {
		far := float64(i%3) / 2
		cw := 34 + rng.Intn(46)
		r.clouds = append(r.clouds, newCloud(rng, cw-int(far*12), float64(i)*float64(w+120)/5+rng.Float64()*30, float64(h)*(0.12+0.40*rng.Float64()), far))
	}
	return r
}

func newCloud(rng *rand.Rand, w int, x, y, far float64) cloud {
	h := w/4 + 3
	c := cloud{x: x, y: y, w: w, h: h, mask: make([]uint8, w*h), far: far}
	type puff struct{ x, y, r float64 }
	var ps []puff
	for i := 0; i < 7; i++ {
		u := (float64(i) + 0.5) / 7
		top := math.Sin(u*math.Pi) * float64(h) * (0.45 + 0.4*rng.Float64())
		rad := 2.5 + top*0.55
		ps = append(ps, puff{u*float64(w-8) + 4, float64(h) - 1 - rad*0.7, rad})
	}
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			best := -9.0
			for _, p := range ps {
				dx, dy := (float64(i)-p.x)/1.35, float64(j)-p.y
				d := math.Hypot(dx, dy)
				if d <= p.r {
					best = math.Max(best, (-dx*0.5-dy)/p.r)
				}
			}
			if best > -9 && j < h-1 {
				t := uint8(2)
				if best > 0.35 {
					t = 1
				} else if best < -0.25 || j > h-4 {
					t = 3
				}
				c.mask[j*w+i] = t
			}
		}
	}
	return c
}

// layout fixes the hill shape to the world's ground line.
func (r *Renderer) layout(w *sim.World) {
	W, H := r.C.W, r.C.H
	r.ridge = make([]int, W)
	r.depthMap = make([]int16, W*H)
	r.soil = make([]int, W)
	r.grain = make([][3]uint8, W*H)
	usual := make([]int, W*H) // the ground with the usual patches
	for x := 0; x < W; x++ {
		g := round(w.Ground(float64(x)))
		r.ridge[x] = g
		r.soil[x] = g + 2 + int(hash2(x, 3)*2)
		for y := 0; y < H; y++ {
			i := y*W + x
			if y < g {
				r.depthMap[i] = -1
				continue
			}
			d := float64(y-g) / 34 * 3
			// Broken bands: neighbouring pixels in short runs share a threshold.
			t := shade(d, meadow(x, y-g), r.turf.Patches)
			if y == g {
				t = 0
			}
			r.depthMap[i] = int16(t)
			if usual[i] = shade(d, meadow(x, y-g), 0.5); y == g {
				usual[i] = 0
			}
			r.grain[i] = [3]uint8{uint8(hash2(x/2, y) * 255), uint8(clamp(1.5*meadow(x*2+400, (y-g)*3+200)-0.25, 0, 1) * 255), uint8(hash2(x/3+17, y) * 255)}
		}
	}
	r.lines()
	rng := rand.New(rand.NewSource(5))
	r.blades = r.blades[:0]
	// A ragged fringe along the ridge, taller in some places than others.
	for x := 0; x < W; x++ {
		tall := 3 + 2.6*math.Max(0, math.Sin(float64(x)/17)+0.6*math.Sin(float64(x)/6.3))
		h := 1 + int(tall*(0.5+0.8*rng.Float64()))
		r.blades = append(r.blades, blade{x: x, y: r.ridge[x], h: h, tone: rng.Intn(2), splay: rng.Float64() - 0.5, phase: float64(x)/9 + rng.Float64()})
	}
	// A second row behind the fringe.
	for x := 0; x < W; x += 1 + rng.Intn(2) {
		r.blades = append(r.blades, blade{x: x, y: r.ridge[x] + 1, h: 2 + rng.Intn(4), tone: 1, splay: rng.Float64() - 0.5, phase: float64(x) / 9, rank: 0.5 * hash2(x/3, 71)})
	}
	low := float64(H - slices.Min(r.ridge))
	at := func(m func(i int) int, x, y int) int { // how dark, 1 to 3
		x = min(max(x, 0), W-1)
		return max(1, m(min(max(y, r.ridge[x]), H-1)*W+x))
	}
	ground := func(x, y int) int { return at(func(i int) int { return int(r.depthMap[i]) }, x, y) }
	// Where a lighter patch begins, its grass stands before the darker one
	// behind it. The usual patches decide how many random numbers this takes,
	// so that all other tufts stay where they are when the patches change.
	var chance []float64
	for x := 0; x < W; x++ {
		for y := r.ridge[x] + 3; y < H; y++ {
			if at(func(i int) int { return usual[i] }, x, y) < at(func(i int) int { return usual[i] }, x, y-1) {
				chance = append(chance, rng.Float64())
			}
		}
	}
	for x, n := 0, 0; x < W; x++ {
		for y := r.ridge[x] + 3; y < H; y++ {
			if g := ground(x, y); g < ground(x, y-1) {
				size := 2.5 + 5*float64(y-r.ridge[x])/low
				u := math.Sin(float64(x)/2.3 + float64(y)) // in little bunches
				luck := hash2(x, y+300)
				if n < len(chance) {
					luck = chance[n]
				}
				n++
				r.blades = append(r.blades, blade{x: x, y: y + 1, h: max(1, round(size*(0.75+0.35*u)*(0.8+0.4*luck))),
					tone: g - 1, splay: u * 1.2, phase: float64(x) / 9, rank: 0.5 * hash2(x/4, y/3+90)})
			}
		}
	}
	// Everything else grows twice: once for the usual density, and once more
	// between that for a denser one.
	for pass, rng := range []*rand.Rand{rng, rand.New(rand.NewSource(6))} {
		rank := func(x, y int) float64 { return 0.5*float64(pass) + 0.5*hash2(x+17, y+400) }
		// Single tufts, never close together, so that the ground stays calm.
		for row := 7.0; row < low; {
			depth := clamp(row/low, 0, 1)
			gap := 9 + 6*depth
			for fx := rng.Float64() * gap; fx < float64(W); fx += gap * (0.7 + 0.6*rng.Float64()) {
				x := int(fx)
				y := r.ridge[x] + round(row+(rng.Float64()-0.5)*5)
				r.tuft(rng, x, y, 2+3*depth+2*rng.Float64()*depth, 3+int(3*depth), ground(x, y)-1, rank(x, y))
			}
			row += 3.5 + 3*depth
		}
		// Tall grass right at the front, thick in some places and thin in others.
		for x := -4; x < W+4; x += 3 + rng.Intn(4) {
			thick := softNoise(float64(x)/23 + 60)
			if rng.Float64() > 0.25+thick {
				continue
			}
			y := H + 1 + rng.Intn(4)
			r.tuft(rng, x, y, 5+7*thick+2*rng.Float64(), 3+rng.Intn(3), ground(x, H-1)-1-rng.Intn(2)*rng.Intn(2), rank(x, y))
		}
		// Flowers keep together in small groups.
		for n := range W / 40 * (1 + 2*pass) {
			x0, d0, kind := rng.Intn(W), 5+rng.Float64()*(low-6), 1+rng.Intn(2)
			from := 0.5*float64(pass) + 0.5*(float64(n)+0.5)/float64(W/40*(1+2*pass))
			for range 3 + rng.Intn(4) {
				x := min(max(x0+rng.Intn(19)-9, 0), W-1)
				y := r.ridge[x] + max(3, int(d0)+rng.Intn(7)-3)
				r.blades = append(r.blades, blade{x: x, y: y, h: 3 + rng.Intn(3) + int(d0/14), tone: 1, splay: rng.Float64() - 0.5, phase: float64(x) / 9, flower: kind, rank: from})
			}
		}
	}
	r.blades = slices.DeleteFunc(r.blades, func(b blade) bool {
		if b.flower > 0 {
			return b.rank >= r.turf.Flowers
		}
		return b.rank > 0 && b.rank >= r.turf.Density
	})
	tall := turfHeight(r.turf)
	r.tallest = 1
	for i := range r.blades {
		b := &r.blades[i]
		b.h, b.splay = min(max(1, round(float64(b.h)*tall)), 24), b.splay*tall
		r.tallest = max(r.tallest, b.h)
	}
	sort.SliceStable(r.blades, func(a, b int) bool { return r.blades[a].y < r.blades[b].y })
}

// tuft lets n blades grow from one place, long in the middle and bent outwards
// at the sides.
func (r *Renderer) tuft(rng *rand.Rand, x, y int, size float64, n, tone int, rank float64) {
	phase := float64(x)/9 + rng.Float64()*0.4
	for k := range n {
		u := (float64(k)+0.5)/float64(n)*2 - 1
		r.blades = append(r.blades, blade{x: x + round(u*float64(n)*0.55), y: y, h: max(1, round(size*(1.1-0.5*u*u)*(0.8+0.4*rng.Float64()))),
			tone: min(max(tone, 0), 2), splay: u * (0.5 + size*0.24), phase: phase, rank: rank})
	}
}

// turfMotion is how much the grass follows the wind, 1 as usual, and how much
// of the shine and of standing up is left; those never grow. Tall grass is
// heavy and slow, or its tips would flash.
func turfMotion(w *sim.World) (move, still float64) {
	move = 2 * w.P.Turf.Motion
	still = min(move, 1)
	if move > 1 {
		move = 1 + 0.6*(move-1)
	}
	return move * math.Pow(min(1, 1/turfHeight(w.P.Turf)), 0.8), still
}

// turfHeight is how tall the grass is, 1 as usual.
func turfHeight(t sim.Turf) float64 { return 0.4 + 1.2*t.Height }

// shade is the tone of the ground, 1 light to 3 dark: d is 0 at the ridge, more
// below; strength 0.5 gives the usual patches.
func shade(d, light, strength float64) int {
	strength *= 2
	if strength > 1 {
		strength = 2*strength - 1
	}
	return int(clamp(d*0.35+3.05-2.9*(0.5+(light-0.5)*strength), 1, 3))
}

// meadow says how light the grass is at a place: soft patches, wide and flat
// because the hill is seen from low down.
func meadow(x, depth int) float64 {
	at := func(u, v float64, salt int) float64 {
		iu, iv := math.Floor(u), math.Floor(v)
		fu, fv := smooth(0, 1, u-iu), smooth(0, 1, v-iv)
		h := func(a, b float64) float64 { return hash2(int(iu+a)+salt, int(iv+b)*3+salt) }
		return (h(0, 0)*(1-fu)+h(1, 0)*fu)*(1-fv) + (h(0, 1)*(1-fu)+h(1, 1)*fu)*fv
	}
	return 0.65*at(float64(x)/26, float64(depth)/9, 900) + 0.35*at(float64(x)/10, float64(depth)/4, 1700)
}

// Draw paints the world. Call it from one goroutine.
func (r *Renderer) Draw(w *sim.World) *Canvas {
	r.refresh(w)
	c := r.C
	r.behind(w)
	r.hill(w)
	r.wildBehind(w)
	r.fallen(w, true)
	r.tree(w)
	r.leaves(w)
	r.closeCrown()
	r.grassBlades(w)
	r.inFront(w)
	return c
}

// behind draws the sky and the distant hills.
func (r *Renderer) behind(w *sim.World) {
	c := r.C
	copy(c.Pix, r.bg)
	r.skyObjects(w)
	for i := r.hillTop * c.W; i < len(c.Pix); i++ {
		if v := r.hillPix[i]; v != 0 {
			c.Pix[i] = v
		}
	}
}

// inFront draws what passes before the tree.
func (r *Renderer) inFront(w *sim.World) {
	r.visitors(w)
	r.wildInFront(w)
	r.birds(w)
	r.fallen(w, false)
	r.precipitation(w)
}

// refresh rebuilds what only changes with the season, the hour or the weather.
func (r *Renderer) refresh(w *sim.World) {
	want := w.P.Turf
	want.Motion = 0 // needs no new grass
	if r.depthMap == nil || r.turf != want {
		r.turf = want
		r.laid++
		r.layout(w)
	}
	if k := keyFor(w); !r.ready || k != r.key || r.seed != w.Tree.Seed {
		r.pal = buildPalette(w)
		r.built++
		r.key, r.ready, r.seed = k, true, w.Tree.Seed
		r.background(w)
		r.hills(w)
	}
}

func (r *Renderer) background(w *sim.World) {
	if len(r.bands) != len(r.bg) {
		r.bands = skyBands(r.C.W, r.C.H)
	}
	sky := r.pal.Sky
	for i, b := range r.bands {
		r.bg[i] = sky[b]
	}
}

// skyBands says which of the five sky colours each pixel has. Only the colours
// change with the hour.
func skyBands(W, H int) []uint8 {
	bands := make([]uint8, W*H)
	horizon := float64(H) * 0.80
	for y := 0; y < H; y++ {
		v := float64(y) / horizon
		for x := 0; x < W; x++ {
			// A narrow, slightly wavy dithered seam between flat bands.
			for k, c := range [4]float64{0.24, 0.47, 0.67, 0.84} {
				d := (v - c - 0.012*math.Sin(float64(x)/47+float64(k)*2)) / 0.02
				if d >= 1 || d > -1 && (d+1)/2 > dither(x, y) {
					bands[y*W+x] = uint8(k + 1)
				}
			}
		}
	}
	return bands
}

func moonPhase(t time.Time) float64 {
	const synodic = 29.530588
	ref := time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)
	return math.Mod(t.Sub(ref).Hours()/24, synodic) / synodic // 0 new, 0.5 full
}

// skyLayout reports every number that places something in the sky: which stars
// show and shine, where sun, moon and clouds are.
func (r *Renderer) skyLayout(w *sim.World, add func(int)) {
	if r.pal.Night > 0.35 {
		for i, s := range r.stars {
			if shows, tw := r.star(w, s); shows {
				add(i)
				if s[2]%3 == 0 && tw < -0.55 {
					add(-1) // dimmed
				}
				if s[2]%19 == 0 && tw > -0.2 {
					add(-2) // with rays
				}
			}
		}
	}
	if x, y, ok := r.sun(w); ok {
		add(-1)
		add(x)
		add(y)
	}
	if x, y, ok := r.moon(w); ok {
		add(-2)
		add(x)
		add(y)
		add(int(math.Float64bits(math.Floor(moonPhase(w.Now) * 2000))))
	}
	for i := range r.clouds {
		if x, y, ok := r.cloudAt(w, i); ok {
			add(i)
			add(x<<10 ^ y)
		}
	}
}

func (r *Renderer) star(w *sim.World, s [3]int) (shows bool, twinkle float64) {
	if float64(s[2])/100 > (r.pal.Night-0.35)*1.7*(1-w.Wet) {
		return false, 0
	}
	return true, math.Sin(w.T*(0.6+float64(s[2]%7)*0.17) + float64(s[2]))
}

func (r *Renderer) arc(u float64) (int, int) {
	x := float64(r.C.W) * (0.10 + 0.80*u)
	y := float64(r.C.H)*0.80 - math.Sin(u*math.Pi)*float64(r.C.H)*0.62
	return round(x), round(y)
}

func (r *Renderer) sun(w *sim.World) (x, y int, ok bool) {
	rise, set := sim.SunTimes(w.Season)
	u := (w.Hour - rise) / (set - rise)
	x, y = r.arc(u)
	return x, y, u > -0.05 && u < 1.05 && w.Wet < 0.5
}

func (r *Renderer) moon(w *sim.World) (x, y int, ok bool) {
	rise, set := sim.SunTimes(w.Season)
	nh := w.Hour
	if nh < 12 {
		nh += 24
	}
	u := (nh - set) / (24 - (set - rise))
	x, y = r.arc(u)
	return x, y, u > -0.03 && u < 1.03 && w.Wet < 0.7
}

func (r *Renderer) cloudAt(w *sim.World, i int) (x, y int, ok bool) {
	cl := &r.clouds[i]
	if w.Wet < 0.15 && i%2 == 1 && r.pal.Night < 0.5 && w.Season > 1 && w.Season < 2 {
		return 0, 0, false // summer skies are emptier
	}
	span := float64(r.C.W + 120)
	fx := math.Mod(cl.x+w.CloudX*(1-0.5*cl.far), span)
	if fx < 0 {
		fx += span
	}
	return round(fx) - 90, round(cl.y), true
}

func (r *Renderer) skyObjects(w *sim.World) {
	c, p := r.C, &r.pal
	if p.Night > 0.35 {
		for _, s := range r.stars {
			shows, tw := r.star(w, s)
			if !shows {
				continue
			}
			col := p.Star
			if s[2]%3 != 0 || tw < -0.55 {
				col = mix(p.Sky[1], p.Star, 0.45)
			}
			c.Set(s[0], s[1], col)
			if s[2]%19 == 0 && tw > -0.2 {
				dim := mix(p.Sky[1], p.Star, 0.35)
				c.Set(s[0]-1, s[1], dim)
				c.Set(s[0]+1, s[1], dim)
				c.Set(s[0], s[1]-1, dim)
				c.Set(s[0], s[1]+1, dim)
			}
		}
	}
	if x, y, ok := r.sun(w); ok {
		disc(c, x, y, 7, func(dx, dy int) (Color, bool) { return p.Sun, true })
	}
	if x, y, ok := r.moon(w); ok {
		ph := math.Floor(moonPhase(w.Now)*2000) / 2000
		dark := mix(p.Sky[1], p.Moon, 0.16)
		spot := mix(p.Moon, p.Sky[2], 0.28)
		disc(c, x, y, 7, func(dx, dy int) (Color, bool) {
			half := math.Sqrt(math.Max(0, 7.4*7.4-float64(dy*dy)))
			edge := math.Cos(ph*2*math.Pi) * half
			lit := float64(dx) > edge
			if ph > 0.5 {
				lit = float64(dx) < -edge
			}
			if !lit {
				return dark, true
			}
			switch [2]int{dx, dy} {
			case [2]int{-2, -2}, [2]int{-1, -2}, [2]int{-2, -1}, [2]int{-1, -1}, [2]int{2, 1}, [2]int{3, 1}, [2]int{2, 2}, [2]int{-3, 3}, [2]int{1, -4}:
				return spot, true
			}
			return p.Moon, true
		})
	}
	for i := range r.clouds {
		cl := &r.clouds[i]
		x0, y0, ok := r.cloudAt(w, i)
		if !ok {
			continue
		}
		for j := 0; j < cl.h; j++ {
			for k := 0; k < cl.w; k++ {
				if t := cl.mask[j*cl.w+k]; t > 0 {
					col := p.Cloud[t-1]
					if cl.far > 0.7 {
						col = p.Cloud[min(int(t), 2)]
					}
					c.Set(x0+k, y0+j, col)
				}
			}
		}
	}
}

func disc(c *Canvas, x, y, r int, f func(dx, dy int) (Color, bool)) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if float64(dx*dx+dy*dy) <= (float64(r)+0.3)*(float64(r)+0.3) {
				if col, ok := f(dx, dy); ok {
					c.Set(x+dx, y+dy, col)
				}
			}
		}
	}
}

func farRidge(x, h float64) float64 {
	return h*0.735 - 9*math.Sin(x/71+0.6) - 5*math.Sin(x/29+2) - 1.5*math.Sin(x/9)
}

func nearRidge(x, h float64) float64 {
	return h*0.80 - 6*math.Sin(x/53+3.6) - 3*math.Sin(x/23)
}

func (r *Renderer) hills(w *sim.World) {
	c, p := r.C, &r.pal
	H := float64(c.H)
	farLit := mix(p.Far, p.Sky[4], 0.35)
	snowy := w.Snow
	clear(r.hillPix)
	r.hillTop = c.H
	for x := 0; x < c.W; x++ {
		fx := float64(x)
		y0 := round(farRidge(fx, H))
		lit := farRidge(fx+3, H) < farRidge(fx, H)
		for y := max(y0, 0); y < r.ridge[x]; y++ {
			col := p.Far
			if y < y0+2 && lit {
				col = farLit
			}
			if snowy > 0.1 && float64(y-y0) < snowy*(5+4*hash2(x/2, 3)) {
				col = mix(p.Snow[2], p.Far, 0.45)
			}
			r.hillPix[y*c.W+x] = col
			r.hillTop = min(r.hillTop, y)
		}
		// Near hills carry a line of small woods.
		y1 := round(nearRidge(fx, H))
		bump := 0
		if wood := math.Sin(fx/31+1) + 0.6*math.Sin(fx/11); wood > 0.25 {
			k := float64(((x % 7) + 7) % 7)
			rise := 2 + 3*hash2(x/7, 9)
			bump = round(rise * math.Sqrt(math.Max(0, 1-math.Pow((k-3)/3.6, 2))))
		}
		for y := y1 - bump; y < r.ridge[x]; y++ {
			if y < 0 {
				continue
			}
			col := p.Near
			if y < y1+1 && bump > 0 {
				col = p.NearDark
				if snowy > 0.3 && y == y1-bump {
					col = p.Snow[2]
				}
			} else if snowy > 0.1 && hash2(x/2, y) < snowy*0.8 {
				col = mix(p.Snow[2], p.Near, 0.3)
			}
			r.hillPix[y*c.W+x] = col
			r.hillTop = min(r.hillTop, y)
		}
	}
	r.village(w)
}

// seasonAt picks a season for one spot: near a change, patches turn first.
func seasonAt(s, h float64) int {
	return int(math.Floor(s+(h-0.5)*0.42)+4) & 3
}

// hillLight is the shade on the hill: under the tree and under the clouds.
type hillLight struct {
	x, y, canopy float64
	shade        bool
	clouds       []float64 // by column plus twice the depth
}

func (r *Renderer) hillLight(w *sim.World) hillLight {
	p := &r.pal
	size := w.Tree.Scale
	hl := hillLight{x: w.RootX() + 16*size, y: w.RootY() + 3 + 3*size, canopy: size * 46 * (0.35 + 0.65*w.Foliage()),
		shade: p.Night < 0.8 && w.Wet < 0.5, clouds: r.clouded}
	if len(hl.clouds) == 0 {
		r.clouded = make([]float64, r.C.W+2*r.C.H)
		hl.clouds = r.clouded
	}
	// Cloud shadows drift over the hill, slanted like the light.
	sunny := clamp(1-p.Night*2, 0, 1) * (1 - w.Wet)
	for i := range hl.clouds {
		hl.clouds[i] = 0
		if sunny > 0 {
			hl.clouds[i] = smooth(0.56, 0.70, softNoise((float64(i)-w.CloudX*2.2)/85)) * sunny
		}
	}
	return hl
}

func (r *Renderer) hill(w *sim.World) {
	c, p := r.C, &r.pal
	W := c.W
	hl := r.hillLight(w)
	sx, sy, canopy, shade, shadow := hl.x, hl.y, hl.canopy, hl.shade, hl.clouds
	var turf [256]*[4]Color // which season's grass each grain value shows
	for g := range turf {
		turf[g] = &p.Grass[seasonAt(w.Season, float64(g)/255)]
	}
	snow := int(w.Snow * 1.05 * 255)
	_, still := turfMotion(w)
	for x := 0; x < W; x++ {
		for y := max(r.ridge[x], 0); y < c.H; y++ {
			i := y*W + x
			t := int(r.depthMap[i])
			g := &r.grain[i]
			depth := y - r.ridge[x]
			if sheen := w.GrassAt(x, depth).Sheen * still; t > 0 && depth > 0 && float64(g[1]) < sheen*200 {
				t--
			}
			if s := shadow[x+2*depth]; s > 0 && s > dither(x, y) {
				t = min(t+1, 3)
			}
			if shade {
				dx, dy := (float64(x)-sx)/(canopy+4), (float64(y)-sy)/(canopy*0.17+2)
				if d := dx*dx + dy*dy; d < 1 && (d < 0.75 || dither(x, y) > (d-0.75)*4) {
					t = min(t+1, 3)
				}
			}
			if int(g[2]) < snow {
				c.Pix[i] = p.Snow[min(t, 3)]
				if t == 3 && g[0] < 128 {
					c.Pix[i] = p.Snow[2]
				}
			} else {
				c.Pix[i] = turf[g[0]][t]
			}
		}
	}
}

func (r *Renderer) grassBlades(w *sim.World) {
	c, p := r.C, &r.pal
	move, still := turfMotion(w)
	for i := range r.blades {
		b := &r.blades[i]
		g := w.GrassAt(b.x, b.y-r.ridge[min(max(b.x, 0), c.W-1)])
		v, stand, sheen := (g.Lean+g.Beat)*move, g.Stand*still, g.Sheen*still
		str := math.Abs(v)
		h := b.h
		if b.h > 2 { // an updraft draws grass up, a downdraft presses it
			h = max(2, round(float64(b.h)*(1+0.35*stand)))
		}
		if w.Snow > 0.2 { // only the tips of some blades show through snow
			if hash2(b.x, b.y) < w.Snow*0.8 {
				continue
			}
			h = max(1, h*2/3)
		}
		fh := float64(h)
		lean := b.splay + v*(0.6+0.60*fh) + b.splay*math.Max(0, -stand)*1.5 + math.Sin(g.Phase+b.phase)*(0.10+0.14*min(str, 1))*fh*move
		lean = clamp(lean, -1.1*fh, 1.1*fh)
		drop := math.Abs(lean) * 0.35
		season := seasonAt(w.Season, hash2(b.x/3, 7))
		tone := b.tone
		if sheen > 0.15+0.6*hash2(b.x, b.y+31) { // a passing gust turns the pale side up
			tone = max(0, tone-1)
		}
		ramp := &p.Grass[season]
		px, py := b.x, b.y
		for k := 0; k <= h; k++ {
			f := float64(k) / fh
			x, y := b.x+round(lean*f*f), b.y-k+round(drop*f*f)
			// Dark at the root, pale at the tip.
			cc := ramp[min(tone+2, 3)]
			if f > 0.72 {
				cc = ramp[tone]
			} else if f > 0.35 {
				cc = ramp[tone+1]
			}
			if abs(x-px) > 1 {
				c.Line(px, py, x, y, cc)
			} else {
				c.Set(x, y, cc)
			}
			px, py = x, y
		}
		if b.flower > 0 && w.Season > 0.15 && w.Season < 1.7 {
			fc := p.Snow[0]
			if b.flower == 2 {
				fc = p.Leaf[2][4]
			}
			c.Set(px, py-1, fc)
			c.Set(px+1, py-1, fc)
		}
	}
}

func (r *Renderer) tree(w *sim.World) {
	p := &r.pal
	t := w.Tree
	if r.gpu == nil {
		clear(r.treeMask)
	}
	crownY := w.RootY() - 40*t.Scale
	foliage := w.Foliage()
	thick := math.Pow(t.Scale, 0.95)
	// Front to back: the first wood on a pixel wins, so roots and trunk cover
	// the joints of thinner wood and nothing is shaded twice.
	// Roots gripping the hill.
	if base := t.Nodes[0].Radius * thick * (0.25 + 0.75*clamp(t.Grown/0.6, 0, 1)); base > 1.6 {
		x, y := w.RootX(), w.RootY()
		for _, s := range [4][2]float64{{-2.4, 2.2}, {-1.5, 4}, {1.4, 3.6}, {2.5, 1.8}} {
			ex := x + s[0]*base
			ey := math.Max(w.Ground(ex)+1, y-1) + s[1]*0.35
			r.limb(x+s[0]*base*0.30, y-base*(1.5-0.2*math.Abs(s[0])), ex, ey, base*0.55, 0.6, 9000+int(s[1]*10), crownY, foliage)
		}
	}
	for i := 1; i < len(t.Nodes); i++ {
		n := &t.Nodes[i]
		if n.Size < 0.02 {
			continue
		}
		q := &t.Nodes[n.Parent]
		grow := 0.25 + 0.75*clamp((t.Grown-n.Birth())/0.6, 0, 1)
		ra := q.Radius * thick * grow
		rb := n.Radius * thick * grow
		if n.Parent == 0 {
			ra *= 1.45
		} else if t.Nodes[n.Parent].Parent == 0 {
			ra *= 1.12
		}
		if i > 0 && q.Radius > n.Radius*1.8 {
			ra = rb * 1.25 // a side branch starts at its own width
		}
		if math.Max(ra, rb) < 0.95 {
			col := p.Wood[1]
			if math.Max(ra, rb) > 0.62 {
				col = p.Wood[2]
			}
			r.branchSnow(q.X, q.Y, n.X, n.Y, 0, n.Snow, i)
			r.woodLine(round(q.X), round(q.Y), round(n.X), round(n.Y), col)
			continue
		}
		r.branchSnow(q.X, q.Y, n.X, n.Y, math.Min(ra, rb), n.Snow, i)
		r.limb(q.X, q.Y, n.X, n.Y, ra, rb, i, crownY, foliage)
	}
}

// woodLine is a one-pixel line that stays behind wood already drawn.
func (r *Renderer) woodLine(x0, y0, x1, y1 int, col Color) {
	if r.gpu != nil {
		r.order++
		r.C.line(x0, y0, x1, y1, func(x, y int) {
			r.gpu.Dots = append(r.gpu.Dots, Dot{int16(x), int16(y), r.order, col})
		})
		return
	}
	r.C.line(x0, y0, x1, y1, func(x, y int) {
		if x < 0 || y < 0 || x >= r.C.W || y >= r.C.H {
			return
		}
		if i := y*r.C.W + x; r.treeMask[i] == 0 {
			r.treeMask[i] = 1
			r.C.Pix[i] = col
		}
	})
}

// limb draws a tapered, shaded piece of wood with bark that sticks to it.
func (r *Renderer) limb(x0, y0, x1, y1, ra, rb float64, id int, crownY, foliage float64) {
	if r.gpu != nil {
		r.order++
		r.gpu.Limbs = append(r.gpu.Limbs, Limb{float32(x0), float32(y0), float32(x1), float32(y1), float32(ra), float32(rb), int32(id), r.order})
		return
	}
	c, p := r.C, &r.pal
	m := math.Max(ra, rb) + 1
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy + 1e-9
	l := math.Sqrt(l2)
	xa, xb := max(0, round(min(x0, x1)-m)), min(c.W-1, round(max(x0, x1)+m))
	ya, yb := max(0, round(min(y0, y1)-m)), min(c.H-1, round(max(y0, y1)+m))
	for y := ya; y <= yb; y++ {
		row := y * c.W
		for x := xa; x <= xb; x++ {
			if r.treeMask[row+x] != 0 {
				continue
			}
			px, py := float64(x)-x0, float64(y)-y0
			u := clamp((px*dx+py*dy)/l2, 0, 1)
			ox, oy := px-dx*u, py-dy*u
			rad := ra + (rb-ra)*u
			if ox*ox+oy*oy > rad*rad || y > r.soil[x] {
				continue // outside, or below the ground
			}
			across := (ox*dy - oy*dx) / l / max(rad, 1) // -1..1
			v := (-ox*0.80 - oy*0.60) / max(rad, 0.8)
			// Bark: long furrows along the wood.
			if rad > 1.7 {
				if hash2(int(math.Floor(across*rad/1.3))+id/3*13, id/2+int(u*1.6)) < 0.30 {
					v -= 0.55
				}
			}
			if float64(y) < crownY+4 && foliage > 0.3 {
				v -= 0.45 // under the canopy
			}
			t := 1
			switch {
			case v > 0.62:
				t = 4
			case v > 0.12:
				t = 3
			case v > -0.45:
				t = 2
			}
			if v < -0.95 {
				t = 0
			}
			c.Pix[y*c.W+x] = p.Wood[t]
			r.treeMask[y*c.W+x] = 1
		}
	}
}

func (r *Renderer) branchSnow(x0, y0, x1, y1, rad, snow float64, id int) {
	if snow < 0.25 || hash2(id, 5) > snow*0.86 {
		return
	}
	dx, dy := math.Abs(x1-x0), math.Abs(y1-y0)
	if dy > dx*1.5 {
		return // too steep to hold any
	}
	off := -rad - 0.6
	col := r.pal.Snow[0]
	if hash2(id, 8) < 0.3 {
		col = r.pal.Snow[1]
	}
	r.woodLine(round(x0), round(y0+off), round(x1), round(y1+off), col)
	if rad > 2 {
		r.woodLine(round(x0), round(y0+off+1), round(x1), round(y1+off+1), r.pal.Snow[1])
	}
}

var shapes = [7][][2]int{
	{{0, 0}, {1, 0}, {0, 1}},
	{{0, 0}, {-1, 0}, {0, 1}},
	{{0, 0}, {1, 0}, {1, 1}},
	{{0, 0}, {1, 0}, {-1, 1}, {0, 1}},
	{{0, 0}, {1, 0}},
	{{0, 0}, {0, 1}, {1, 1}},
	{{0, 0}, {1, 0}, {0, 1}, {1, 1}}, // the layer behind
}

// leafRamp picks blossom, green or one of two autumn colours for a leaf.
func leafRamp(season, hue float64) int {
	s := season + (hue-0.5)*0.36
	switch {
	case season > 3.5 || s < 0.62:
		return 0
	case s < 2.22 && season < 3:
		return 1
	case hue > 0.52:
		return 3
	}
	return 2
}

func (r *Renderer) leaves(w *sim.World) {
	w.PlaceLeaves()
	clock, rustle := w.LeafClock(), w.Wind.Rustle
	c, p := r.C, &r.pal
	clear(r.leafMask)
	for i := range w.Tree.Leaves {
		l := &w.Tree.Leaves[i]
		if l.Grow < 0.12 {
			continue
		}
		ramp := leafRamp(w.Season, l.Hue)
		if w.Season > 3 && w.Season <= 3.5 {
			ramp = 3
		}
		x, y := round(l.X), round(l.Y)
		tone := l.Tone
		if tone < 4 { // leaves turn their pale side as a gust or the treble passes
			sheen := w.GrassAt(max(x, 0), max(0, (y-20)/2)).Sheen*0.55 + w.Wind.Rustle*0.35
			if l.Hue*0.5+l.Rank*0.5 < sheen-0.08 {
				tone++
			}
			if rustle > 0.04 && l.Glint(clock) > 1-0.3*rustle { // hi-hats: leaves catch the light in turn
				tone = min(tone+2, 4)
			}
		}
		col := p.Leaf[ramp][tone]
		sh := shapes[l.Shape]
		n := len(sh)
		if l.Grow < 0.45 {
			n = 1
		} else if l.Grow < 0.8 {
			n = min(n, 2)
		}
		for _, o := range sh[:n] {
			if x, y := x+o[0], y+o[1]; x >= 0 && x < c.W && y >= 0 && y < c.H {
				c.Pix[y*c.W+x], r.leafMask[y*c.W+x] = col, true
			}
		}
	}
}

// inCrown tells a hole from a notch in the edge: a hole has leaves near by on
// all four sides.
func (r *Renderer) inCrown(x, y int) bool {
	for _, way := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		found := false
		for k := 1; k <= 4 && !found; k++ {
			x, y := x+k*way[0], y+k*way[1]
			found = x >= 0 && y >= 0 && x < r.C.W && y < r.C.H && r.leafMask[y*r.C.W+x]
		}
		if !found {
			return false
		}
	}
	return true
}

// closeCrown fills gaps of one or two pixels between leaves with the darker
// leaf beside them. Sky and twigs that show through such gaps blink whenever
// the crown moves.
func (r *Renderer) closeCrown() {
	c := r.C
	W := c.W
	// between looks both ways along a line for leaves with at most two pixels
	// between them.
	between := func(i, step int) (Color, bool) {
		a, b := i-step, i+step
		if !r.leafMask[a] {
			if a -= step; !r.leafMask[a] || !r.leafMask[b] {
				return 0, false
			}
		} else if !r.leafMask[b] {
			if b += step; !r.leafMask[b] {
				return 0, false
			}
		}
		if brightness(c.Pix[b]) < brightness(c.Pix[a]) {
			a = b
		}
		return c.Pix[a], true
	}
	for y := 2; y < c.H-2; y++ {
		for x := 2; x < W-2; x++ {
			i := y*W + x
			if r.leafMask[i] {
				continue
			}
			col, ok := between(i, 1)
			if !ok {
				col, ok = between(i, W)
			}
			if ok && r.inCrown(x, y) {
				c.Pix[i] = col
			}
		}
	}
}

var tumble = [4][][2]int{{{0, 0}, {1, 0}}, {{0, 0}, {1, 1}}, {{0, 0}, {0, 1}}, {{0, 1}, {1, 0}}}

func (r *Renderer) fallen(w *sim.World, landed bool) {
	c, p := r.C, &r.pal
	for i := range w.Falling {
		f := &w.Falling[i]
		if f.Landed != landed {
			continue
		}
		season := w.Season
		if w.Hurry > 0 { // too fast for a leaf to change on its way down
			season = f.Season
		}
		ramp := leafRamp(season, f.Hue)
		if season > 3 && season <= 3.5 {
			ramp = 3
		}
		tone := f.Tone
		if landed {
			tone = max(1, tone-1)
		}
		col := p.Leaf[ramp][tone]
		x, y := round(f.X), round(f.Y)
		if landed {
			c.Set(x, y, col)
			if f.Fade() > 0.5 {
				c.Set(x+1, y, col)
			}
			continue
		}
		for _, o := range tumble[f.Frame()] {
			c.Set(x+o[0], y+o[1], col)
		}
	}
}

func (r *Renderer) precipitation(w *sim.World) {
	c, p := r.C, &r.pal
	winter := w.Season > 2.9 || w.Season < 0.08
	for i := range w.Drops {
		d := &w.Drops[i]
		x, y := round(d.X), round(d.Y)
		if winter {
			col := p.Flake[0]
			if d.Depth > 0.5 {
				col = p.Flake[1]
			}
			c.Set(x, y, col)
			if d.Depth > 0.88 {
				c.Set(x+1, y, col)
			}
			continue
		}
		n := 2 + int(3*d.Depth)
		for k := 0; k < n; k++ {
			c.Set(round(d.X-d.VX/d.VY*float64(k)), y-k, p.Rain)
		}
	}
}

// softNoise is smooth noise in 0..1.
func softNoise(x float64) float64 {
	f := math.Floor(x)
	t := x - f
	t = t * t * (3 - 2*t)
	a, b := hash2(int(f), 501), hash2(int(f)+1, 501)
	return a + (b-a)*t
}

type dot struct{ x, y, c int }

// Birds face right here; c is an index into Palette.Bird.
// Birds face right. d dark, m back, l breast, k beak, e eye.
var (
	birdUp = sprite(4, 4,
		"..d......",
		"..dd.....",
		"...dd....",
		"d..dmmmm.",
		".ddmmmmek",
		"...llll..")
	birdLevel = sprite(4, 1,
		"d....mmm.",
		".ddmmmmek",
		"dddd.lll.")
	birdDown = sprite(4, 1,
		"d....mmm.",
		".dmmmmmek",
		"...ddlll.",
		"..ddd....",
		"..d......")
	birdGlide = sprite(4, 1,
		"d....mmm.",
		".ddmmmmek",
		".dddlll..")
	birdSit = sprite(3, 5,
		"...mmm.",
		"...mmek",
		".dmmll.",
		".ddmll.",
		"dddll..",
		"d..e...")
	birdPeck = sprite(3, 4,
		"d......",
		".ddmm..",
		".dddmmm",
		"..lllme",
		"...e..k")
	birdFly = [4][]dot{birdUp, birdLevel, birdDown, birdGlide}
)

// sprite reads a drawing; ox, oy is the point that sits on the bird's position.
func sprite(ox, oy int, rows ...string) []dot {
	var ds []dot
	for y, row := range rows {
		for x, ch := range row {
			if c := strings.IndexRune("dmlke", ch); c >= 0 {
				ds = append(ds, dot{x - ox, y - oy, c})
			}
		}
	}
	return ds
}

func (r *Renderer) birds(w *sim.World) {
	for i := range w.Birds {
		b := &w.Birds[i]
		shape := birdFly[b.Wing()]
		if b.Pecking() {
			shape = birdPeck
		} else if b.Sitting() {
			shape = birdSit
		}
		x, y, dir, coat := round(b.X), round(b.Y), 1, 0
		if b.Brown() {
			coat = 1
		}
		if b.Left() {
			dir = -1
		}
		for _, d := range shape {
			r.C.Set(x+dir*d.x, y+d.y, r.pal.Bird[coat][d.c])
		}
	}
}
