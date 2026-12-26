package art

import (
	"math"
	"slices"

	"github.com/aable0/willow/internal/sim"
)

// The village lies in the valley at the right. Houses are painted into the
// distant hills, which are kept between frames; only smoke and train move.
//
// r roof, R its shady side, w wall, W its shady side, o window, c chimney,
// k spire, K its shady side.
var houses = map[string][]string{
	"long":   {".c.......", ".crrrrrr.", ".rrrrrrrR", "rrrrrrrrR", "wwwwwwwWW", "wowwowwWW", "wwwwwwwWW"},
	"small":  {"....c..", ".rrrcr.", "rrrrrrR", "wwwwwWW", "wowwoWW", "wwwwwWW"},
	"gable":  {"..r..", ".rwR.", "rwwWR", "wwoWW", "wwwWW", "wwwWW"},
	"barn":   {".rrrrrrrr.", "rrrrrrrrrR", "wwwwwwwwWW", "wwwwwwwwWW"},
	"church": {"..k........", "..k........", "..k........", "..kK.......", "..kK.......", ".kkK.......", ".kkKK......", ".wwWW......", ".woWWrrrrr.", ".wwWrrrrrrR", ".wwWrrrrrrR", ".woWwwwwwWW", ".wwWwowowWW", ".wwWwwwwwWW"},
}

// village is in painting order. x counts back from its right end, y from the
// railway line.
var village = []struct {
	kind string
	x, y int
}{
	{"gable", 83, -1}, {"long", 76, -1}, {"church", 64, 0}, {"small", 51, -3}, {"gable", 42, -2}, {"long", 35, -2}, {"small", 23, -1}, {"barn", 14, -2},
	{"small", 70, 5}, {"long", 57, 6}, {"gable", 45, 5}, {"small", 30, 6}, {"gable", 19, 6},
}

var lamplight = hex(0xffcf6e)

type spot struct{ x, y int }

// lines finds the railway between the near hills and the hill with the tree.
func (r *Renderer) lines() {
	W, H := r.C.W, float64(r.C.H)
	r.rails = make([]int, W)
	const reach = 34 // smooth, trains cannot climb
	for x := range r.rails {
		sum := 0.0
		for k := -reach; k <= reach; k++ {
			q := min(max(x+k, 0), W-1)
			sum += 0.5 * (nearRidge(float64(q), H) + float64(r.ridge[q]))
		}
		r.rails[x] = round(sum / (2*reach + 1))
	}
	r.houses = make([]bool, W*r.C.H)
	// Is there a valley to build in?
	r.room = false
	for r.site = W; !r.room && r.site > W*6/10+80; r.site -= 5 {
		r.room = true
		for x := r.site - 80; r.room && x < r.site; x++ {
			r.room = r.ridge[x]-round(nearRidge(float64(x), H)) >= 7
		}
	}
	if r.room {
		r.site += 5
	}
}

func (r *Renderer) village(w *sim.World) {
	r.chimneys = r.chimneys[:0]
	if !w.P.Extras.Village || !r.room {
		return
	}
	W, p := r.C.W, &r.pal
	clear(r.houses)
	set := func(x, y int, col Color) bool {
		if x < 0 || x >= W || y < 0 || y >= r.ridge[x] {
			return false
		}
		r.hillPix[y*W+x] = col
		r.hillTop = min(r.hillTop, y)
		return true
	}
	rail := mix(p.NearDark, p.Near, 0.35)
	for x := 1; x < W; x += 2 {
		set(x, r.rails[x]+1, rail)
	}
	haze := 0.26 - 0.14*p.Night
	tint := func(letter rune) Color { return mix(p.People[dye(letter)], p.Near, haze) }
	cols := map[rune]Color{'r': tint('r'), 'R': tint('R'), 'w': tint('w'), 'W': tint('W'), 'c': tint('N'), 'k': tint('L'), 'K': tint('B')}
	cols['o'] = mix(cols['W'], p.NearDark, 0.6)
	snow, shade := mix(p.Snow[0], p.Near, 0.1), mix(p.Snow[1], p.Near, 0.35)
	window := 0
	for i, h := range village {
		rows, x0 := houses[h.kind], r.site-h.x
		base := r.rails[min(max(x0+3, 0), W-1)] + h.y
		for j, row := range rows {
			for q, c := range row {
				if c == '.' {
					continue
				}
				x, y, col := x0+q, base-len(rows)+1+j, cols[c]
				if (c == 'r' || c == 'R') && hash2(x, y) < 1.4*w.Snow-0.1 {
					if col = snow; c == 'R' {
						col = shade
					}
				}
				if c == 'o' {
					if window++; w.WindowLit(window) {
						col = lamplight
					}
				}
				if set(x, y, col) && i >= 8 {
					r.houses[y*W+x] = true
				}
				if c == 'c' && (j == 0 || rows[j-1][q] != 'c') {
					r.chimneys = append(r.chimneys, spot{x, y})
				}
			}
		}
	}
}

// sky reports whether nothing stands before the sky.
func (r *Renderer) sky(x, y int) bool {
	return x >= 0 && y >= 0 && x < r.C.W && y < r.ridge[x] && r.hillPix[y*r.C.W+x] == 0
}

func (r *Renderer) villageLife(w *sim.World) {
	if !w.P.Extras.Village || !r.room {
		return
	}
	c, p, W := r.C, &r.pal, r.C.W
	cold := max(smooth(2.55, 2.9, w.Season), 1-smooth(0.15, 0.5, w.Season))
	steam := mix(p.Sky[4], p.Cloud[0], 0.45)
	drift := 0.022 + 0.05*math.Tanh(1.5*w.Wind.At(float64(r.site)-40))
	for i, at := range r.chimneys {
		if hash2(i, 5) > 0.8*cold { // not everybody is at home
			continue
		}
		for k := range 14 {
			u := float64(k)
			x := at.x + round(drift*u*u+0.8*math.Sin(u/2.2-w.T*0.7+float64(i)))
			for d := range 1 + k/5 {
				if y := at.y - 1 - k; k < 6 || (x+d+k)%2 == 0 {
					if x+d >= 0 && x+d < W && y >= 0 && y < r.ridge[x+d] {
						c.Set(x+d, y, steam)
					}
				}
			}
		}
	}
	if w.Train.On {
		r.train(w, steam)
	}
}

// The train goes right. b carriage, B wheels, o window, k engine, y its lamp.
var train = []string{
	".........................kk..k..",
	"bbbbbbb.bbbbbbb.bbbbbbb.kkk..k..",
	"bobobob.bobobob.bobobob.kokkkkk.",
	"bbbbbbbBbbbbbbbBbbbbbbbBkkkkkkky",
	"B.B.B.B.B.B.B.B.B.B.B.B.B.kBkBk.",
}

func (r *Renderer) train(w *sim.World, steam Color) {
	t, p, W := &w.Train, &r.pal, r.C.W
	dark := mix(p.People[dye('k')], p.Near, 0.1)
	cols := map[rune]Color{'b': mix(p.People[dye('L')], p.Near, 0.12), 'B': mix(dark, p.Near, 0.3), 'k': dark, 'o': mix(dark, p.Sky[3], 0.4), 'y': p.People[dye('y')]}
	if w.Daylight() < 0.75 {
		cols['o'], cols['y'] = lamplight, lamplight
	}
	set := func(x, y int, col Color) {
		if x >= 0 && x < W && y >= 0 && y < r.ridge[x] && !r.houses[y*W+x] {
			r.C.Set(x, y, col)
		}
	}
	x0 := round(t.X)
	for j, row := range train {
		for i, c := range row {
			if c == '.' {
				continue
			}
			x := x0 + i
			if t.Left {
				x = x0 + sim.TrainLength - 1 - i
			}
			set(x, r.rails[min(max(x, 0), W-1)]-4+j, cols[c])
		}
	}
	stack, back := x0+29, -1.0
	if t.Left {
		stack, back = x0+2, 1
	}
	for k := range 12 { // puffs stay behind
		u := float64(k) + math.Mod(t.Clock*4, 1)
		x := stack + round(back*u*1.9)
		y := r.rails[min(max(stack, 0), W-1)] - 5 - round(1.7*math.Sqrt(u))
		for d := range 1 + k/4 {
			if k < 4 || (x+d)%2 == 0 {
				set(x+d, y-d%2, steam)
			}
		}
	}
}

// Fireworks shine by themselves: light, middle and dark of each colour.
var sparks = [4][3]Color{
	{hex(0xfff0c0), hex(0xe8b457), hex(0x9a6442)},
	{hex(0xffd6c8), hex(0xdd7f78), hex(0x84485c)},
	{hex(0xdcf2dc), hex(0x83bfa4), hex(0x44706f)},
	{hex(0xdfe9fb), hex(0x8fa9d8), hex(0x4d5f93)},
}

func (r *Renderer) fireworks(w *sim.World) {
	p := &r.pal
	for i := range w.NewYear.Rockets {
		f := &w.NewYear.Rockets[i]
		col := sparks[f.Kind&3]
		last := mix(col[2], p.Sky[2], 0.5)
		dot := func(x, y float64, c Color) {
			if x, y := round(x), round(y); r.sky(x, y) {
				r.C.Set(x, y, c)
			}
		}
		// Every spark stays where it is and goes out there. Dots that travel
		// with gaps between them would flicker.
		climb := func(t float64) float64 { return f.Y + (f.From-f.Y)*(1-t/sim.RocketRise)*(1-t/sim.RocketRise) }
		if f.T < sim.RocketRise+0.7 {
			top := climb(math.Min(f.T, sim.RocketRise))
			for y := math.Ceil(top/3) * 3; y < f.From; y += 3 {
				since := f.T - sim.RocketRise*(1-math.Sqrt(math.Max(0, (y-f.Y)/(f.From-f.Y))))
				if since < 0.35+0.35*hash2(int(y), f.Seed) {
					dot(f.X+0.6*math.Sin(y/4), y, col[2])
				}
			}
			if f.T < sim.RocketRise {
				dot(f.X+0.6*math.Sin(top/4), top, col[1])
				dot(f.X+0.6*math.Sin(top/4), top+1, col[1])
			}
		}
		if f.T < sim.RocketRise {
			continue
		}
		t := f.T - sim.RocketRise
		head := 1 - math.Exp(-2.6*t)
		tail := 1 - math.Exp(-2.6*math.Max(0, t-0.62))
		sink := round(1.1 * t * t)
		rays := 11 + round((f.Size-7)/2.5)
		for k := range rays {
			a := 2 * math.Pi * (float64(k) + 0.5*hash2(k, f.Seed)) / float64(rays)
			far := f.Size * (0.62 + 0.48*hash2(k, f.Seed+1))
			n := round(far * 1.2)
			for j := range n + 1 {
				q := float64(j) / float64(n)
				if q > head || q < tail || t > 1.5+1.6*hash2(k*31+j, f.Seed+2) {
					continue
				}
				tone := 1.6*(head-q) + 0.45*t
				c := col[0]
				switch {
				case tone > 1.25:
					c = last
				case tone > 0.85:
					c = col[2]
				case tone > 0.36:
					c = col[1]
				}
				dot(f.X+math.Cos(a)*far*q, f.Y+0.95*math.Sin(a)*far*q+float64(sink), c)
			}
		}
	}
}

// A paper lantern: k cap, h lit side, m middle, d shady side.
var lantern = []string{".mmm.", "hhmmd", "hhmmd", "hmmmd", ".mdd.", "..k.."}

var paper = [3][3][3]Color{ // off, half, on; light, middle, dark
	{{hex(0xc98f4a), hex(0xa8692f), hex(0x7c4526)}, {hex(0xe8b567), hex(0xd08a38), hex(0x9e5729)}, {hex(0xffe6a0), hex(0xf2a93f), hex(0xc26a2c)}},
	{{hex(0xb8644c), hex(0x94453a), hex(0x6b2f30)}, {hex(0xe09468), hex(0xba573f), hex(0x853634)}, {hex(0xffc48a), hex(0xdf6a45), hex(0xa03d38)}},
	{{hex(0xcdb88a), hex(0xab9367), hex(0x7d694c)}, {hex(0xe8d6ac), hex(0xcbaf77), hex(0x9b7c4e)}, {hex(0xfff3cf), hex(0xeccb86), hex(0xb98a50)}},
}

// lanternAt is where a lantern hangs: the top of the paper.
func lanternAt(w *sim.World, i int) (x, y float64) {
	l := &w.NewYear.Lanterns[i]
	n := &w.Tree.Nodes[l.Node]
	length := 3 + float64(i%3)
	a := 0.5*math.Tanh(w.Wind.At(n.X)) + 0.07*math.Sin(w.T*1.3+l.Phase)
	return n.X + (length+3)*math.Sin(a), n.Y + length*math.Cos(a)
}

func (r *Renderer) lanterns(w *sim.World) {
	p := &r.pal
	for i := range w.NewYear.Lanterns {
		l := &w.NewYear.Lanterns[i]
		n := &w.Tree.Nodes[l.Node]
		fx, fy := lanternAt(w, i)
		x, y := round(fx), round(fy)
		state := round(2 * l.Light)
		cols := paper[l.Dye%3][state]
		if state < 2 { // unlit paper has the light of the day
			for k := range cols {
				cols[k] = mix(cols[k], p.Sky[1], 0.35*p.Night*(1-l.Light))
			}
		}
		top := round(n.Y)
		for k := top; k < y; k++ {
			u := float64(k-top) / float64(max(1, y-top))
			r.C.Set(round(n.X+(fx-n.X)*u*0.6), k, p.Wood[0])
		}
		for j, row := range lantern {
			for q, c := range row {
				if k := slices.Index([]rune{'h', 'm', 'd'}, c); k >= 0 {
					r.C.Set(x-2+q, y+j, cols[k])
				} else if c == 'k' {
					r.C.Set(x-2+q, y+j, p.Wood[0])
				}
			}
		}
	}
}
