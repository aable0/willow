package art

import (
	"math"

	"github.com/aable0/willow/internal/sim"
)

var (
	hedgehog = [2][]dot{
		beast(5,
			"...tdtd....",
			".tdSdSdt...",
			"dSdtSdSdff.",
			"SdSdSdSfkf.",
			".SNSNSwwwfk",
			"..S..S.S..."),
		beast(5,
			"...tdtd....",
			".tdSdSdt...",
			"dSdtSdSdff.",
			"SdSdSdSfkf.",
			".SNSNSwwwfk",
			"...S..S..S."),
	}
	hedgeSniffs = [2][]dot{
		beast(5,
			"...tdtd....",
			".tdSdSdt...",
			"dSdtSdSd...",
			"SdSdSdSfff.",
			".SNSNSwfkff",
			"..S..S..ssk"),
		beast(5,
			"...tdtd....",
			".tdSdSdt...",
			"dSdtSdSdff.",
			"SdSdSdSffkf",
			".SNSNSwwwff",
			"..S..S.S..k"),
	}
	hedgeball = beast(4,
		"..tdtd..",
		".tSdSdt.",
		"dSdtSdSd",
		"SdSdSdSt",
		"NSdSdSdS",
		".NSNSSN.")
)

var butterflies = [3][2]uint32{{0xf4ecd8, 0xc9b994}, {0xf2c24a, 0xc07f2c}, {0x86a9dc, 0x54709f}}

// meadowlife draws mushrooms and butterflies.
func (r *Renderer) meadowlife(w *sim.World) {
	p, night := &r.pal, r.pal.Night
	lit := func(v uint32) Color { return mix(hex(v), p.NearDark, 0.75*night+0.25*w.Storm.Power) }
	for i := range w.Meadow.Mushrooms {
		m := &w.Meadow.Mushrooms[i]
		if m.Size < 0.12 {
			continue
		}
		x, y := round(m.X), round(m.Y)
		cap, under, stem := lit(0x9a6238), lit(0x6e4326), lit(0xe6d7b8)
		if m.Red {
			cap, under = lit(0xc4452f), lit(0x8a2b22)
		}
		switch {
		case m.Size < 0.4: // a button
			r.C.Set(x, y, stem)
			r.C.Set(x, y-1, cap)
		case m.Size < 0.75:
			r.C.Set(x, y, stem)
			for k := -1; k <= 1; k++ {
				r.C.Set(x+k, y-1, cap)
			}
			r.C.Set(x+1, y-1, under)
			r.C.Set(x, y-2, cap)
		default:
			r.C.Set(x, y, stem)
			r.C.Set(x, y-1, stem)
			for k := -2; k <= 2; k++ {
				r.C.Set(x+k, y-2, cap)
			}
			for k := -1; k <= 1; k++ {
				r.C.Set(x+k, y-3, cap)
			}
			r.C.Set(x+2, y-2, under)
			r.C.Set(x+1, y-2, under)
			if m.Red {
				r.C.Set(x-1, y-2, stem)
				r.C.Set(x, y-3, stem)
			}
		}
	}
	for i := range w.Meadow.Butterflies {
		b := &w.Meadow.Butterflies[i]
		x, y, dir := round(b.X), round(b.Y), 1
		if b.Left {
			dir = -1
		}
		wing, edge, body := lit(butterflies[b.Kind][0]), lit(butterflies[b.Kind][1]), lit(0x3a2f2c)
		r.C.Set(x, y, body)
		r.C.Set(x+dir, y, body)
		switch b.Open() {
		case 0: // folded above the back
			r.C.Set(x, y-1, wing)
			r.C.Set(x, y-2, wing)
			r.C.Set(x-dir, y-2, edge)
		case 1:
			r.C.Set(x, y-1, wing)
			r.C.Set(x-dir, y-1, wing)
			r.C.Set(x-dir, y-2, wing)
			r.C.Set(x-2*dir, y-2, edge)
		default:
			r.C.Set(x, y-1, edge)
			r.C.Set(x-dir, y, wing)
			r.C.Set(x-dir, y-1, wing)
			r.C.Set(x-2*dir, y, wing)
			r.C.Set(x-2*dir, y+1, edge)
		}
	}
}

// swing draws the ropes and the seat.
func (r *Renderer) swing(w *sim.World) {
	s := &w.Swing
	if !s.On {
		return
	}
	rope, dark := r.pal.People[dye('w')], r.pal.People[dye('W')]
	rope = mix(rope, r.pal.Wood[2], 0.35)
	x, y := round(s.X), round(s.Y)
	for k, side := range [2]int{-4, 4} {
		ax, ay := round(s.AX[k]), round(s.AY[k])
		bx := x + side
		n := max(1, y-ay)
		for j := 0; j <= n; j++ {
			c := rope
			if j%4 == 3 {
				c = dark
			}
			r.C.Set(ax+round(float64((bx-ax)*j)/float64(n)), ay+j, c)
		}
		r.C.Set(ax-1, ay, dark) // the knot
		r.C.Set(ax+1, ay, dark)
	}
	seat, under := r.pal.People[dye('n')], r.pal.People[dye('N')]
	for i := -5; i <= 5; i++ {
		// The seat stays square to the ropes.
		tilt := round(-math.Sin(s.Angle) * float64(i) * 0.6)
		r.C.Set(x+i, y+tilt, seat)
		r.C.Set(x+i, y+tilt+1, under)
		if w.Snow > 0.5 && i > -5 && i < 5 && w.Visits.Who != "swing" {
			r.C.Set(x+i, y+tilt-1, r.pal.Snow[0])
		}
	}
}
