package sim

import "math"

// gust is a front of stronger air rolling across the scene.
type gust struct{ x, v, amp, width, age float64 }

// Wind is a field over x with a sideways and an upward part, so gusts are seen
// to travel. A strength of 1 is a gale.
type Wind struct {
	x, y   float64 // eased steady wind; y is positive upwards
	uneven float64
	eddy   float64 // how much neighbouring places disagree
	phase  float64 // how far the air has moved, in pixels
	t      float64
	gusts  []gust
	Rustle float64 // how many leaves glint, 0..1, eased
	rustTo float64
	mouseX float64
	mouseY float64
	mouseV float64
	scale  float64 // canvas width / 320
	lag    float64 // seconds the steady wind takes to follow, 0 for the usual

	soft float64 // share taken from every gust, 0..1

	field []flow // this frame's wind every flowCell pixels, from flowFrom
}

// flow is the wind at one place.
type flow struct{ air, up float64 }

const (
	flowCell = 4
	flowFrom = -40
)

// sample works out the wind over the scene once per frame. Everything that
// asks for it later gets a blend of the two nearest places.
func (w *Wind) sample(width int) {
	w.field = w.field[:0]
	for x := flowFrom; x <= width+100; x += flowCell {
		w.field = append(w.field, flow{w.air(float64(x)), w.lift(float64(x))})
	}
}

// at blends the sampled field; far outside it, the wind is worked out.
func (w *Wind) at(x float64) flow {
	u := (x - flowFrom) / flowCell
	i := int(u)
	if !(u >= 0) || i+1 >= len(w.field) {
		return flow{w.air(x), w.lift(x)}
	}
	a, b, f := w.field[i], w.field[i+1], u-float64(i)
	return flow{a.air + (b.air-a.air)*f, a.up + (b.up-a.up)*f}
}

// Flow returns the sideways and the upward wind at x.
func (w *Wind) Flow(x float64) (side, up float64) {
	f := w.at(x)
	return clamp(f.air, -1.7, 1.7), f.up
}

func (w *Wind) step(tx, ty, uneven, eddy, dt float64) {
	lag := w.lag
	if lag <= 0 {
		lag = 0.8
	}
	w.x = approach(w.x, tx, lag, dt)
	w.y = approach(w.y, ty, lag, dt)
	w.uneven, w.eddy = approach(w.uneven, uneven, 0.3, dt), approach(w.eddy, eddy, 1, dt)
	w.t += dt
	w.phase += (w.x*110 + 5*math.Copysign(1, w.x)) * dt
	w.rustTo = approach(w.rustTo, 0, 0.5, dt)
	w.Rustle = approach(w.Rustle, w.rustTo, 0.2, dt)
	w.mouseV = approach(w.mouseV, 0, 0.45, dt)
	keep := w.gusts[:0]
	for _, g := range w.gusts {
		g.x += g.v * dt
		g.age += dt
		if g.x > -200 && g.x < 320*w.scale+200 {
			keep = append(keep, g)
		}
	}
	w.gusts = keep
}

// Speed is the strength of the steady wind in any direction.
func (w *Wind) Speed() float64 { return math.Hypot(w.x, w.y) }

// At returns the sideways wind at x, positive to the right.
func (w *Wind) At(x float64) float64 { return clamp(w.at(x).air, -1.7, 1.7) }

// Up returns the vertical wind at x, positive upwards.
func (w *Wind) Up(x float64) float64 { return w.at(x).up }

func (w *Wind) lift(x float64) float64 {
	n := noise((x-w.phase*0.8)/60-w.t*0.15, 6)
	v := w.y * (1 + w.uneven*(1.6*n-0.8))
	v += w.eddy * 0.7 * (noise(x/55+w.t*0.4, 7) - 0.5)
	return clamp(v, -1.5, 1.5)
}

// air is the wind that travels: everything except pushes felt everywhere.
func (w *Wind) air(x float64) float64 {
	big := noise((x-w.phase)/75, 1)
	small := noise((x-w.phase*1.3)/19, 2)
	v := w.x*(1+w.uneven*(1.6*big-0.85)) + math.Abs(w.x)*0.35*w.uneven*(small-0.5)
	v += w.eddy * 1.1 * (noise(x/80-w.t*0.3, 4) - 0.5)
	v += 0.10 * (noise(w.t*0.35+x/90, 3) - 0.5) // air is never quite still
	for _, g := range w.gusts {
		d := (x - g.x) / g.width
		v += g.amp * smooth(0, 0.2, g.age) * math.Exp(-d*d)
	}
	return v
}

// Gust sends a front across the scene from the upwind side.
func (w *Wind) Gust(amp float64) {
	if len(w.gusts) >= 6 {
		return
	}
	g := gust{x: -90, v: 230, amp: amp * (1 - w.soft), width: 70}
	if amp < 0 {
		g.x, g.v = 320*w.scale+90, -230
	}
	w.gusts = append(w.gusts, g)
}

// Burst is a gust that is felt at x right away and runs on from there.
func (w *Wind) Burst(x, amp float64) {
	if len(w.gusts) < 6 {
		dir := math.Copysign(1, amp)
		w.gusts = append(w.gusts, gust{x: x - 45*dir, v: 200 * dir, amp: amp * (1 - w.soft), width: 75})
	}
}

// GustAt is a gust somebody asked for: it starts just upwind of x, so that it
// arrives while the finger is still on the button.
func (w *Wind) GustAt(x, amp float64) {
	if len(w.gusts) < 6 {
		dir := math.Copysign(1, amp)
		w.gusts = append(w.gusts, gust{x: x - 85*dir, v: 240 * dir, amp: amp * (1 - w.soft), width: 70})
	}
}

// Glint asks for glinting leaves of at least the given strength.
func (w *Wind) Glint(v float64) { w.rustTo = math.Max(w.rustTo, clamp(v, 0, 1)) }

// Sweep is the breeze from a mouse moving at vx pixels per second.
func (w *Wind) Sweep(x, y, vx float64) {
	if math.Abs(vx) < 60 {
		return
	}
	w.mouseX, w.mouseY = x, y
	w.mouseV = clamp(w.mouseV+vx/5500, -1.2, 1.2)
}

// mouse is that breeze at a place: a small round puff at the pointer. Only
// light things feel it fully; branches ask for mouseOnTree of it.
func (w *Wind) mouse(x, y float64) float64 {
	const reach = 16.0
	if math.Abs(w.mouseV) < 0.01 {
		return 0
	}
	x, y = (x-w.mouseX)/reach, (y-w.mouseY)/reach
	return w.mouseV * math.Exp(-x*x-y*y)
}

const mouseOnTree = 1.0

// swing wanders between -1 and 1 and spends time near both ends.
func swing(t float64, seed int64) float64 { return clamp((noise(t, seed)-0.5)*3.4, -1, 1) }
