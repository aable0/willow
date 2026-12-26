package ui

import (
	"maps"
	"testing"
	"time"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/sim"
)

func guests() []sim.Guest {
	w := sim.NewWorld(320, 200, sim.DefaultParams(), 1, time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC))
	return w.Guests()
}

func TestCallingFromThePanel(t *testing.T) {
	c := art.NewCanvas(320, 200)
	pn := New()
	pn.Open, pn.Page = true, 7
	p := sim.DefaultParams()
	s := Status{Guests: []sim.Guest{{Name: "kite"}, {Name: "otgw", Here: true}, {Name: "wish", Coming: true}, {Name: "aliens", Why: "too bright"}}}
	seen := map[string]Action{}
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			pn.Guest = "?"
			if a := pn.Press(c, &p, s, x, y); a == Call || a == Dismiss {
				seen[pn.Guest] = a
			}
			pn.Page = 7
		}
	}
	want := map[string]Action{"kite": Call, "otgw": Dismiss, "wish": Dismiss, "aliens": Call, "": Dismiss}
	if !maps.Equal(seen, want) {
		t.Errorf("got %v, want %v", seen, want)
	}
}

func TestEveryWidgetFitsAndNoneOverlap(t *testing.T) {
	c := art.NewCanvas(320, 200)
	b := bounds(c)
	for page := range pages {
		pn := New()
		pn.Page = page
		p := sim.DefaultParams()
		var rs []rect
		for _, w := range pn.widgets(c, &p, Status{Tree: "WWWWWWWWWWWWWWWW", KeptCount: 3, Heard: true, Season: 2.5, Guests: guests()}) {
			if w.r.w == 0 {
				continue
			}
			if w.r.x < b.x || w.r.y < b.y || w.r.x+w.r.w > b.x+b.w || w.r.y+w.r.h > b.y+b.h {
				t.Errorf("%s: %+v leaves the panel", pages[page], w.r)
			}
			for _, o := range rs {
				if o.x < w.r.x+w.r.w && w.r.x < o.x+o.w && o.y < w.r.y+w.r.h && w.r.y < o.y+o.h {
					t.Errorf("%s: %+v overlaps %+v", pages[page], w.r, o)
				}
			}
			rs = append(rs, w.r)
		}
	}
}

func TestWindPadDragsInEveryDirection(t *testing.T) {
	c := art.NewCanvas(320, 200)
	b := bounds(c)
	pn := New()
	pn.Open = true
	p := sim.DefaultParams()
	pn.Press(c, &p, Status{}, b.x+10, b.y+tabH+20) // upper left of the pad
	if p.Wind >= 0 || p.Lift <= 0 {
		t.Errorf("wind %.2f lift %.2f, want left and up", p.Wind, p.Lift)
	}
	if !pn.Move(&p, b.x+300, b.y+300) || p.Wind != 1 || p.Lift != -1 {
		t.Errorf("wind %.2f lift %.2f, want full right and down", p.Wind, p.Lift)
	}
	pn.Release()
	if pn.Move(&p, b.x, b.y) {
		t.Error("still dragging after release")
	}
}
