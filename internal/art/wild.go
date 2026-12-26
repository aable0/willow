package art

import (
	"math"

	"github.com/aable0/willow/internal/sim"
)

// The extras in sim.Wild. They are drawn the way everything else is: whole
// pixels, flat colours, no glow.

var goose = [3][3][2]int{
	{{-1, -1}, {0, 0}, {1, -1}},
	{{-1, 0}, {0, 0}, {1, 0}},
	{{-1, 1}, {0, 0}, {1, 1}},
}

// wildBehind draws what passes behind the tree.
func (r *Renderer) wildBehind(w *sim.World) {
	c, p, v := r.C, &r.pal, &w.Wild
	r.lightning(w)
	r.stormClouds(w)
	r.fireworks(w)
	r.villageLife(w)
	for i := range v.Meteors {
		m := &v.Meteors[i]
		for k := m.Tail; k >= 0; k-- {
			col := mix(p.Sky[0], p.Star, 0.35)
			if k < m.Tail/4 {
				col = p.Star
			} else if k < m.Tail*3/5 {
				col = mix(p.Sky[0], p.Star, 0.65)
			}
			c.Set(round(m.X+m.DX*float64(k)), round(m.Y+m.DY*float64(k)), col)
		}
	}
	if len(v.Geese) > 0 {
		col := mix(p.NearDark, p.Wood[0], 0.65)
		for i := range v.Geese {
			g := &v.Geese[i]
			for _, d := range goose[g.Wing] {
				c.Set(round(g.X)+d[0], round(g.Y)+d[1], col)
			}
		}
	}
	r.farVisitors(w)
	if v.Mist > 0.03 {
		r.mist(w)
	}
}

// mist lies in the valley in long flat wisps, thinned by the ordered dither.
func (r *Renderer) mist(w *sim.World) {
	c, p, v := r.C, &r.pal, &w.Wild
	const wisp, above, below = 3, 21, 9 // rows
	thin, thick := mix(p.Sky[4], p.Cloud[1], 0.35), mix(p.Sky[4], p.Cloud[0], 0.7)
	mid := int(float64(c.H) * 0.80)
	for row := -above; row < below; row += wisp {
		u := float64(row) / above
		if row > 0 {
			u = float64(row) / below
		}
		dense := v.Mist * (1 - u*u) * 1.9
		drift := v.MistX*(1+0.25*float64(row&1)) + float64(row)*37
		for x := 0; x < c.W; x++ {
			d := dense * smooth(0.25, 0.8, softNoise((float64(x)-drift)/58))
			if d < 0.03 {
				continue
			}
			for k := 0; k < wisp; k++ {
				y := mid + row + k
				if y >= r.ridge[x] { // the near hill stands out of it
					break
				}
				if t := dither(x, y); d > t {
					col := thin
					if d-0.7 > t {
						col = thick
					}
					c.Set(x, y, col)
				}
			}
		}
	}
}

// wildInFront draws what passes in front of the tree.
func (r *Renderer) wildInFront(w *sim.World) {
	c, p, v := r.C, &r.pal, &w.Wild
	for i := range v.Fireflies {
		f := &v.Fireflies[i]
		switch f.Light() {
		case 2:
			c.Set(round(f.X), round(f.Y), hex(0xEAF27C))
		case 1:
			c.Set(round(f.X), round(f.Y), hex(0x93A653))
		}
	}
	for i := range v.Seeds {
		s := &v.Seeds[i]
		x, y := round(s.X), round(s.Y)
		c.Set(x, y, p.Snow[0])
		c.Set(x-s.Tilt(), y+1, mix(p.Snow[0], p.NearDark, 0.6))
	}
	for i := range v.Splashes {
		s := &v.Splashes[i]
		x, y, out := round(s.X), round(s.Y), 1
		if s.Age > 0.5 {
			out = 2
		} else {
			c.Set(x, y, p.Rain)
		}
		c.Set(x-out, y-out+int(math.Floor(s.Age*1.5)), p.Rain)
		c.Set(x+out, y-out+int(math.Floor(s.Age*1.5)), p.Rain)
	}
}
