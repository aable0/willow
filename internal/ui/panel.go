package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/sim"
)

type Action int

const (
	None Action = iota
	Replant
	Save
	Next
	Gust
	Startle
	Call    // Panel.Guest, or somebody if that is empty
	Dismiss // Panel.Guest, or whoever is here
	Close
)

// Status is what the panel shows besides the settings.
type Status struct {
	Season, Hour float64
	Tree         string // the seed of the current tree
	Kept         bool   // it is a favourite
	KeptCount    int
	Heard        bool // music is playing
	Energy       float64
	Beat         float64   // 1 on the beat, fading
	Parts        sim.Parts // which instruments are heard
	Note         float64   // 1 when a new note starts, fading; the same for:
	Snare        float64
	Period       float64 // seconds per beat
	Held         bool    // the drums pause and the beat is counted on
	WindX, WindY float64 // wind at the tree right now
	Guests       []sim.Guest
	Welcoming    bool // the weather lets people come
}

type Panel struct {
	Open  bool
	Page  int
	Guest string                        // whom the last Call or Dismiss was about
	held  func(p *sim.Params, x, y int) // what the pressed mouse is dragging
	hx    int
	hy    int
}

func New() *Panel { return &Panel{hx: -1, hy: -1} }

var (
	ink    = art.Hex(0x1e2226)
	inkUp  = art.Hex(0x2c3236)
	edge   = art.Hex(0x4b524f)
	track  = art.Hex(0x59615c)
	cream  = art.Hex(0xe8dfc4)
	faded  = art.Hex(0x9a9b8a)
	accent = art.Hex(0xdf9c3c)
	leaf   = art.Hex(0x779b49)
	sky    = art.Hex(0x6ba6b9)
)

const (
	panelW = 132
	panelH = 103
	tabH   = 9  // of one row of tabs
	topY   = 14 // clears a status bar
	left   = 5
	slideX = 40
	slideW = 65
)

type rect struct{ x, y, w, h int }

func (r rect) has(x, y int) bool { return x >= r.x && y >= r.y && x < r.x+r.w && y < r.y+r.h }

// A widget draws itself and says what a press does. Positions are absolute.
type widget struct {
	r     rect
	draw  func(c *art.Canvas, hover bool)
	press func(p *sim.Params, x, y int) Action
	drag  func(p *sim.Params, x, y int)
}

var pages = [9]string{"WIND", "TREE", "GRASS", "SKY", "BIRDS", "MUSIC", "FX", "VISITORS", "MORE"}

const secondRow = 5 // the first page whose tab is in the second row

// guestLabels are names that do not fit their buttons or say too little.
var guestLabels = map[string]string{"otgw": "WIRT+GREG", "newyear": "NEW YEAR", "photographer": "CAMERA", "hedgehog": "HEDGEHOG"}

var effectLabels = map[string]string{"beams": "LIGHT BEAMS", "halo": "HALO", "edge": "EDGE LIGHT", "haze": "HOT AIR", "corners": "DARK CORNERS"}

func bounds(c *art.Canvas) rect { return rect{c.W - panelW - 6, topY, panelW, panelH} }

func pct(v float64) string { return fmt.Sprintf("%d%%", int(math.Round(v*100))) }

func slider(b rect, row int, label string, v, lo, hi float64, text string, snap []float64, set func(p *sim.Params, v float64)) widget {
	y := b.y + 14 + row*10
	x0 := b.x + slideX
	move := func(p *sim.Params, x, _ int) {
		f := math.Max(0, math.Min(1, float64(x-x0)/(slideW-1)))
		n := lo + f*(hi-lo)
		for _, s := range snap {
			if math.Abs(n-s) < (hi-lo)*0.035 {
				n = s
			}
		}
		set(p, n)
	}
	return widget{
		r: rect{x0 - 3, y, slideW + 6, 9},
		draw: func(c *art.Canvas, hover bool) {
			Text(c, b.x+left, y+2, label, cream)
			c.Rect(x0, y+4, slideW, 1, track)
			for _, s := range snap {
				c.Set(x0+int((s-lo)/(hi-lo)*(slideW-1)+0.5), y+5, track)
			}
			k := x0 + int(math.Round((v-lo)/(hi-lo)*(slideW-1)))
			k = max(x0+1, min(k, x0+slideW-2))
			c.Rect(k-1, y+2, 3, 5, accent)
			Text(c, b.x+b.w-4-textWidth(text), y+2, text, faded)
		},
		drag: move,
	}
}

func button(r rect, label string, on bool, do func(p *sim.Params) Action) widget {
	return widget{
		r: r,
		draw: func(c *art.Canvas, hover bool) {
			fill, col := inkUp, cream
			if on {
				fill, col = leaf, ink
			} else if hover {
				fill = edge
			}
			c.Rect(r.x, r.y, r.w, r.h, fill)
			Text(c, r.x+(r.w-textWidth(label)+1)/2, r.y+2, label, col)
		},
		press: func(p *sim.Params, _, _ int) Action { return do(p) },
	}
}

func act(a Action) func(*sim.Params) Action { return func(*sim.Params) Action { return a } }

func label(x, y int, s string, col art.Color) widget {
	return widget{draw: func(c *art.Canvas, _ bool) { Text(c, x, y, s, col) }}
}

func (pn *Panel) widgets(c *art.Canvas, p *sim.Params, s Status) []widget {
	b := bounds(c)
	var ws []widget
	x := b.x + 1
	for i, name := range pages {
		if i == secondRow {
			x = b.x + 1
		}
		w, x0, y0 := textWidth(name)+3, x, b.y+1+i/secondRow*tabH
		ws = append(ws, widget{r: rect{x0, y0, w, tabH}, draw: func(c *art.Canvas, hover bool) {
			col := faded
			if i == pn.Page {
				c.Rect(x0, y0, w, tabH, ink)
				col = cream
			} else if hover {
				col = cream
			}
			Text(c, x0+2, y0+2, name, col)
		}, press: func(*sim.Params, int, int) Action { pn.Page = i; return None }})
		x += w
	}
	ws = append(ws, widget{r: rect{b.x + b.w - 8, b.y + 1, 7, tabH}, draw: func(c *art.Canvas, _ bool) {
		Text(c, b.x+b.w-5, b.y+3, "X", faded)
	}, press: func(*sim.Params, int, int) Action { return Close }})

	b.y += tabH // the pages know nothing of the second row
	at := func(row int) int { return b.y + 15 + row*10 }
	l := b.x + left
	half := func(i, y int) rect { return rect{l + i%2*62, y + i/2*11, 60, 9} }
	third := func(i, y int) rect { return rect{l + i%3*42, y + i/3*11, 38, 9} }
	add := func(w ...widget) { ws = append(ws, w...) }
	switch pn.Page {
	case 0:
		add(windPad(rect{l, b.y + 15, 79, 41}, p, s))
		rx := l + 83
		add(label(rx, b.y+16, "DRAG THE", faded), label(rx, b.y+22, "DOT", faded))
		add(button(rect{rx, b.y + 32, 38, 9}, "CALM", false, func(p *sim.Params) Action { p.Wind, p.Lift, p.Storm = 0, 0, false; return None }))
		add(button(rect{rx, b.y + 44, 38, 9}, "GUST!", false, act(Gust)))
		add(slider(b, 5, "SHIFT", p.Shift, 0, 1, pct(p.Shift), nil, func(p *sim.Params, v float64) { p.Shift = v }))
		add(slider(b, 6, "GUSTS", p.Gusts, 0, 1, pct(p.Gusts), nil, func(p *sim.Params, v float64) { p.Gusts = v }))
		add(button(rect{l, b.y + 83, 122, 9}, "STORM", p.Storm, func(p *sim.Params) Action { p.Storm = !p.Storm; return None }))
	case 1:
		grow := pct(p.Growth)
		if p.Growth < 0.02 {
			grow = "STOP"
		}
		add(slider(b, 0, "LEAVES", p.Leaves, 0, 1, pct(p.Leaves), nil, func(p *sim.Params, v float64) { p.Leaves = v }))
		add(slider(b, 1, "HEIGHT", p.Height, 0, 1, pct(p.Height), nil, func(p *sim.Params, v float64) { p.Height = v }))
		add(slider(b, 2, "GRAVITY", p.Gravity, -1, 2, fmt.Sprintf("%.1f", p.Gravity), []float64{0, 1}, func(p *sim.Params, v float64) { p.Gravity = v }))
		add(slider(b, 3, "GROWTH", p.Growth, 0, 1, grow, nil, func(p *sim.Params, v float64) { p.Growth = v }))
		save := "KEEP IT"
		if s.Kept {
			save = "KEPT"
		}
		add(button(rect{l, at(4) + 2, 122, 10}, "PLANT A NEW TREE", false, act(Replant)))
		add(button(rect{l, at(5) + 5, 60, 10}, save, s.Kept, act(Save)))
		if s.KeptCount > 0 {
			add(button(rect{l + 62, at(5) + 5, 60, 10}, fmt.Sprintf("NEXT OF %d", s.KeptCount), false, act(Next)))
		}
		add(label(l, b.y+83, "SEED", faded), label(l+20, b.y+83, s.Tree, cream))
	case 2:
		t := &p.Turf
		for i, g := range []struct {
			name string
			v    float64
			get  func(t *sim.Turf) *float64
		}{
			{"DENSITY", t.Density, func(t *sim.Turf) *float64 { return &t.Density }},
			{"HEIGHT", t.Height, func(t *sim.Turf) *float64 { return &t.Height }},
			{"MOTION", t.Motion, func(t *sim.Turf) *float64 { return &t.Motion }},
			{"PATCHES", t.Patches, func(t *sim.Turf) *float64 { return &t.Patches }},
			{"FLOWERS", t.Flowers, func(t *sim.Turf) *float64 { return &t.Flowers }},
		} {
			add(slider(b, i, g.name, g.v, 0, 1, pct(g.v), []float64{0.5}, func(p *sim.Params, v float64) { *g.get(&p.Turf) = v }))
		}
		if s.Season > 1.7 || s.Season < 0.15 {
			add(label(l, b.y+66, "FLOWERS COME BACK IN SPRING", faded))
		}
		add(button(rect{l, b.y + 76, 122, 10}, "THE USUAL MEADOW", *t == sim.Meadow, func(p *sim.Params) Action { p.Turf = sim.Meadow; return None }))
	case 3:
		season := [4]string{"SPR", "SUM", "AUT", "WIN"}[int(s.Season)&3]
		add(slider(b, 0, "SEASON", s.Season, 0, 3.99, season, nil, func(p *sim.Params, v float64) { p.Season, p.SeasonAuto = v, false }))
		add(slider(b, 1, "TIME", s.Hour, 0, 23.98, fmt.Sprintf("%02d:%02d", int(s.Hour), int(s.Hour*60)%60), nil, func(p *sim.Params, v float64) { p.Time, p.TimeAuto = v, false }))
		add(button(rect{l, at(2) + 1, 60, 9}, "REAL SEASON", p.SeasonAuto, func(p *sim.Params) Action {
			p.Season, p.SeasonAuto = s.Season, !p.SeasonAuto
			return None
		}))
		add(button(rect{l + 62, at(2) + 1, 60, 9}, "REAL TIME", p.TimeAuto, func(p *sim.Params) Action {
			p.Time, p.TimeAuto = s.Hour, !p.TimeAuto
			return None
		}))
		add(button(rect{l, at(3) + 3, 122, 9}, "FAST YEAR", p.Cycle, func(p *sim.Params) Action { p.Cycle = !p.Cycle; return None }))
		wet := "RAIN"
		if s.Season > 2.9 || s.Season < 0.08 {
			wet = "SNOW"
		}
		add(label(l, at(5)-2, "WEATHER", cream))
		for i, n := range [3]string{"AUTO", "CLEAR", wet} {
			w := sim.Weather(i)
			add(button(rect{l + i*42, at(5) + 6, 38, 9}, n, p.Weather == w, func(p *sim.Params) Action { p.Weather = w; return None }))
		}
	case 4:
		many := pct(p.Birds)
		if p.Birds <= 0.02 {
			many = "NONE"
		}
		add(slider(b, 0, "HOW MANY", p.Birds, 0, 1, many, nil, func(p *sim.Params, v float64) { p.Birds = v }))
		add(slider(b, 1, "TOGETHER", p.Flock, 0, 1, pct(p.Flock), nil, func(p *sim.Params, v float64) { p.Flock = v }))
		add(slider(b, 2, "RESTING", p.Perch, 0, 1, pct(p.Perch), nil, func(p *sim.Params, v float64) { p.Perch = v }))
		add(button(rect{l, at(3) + 4, 122, 10}, "STARTLE THEM", false, act(Startle)))
	case 5:
		name := "START LISTENING"
		if p.Music {
			name = "LISTENING"
			if !s.Heard {
				name = "NOTHING IS PLAYING"
			}
		}
		add(button(rect{l, b.y + 14, 122, 9}, name, p.Music, func(p *sim.Params) Action { p.Music = !p.Music; return None }))
		beat := "BEAT"
		if s.Heard && s.Period > 0 {
			beat = fmt.Sprintf("BEAT %d", int(math.Round(60/s.Period)))
			if s.Held { // the drums pause, the tree counts on in half-time
				beat = fmt.Sprintf("HOLD %d", int(math.Round(60/s.Period)))
			}
		}
		on := p.Music && s.Heard
		add(meter(l, b.y+26, beat, "WIND", s.Energy, accent, on))
		q := s.Parts
		add(lamp(l, b.y+34, "KICK", "SWAY", q.Kick, s.Beat, leaf, on), lamp(l+62, b.y+34, "HATS", "GLINT", q.Hats, 0, sky, on))
		add(lamp(l, b.y+41, "SNARE", "SHAKE", q.Snare, s.Snare, leaf, on), lamp(l+62, b.y+41, "NOTES", "GRASS", q.Melody, s.Note, sky, on))
		add(lamp(l, b.y+48, "BASS", "LEAN", q.Bass, 0, leaf, on), lamp(l+62, b.y+48, "PADS", "BREEZE", q.Pads, 0, sky, on))
		add(slider(b, 4, "SWAY", p.Dance, 0, 1, pct(p.Dance), nil, func(p *sim.Params, v float64) { p.Dance = v }))
		add(slider(b, 5, "DELAY", p.Delay, 0, 0.6, fmt.Sprintf(".%02dS", int(math.Round(p.Delay*100))), nil, func(p *sim.Params, v float64) { p.Delay = v }))
		add(label(l, b.y+76, "DELAY: RAISE IT IF THE", faded), label(l, b.y+82, "TREE MOVES TOO EARLY", faded))
	case 6:
		e := &p.Effects
		for i, name := range sim.EffectNames {
			add(button(half(i, b.y+14), effectLabels[name], *e.Get(name), func(p *sim.Params) Action {
				v := p.Effects.Get(name)
				*v = !*v
				return None
			}))
		}
		add(button(half(5, b.y+14), "ALL OFF", *e == (sim.Effects{}), func(p *sim.Params) Action { p.Effects = sim.Effects{}; return None }))
		for i, name := range sim.Looks {
			title := strings.ToUpper(name)
			if name == "" {
				title = "COLOURS"
			}
			add(button(third(i, b.y+50), title, e.Look == name, func(p *sim.Params) Action { p.Effects.Look = name; return None }))
		}
		for i, title := range [3]string{"PIXELS", "GRID", "SCANLINES"} {
			add(button(third(i, b.y+75), title, e.Screen == sim.Screens[i], func(p *sim.Params) Action { p.Effects.Screen = sim.Screens[i]; return None }))
		}
	case 8:
		for i, m := range sim.Moods {
			add(button(rect{l + i%2*62, b.y + 14 + i/2*10, 60, 9}, strings.ToUpper(string(m)), p.Mood == m, func(p *sim.Params) Action {
				if p.Mood == m { // a second press switches it off
					p.Mood = ""
				} else {
					p.Mood = m
				}
				return None
			}))
		}
		// The mouse and the extras are twelve switches.
		ten := func(i int) rect { return rect{l + i%3*42, b.y + 37 + i/3*10, 38, 9} }
		add(button(ten(0), "MOUSE", p.Mouse, func(p *sim.Params) Action { p.Mouse = !p.Mouse; return None }))
		for i, name := range sim.ExtraNames {
			add(button(ten(i+1), strings.ToUpper(name), *p.Extras.Get(name), func(p *sim.Params) Action {
				e := p.Extras.Get(name)
				*e = !*e
				return None
			}))
		}
		add(button(rect{l, b.y + 81, 122, 9}, "EASY ON THE EYES", p.Gentle, func(p *sim.Params) Action { p.Gentle = !p.Gentle; return None }))
	case 7:
		say, busy := "PRESS A NAME TO CALL THEM", false
		for _, g := range s.Guests {
			busy = busy || (g.Here || g.Coming) && g.Name != "train" // it stops for nobody
			switch title := strings.ToUpper(g.Title); {
			case g.Coming:
				say = "THEY ARE ON THEIR WAY"
			case g.Here && say[0] == 'P':
				say = title
			}
		}
		for i, g := range s.Guests {
			r := rect{l + i%3*42, b.y + 13 + i/3*10, 38, 9}
			if r.has(pn.hx, pn.hy) {
				if say = strings.ToUpper(g.Title); g.Why != "" {
					say = strings.ToUpper(g.Why)
				}
			}
			add(guest(r, g, func() Action {
				pn.Guest = g.Name
				if g.Here || g.Coming {
					return Dismiss
				}
				return Call
			}))
		}
		add(label(l, b.y+75, say, faded))
		do, text := Call, "SURPRISE ME"
		if busy {
			do, text = Dismiss, "SEND EVERYBODY HOME"
		} else if !s.Welcoming {
			text = "NOBODY COMES IN THIS WEATHER"
		}
		add(button(rect{l, b.y + 83, 122, 9}, text, false, func(*sim.Params) Action { pn.Guest = ""; return do }))
	}
	return ws
}

// guest is the button of somebody who can be called: green while they are
// here, orange while they are on their way, dim when they cannot come.
func guest(r rect, g sim.Guest, do func() Action) widget {
	name, ok := guestLabels[g.Name]
	if !ok {
		name = strings.ToUpper(g.Name)
	}
	w := button(r, name, g.Here, func(*sim.Params) Action { return do() })
	if g.Coming || g.Why != "" {
		w.draw = func(c *art.Canvas, _ bool) {
			fill, col := inkUp, track
			if g.Coming {
				fill, col = accent, ink
			}
			c.Rect(r.x, r.y, r.w, r.h, fill)
			Text(c, r.x+(r.w-textWidth(name)+1)/2, r.y+2, name, col)
		}
	}
	return w
}

// meter shows one link between the music and the scene: heard, bar, effect.
func meter(x, y int, from, to string, v float64, col art.Color, on bool) widget {
	return widget{draw: func(c *art.Canvas, _ bool) {
		tc := cream
		if !on {
			tc, v = track, 0
		}
		Text(c, x, y, from, tc)
		c.Rect(x+35, y+1, 48, 3, inkUp)
		c.Rect(x+35, y+1, int(math.Round(math.Max(0, math.Min(1, v))*48)), 3, col)
		Text(c, x+86, y, ">", faded)
		Text(c, x+92, y, to, tc)
	}}
}

// lamp shows whether one part of the band is heard, and what it moves. It is
// lit while the part plays and bright on its hits.
func lamp(x, y int, part, effect string, v, hit float64, col art.Color, on bool) widget {
	return widget{draw: func(c *art.Canvas, _ bool) {
		c.Rect(x, y, 5, 5, inkUp)
		tc := track
		if on && v > 0.15 {
			tc = cream
			if hit > 0.55 {
				c.Rect(x, y, 5, 5, cream)
			} else {
				c.Rect(x, y, 5, 5, col)
			}
		}
		Text(c, x+8, y, part, tc)
		Text(c, x+31, y, effect, faded)
	}}
}

// windPad sets direction and strength together. The orange dot is the setting;
// the pale streak shows the wind at the tree right now.
func windPad(r rect, p *sim.Params, s Status) widget {
	cx, cy := r.x+r.w/2, r.y+r.h/2
	rx, ry := float64(r.w/2-3), float64(r.h/2-3)
	return widget{
		r: r,
		draw: func(c *art.Canvas, _ bool) {
			c.Rect(r.x, r.y, r.w, r.h, edge)
			c.Rect(r.x+1, r.y+1, r.w-2, r.h-2, inkUp)
			for i := r.x + 3; i < r.x+r.w-3; i += 3 {
				c.Set(i, cy, track)
			}
			for j := r.y + 2; j < r.y+r.h-2; j += 3 {
				c.Set(cx, j, track)
			}
			lim := func(v float64) float64 { return math.Max(-1, math.Min(1, v)) }
			c.Line(cx, cy, cx+int(lim(s.WindX)*rx), cy-int(lim(s.WindY)*ry), sky)
			x, y := cx+int(math.Round(p.Wind*rx)), cy-int(math.Round(p.Lift*ry))
			c.Rect(x-1, y-1, 3, 3, accent)
		},
		drag: func(p *sim.Params, x, y int) {
			f := func(v float64) float64 {
				v = math.Max(-1, math.Min(1, v))
				if math.Abs(v) < 0.09 {
					return 0
				}
				return v
			}
			p.Wind, p.Lift = f(float64(x-cx)/rx), f(float64(cy-y)/ry)
		},
	}
}

func (pn *Panel) Draw(c *art.Canvas, p *sim.Params, s Status) {
	if !pn.Open {
		return
	}
	b := bounds(c)
	c.Rect(b.x, b.y, b.w, b.h, edge)
	c.Rect(b.x+1, b.y+1, b.w-2, b.h-2, ink)
	c.Rect(b.x+1, b.y+1, b.w-2, 2*tabH, inkUp)
	for _, w := range pn.widgets(c, p, s) {
		w.draw(c, w.r.has(pn.hx, pn.hy))
	}
}

// Contains reports whether a canvas point is on the open panel.
func (pn *Panel) Contains(c *art.Canvas, x, y int) bool { return pn.Open && bounds(c).has(x, y) }

func (pn *Panel) Press(c *art.Canvas, p *sim.Params, s Status, x, y int) Action {
	for _, w := range pn.widgets(c, p, s) {
		if !w.r.has(x, y) {
			continue
		}
		if w.drag != nil {
			pn.held = w.drag
			w.drag(p, x, y)
			return None
		}
		if w.press != nil {
			return w.press(p, x, y)
		}
	}
	return None
}

// Move handles hovering and dragging. It reports whether a drag is under way.
func (pn *Panel) Move(p *sim.Params, x, y int) bool {
	pn.hx, pn.hy = x, y
	if pn.held == nil {
		return false
	}
	pn.held(p, x, y)
	return true
}

func (pn *Panel) Release() { pn.held = nil }
func (pn *Panel) Leave()   { pn.hx, pn.hy = -1, -1 }
