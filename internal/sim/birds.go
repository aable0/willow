package sim

import "math"

type birdState int

const (
	flying birdState = iota
	landing
	sitting
	leaving
)

// Bird flies with its neighbours, and now and then sits on a branch or pecks
// on the hill.
type Bird struct {
	X, Y   float64
	vx, vy float64
	state  birdState
	node   int // branch it sits on or is heading for, -1 for the ground
	gx, gy float64
	timer  float64
	brave  float64 // seconds until it dares to land again
	flap   float64
	id     int64
	left   bool
	peck   float64
	hop    float64
}

func (b *Bird) Left() bool    { return b.left }
func (b *Bird) Sitting() bool { return b.state == sitting }
func (b *Bird) Pecking() bool { return b.state == sitting && b.node < 0 && b.peck > 0 }

// Brown marks the few that are not slate blue.
func (b *Bird) Brown() bool { return b.id%4 == 0 }

// Wing is 0 up, 1 level, 2 down, 3 gliding, which birds do while they sink.
func (b *Bird) Wing() int {
	if b.vy > 9 && math.Mod(b.flap, 40) > 14 {
		return 3
	}
	return [4]int{0, 1, 2, 1}[int(b.flap)&3]
}

func (w *World) birdTarget() int {
	n := 16 * w.P.Birds
	if w.Wet > 0.4 {
		n *= 0.6
	}
	if w.Daylight() < 0.3 {
		n *= 0.6
	}
	if w.P.Birds > 0.02 {
		n = math.Max(n, 1)
	}
	return int(math.Round(n))
}

func (w *World) stepBirds(dt float64) {
	W, H := float64(w.W), float64(w.H)
	want, have := w.birdTarget(), 0
	for i := range w.Birds {
		if w.Birds[i].state != leaving {
			have++
		}
	}
	w.nextBird -= dt
	if w.nextBird <= 0 {
		w.nextBird = 0.6 + 2.5*w.rng.Float64()
		if have < want {
			side := w.rng.Intn(2)
			y := H * (0.15 + 0.35*w.rng.Float64())
			group := min(want-have, 1+int(w.P.Flock*5*w.rng.Float64()))
			for i := 0; i < group; i++ {
				b := Bird{X: -8 - 9*float64(i), Y: y + 8*(w.rng.Float64()-0.5)*float64(i), vx: 40, node: -1,
					flap: 4 * w.rng.Float64(), id: w.rng.Int63n(1 << 30), brave: 3 + 5*w.rng.Float64()}
				if side == 1 {
					b.X, b.vx = W-b.X, -40
				}
				w.Birds = append(w.Birds, b)
			}
		} else if have > want {
			for i := range w.Birds {
				if w.Birds[i].state != leaving {
					w.takeOff(&w.Birds[i])
					w.Birds[i].state = leaving
					break
				}
			}
		}
	}
	night := w.Daylight() < 0.3
	keep := w.Birds[:0]
	for i := range w.Birds {
		b := &w.Birds[i]
		b.brave -= dt
		b.timer -= dt
		wind := w.Wind.At(clamp(b.X, 0, W))
		switch b.state {
		case sitting:
			w.sit(b, wind, night, dt)
		case landing:
			tx, ty, ok := w.spot(b)
			if !ok || b.timer < 0 {
				b.state, b.brave = flying, 3
				break
			}
			dx, dy := tx-b.X, ty-b.Y
			d := math.Hypot(dx, dy) + 1e-6
			if d < 1.6 {
				b.state, b.vx, b.vy = sitting, 0, 0
				b.timer = (4 + 22*w.rng.Float64()) * (0.4 + 1.8*w.P.Perch)
				break
			}
			v := math.Min(46, 9+d*1.5)
			b.vx = approach(b.vx, dx/d*v, 0.22, dt)
			b.vy = approach(b.vy, dy/d*v, 0.22, dt)
		default:
			w.steer(b, i, wind, night, dt)
		}
		if b.state != sitting {
			b.X += (b.vx + 9*wind) * dt
			b.Y += (b.vy - 6*w.Wind.Up(clamp(b.X, 0, W))) * dt
			b.flap += dt * (13 + 0.16*math.Max(0, -b.vy)*2)
			if math.Abs(b.vx) > 4 {
				b.left = b.vx < 0
			}
		}
		if b.X > -110 && b.X < W+110 && b.Y > -60 {
			keep = append(keep, *b)
		}
	}
	w.Birds = keep
}

func (w *World) steer(b *Bird, self int, wind float64, night bool, dt float64) {
	W, H := float64(w.W), float64(w.H)
	ax := 70 * (noise(w.T*0.45, b.id) - 0.5)
	ay := 60 * (noise(w.T*0.6, b.id+5) - 0.5)
	var cx, cy, mx, my, n float64
	for j := range w.Birds {
		o := &w.Birds[j]
		if j == self || o.state != flying && o.state != leaving {
			continue
		}
		dx, dy := o.X-b.X, o.Y-b.Y
		d2 := dx*dx + dy*dy
		if d2 < 196 { // keep a wing's distance
			k := 420 / (d2 + 8)
			ax -= dx * k
			ay -= dy * k
		}
		if d2 < 75*75 {
			cx, cy, mx, my, n = cx+o.X, cy+o.Y, mx+o.vx, my+o.vy, n+1
		}
	}
	if n > 0 {
		f := w.P.Flock
		ax += f * ((cx/n-b.X)*1.3 + (mx/n-b.vx)*1.7)
		ay += f * ((cy/n-b.Y)*1.3 + (my/n-b.vy)*1.7)
	}
	if b.state == leaving {
		ax += math.Copysign(70, b.X-W/2)
	} else {
		// Circle loosely around the tree, inside the picture.
		if b.X < 22 {
			ax += 95
		} else if b.X > W-22 {
			ax -= 95
		}
		floor := w.Ground(clamp(b.X, 0, W)) - 24
		if b.Y < H*0.12 {
			ay += 70
		} else if b.Y > floor {
			ay -= 110
		}
		ax += (w.RootX() - b.X) * 0.12
		ay += (H*0.33 - b.Y) * 0.25
		rate := 0.012 + 0.22*w.P.Perch*w.P.Perch
		if night {
			rate += 0.3
		}
		if b.brave < 0 && math.Abs(wind) < 0.75 && w.P.Perch > 0.02 && w.rng.Float64() < rate*dt {
			w.findSpot(b, night)
		}
	}
	b.vx += ax * dt
	b.vy += ay * dt
	if low := w.Ground(clamp(b.X, 0, W)) - 14; b.Y > low && b.vy > -12 {
		b.vy = -12 // never through the hill
	} else if b.Y < -8 && b.vy < 12 && b.state != leaving {
		b.vy = 12 // nor off the top, where a flock can push its leader
	}
	s := math.Hypot(b.vx, b.vy) + 1e-6
	to := clamp(s, 34, 58)
	b.vx, b.vy = b.vx*to/s, clamp(b.vy*to/s, -30, 26)
}

// findSpot picks a free branch, or sometimes the grass.
func (w *World) findSpot(b *Bird, night bool) {
	t := w.Tree
	if !night && (t.Grown < 0.6 || w.rng.Float64() < 0.25) {
		b.node = -1
		b.gx = float64(w.W) * (0.08 + 0.84*w.rng.Float64())
		b.gy = w.Ground(b.gx) + 5 + 13*w.rng.Float64()
		b.state, b.timer = landing, 9
		return
	}
	for try := 0; try < 30; try++ {
		i := w.rng.Intn(len(t.Nodes))
		n := &t.Nodes[i]
		if n.Radius > 2.4 || n.Size < 0.9 || n.Y > w.RootY()-32*t.Scale || math.Abs(math.Sin(n.restA)) > 0.85 {
			continue
		}
		free := true
		for j := range w.Birds {
			o := &w.Birds[j]
			if o != b && (o.state == landing || o.state == sitting) && o.node >= 0 && o.node < len(t.Nodes) &&
				math.Hypot(t.Nodes[o.node].X-n.X, t.Nodes[o.node].Y-n.Y) < 10 {
				free = false
				break
			}
		}
		if free {
			b.node, b.state, b.timer = i, landing, 9
			return
		}
	}
}

func (w *World) spot(b *Bird) (x, y float64, ok bool) {
	if b.node < 0 {
		return b.gx, b.gy, true
	}
	if b.node >= len(w.Tree.Nodes) {
		return 0, 0, false
	}
	n := &w.Tree.Nodes[b.node]
	return n.X, n.Y - math.Max(1, n.Radius*w.Tree.Scale), n.Size > 0.8
}

func (w *World) sit(b *Bird, wind float64, night bool, dt float64) {
	x, y, ok := w.spot(b)
	if !ok || math.Abs(wind) > 1.05 || b.timer < 0 && !night {
		w.takeOff(b)
		return
	}
	b.peck -= dt
	b.hop = math.Max(0, b.hop-dt*4)
	if !night {
		r := w.rng.Float64()
		switch {
		case r < 0.25*dt:
			b.left = !b.left
		case b.node < 0 && r < 1.2*dt:
			b.peck = 0.25
		case b.node < 0 && r < 1.8*dt:
			b.hop = 1
			step := 3.0
			if b.left {
				step = -3
			}
			b.gx = clamp(b.gx+step, 6, float64(w.W)-6)
			b.gy = math.Max(b.gy, w.Ground(b.gx)+4)
		}
	}
	b.X = approach(b.X, x, 0.03, dt)
	b.Y = y - 2.5*math.Sin(b.hop*math.Pi)
}

func (w *World) takeOff(b *Bird) {
	if b.state == sitting || b.state == landing {
		b.vx = 26 + 14*w.rng.Float64()
		if w.rng.Float64() < 0.5 {
			b.vx = -b.vx
		}
		b.vy = -28
	}
	b.state, b.node = flying, -1
	b.brave = 5 + 9*w.rng.Float64()*(1.3-w.P.Perch)
}

// flush sends every sitting bird into the air, for when its branch goes away.
func (w *World) flush() {
	for i := range w.Birds {
		if s := w.Birds[i].state; s == sitting || s == landing {
			w.takeOff(&w.Birds[i])
		}
	}
}

// Scare sends up the birds within reach of a point.
func (w *World) Scare(x, y, reach float64) {
	if reach < 1000 { // a mouse or a click, not a drop in the music
		w.startle(x, y, reach)
	}
	for i := range w.Birds {
		b := &w.Birds[i]
		dx, dy := b.X-x, b.Y-y
		if math.Hypot(dx, dy) > reach || b.state == leaving {
			continue
		}
		if b.state == sitting || b.state == landing {
			w.takeOff(b)
			b.vx = math.Copysign(math.Abs(b.vx), dx)
		}
		b.brave = math.Max(b.brave, 5)
	}
}
