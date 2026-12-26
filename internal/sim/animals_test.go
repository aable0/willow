package sim

import (
	"math"
	"testing"
)

func runFor(w *World, secs float64, each func()) {
	for range int(secs * 30) {
		w.Step(1.0/30, w.Now, Music{})
		if each != nil {
			each()
		}
	}
}

// Every animal comes when called, does what it is there for, moves without
// jumps and goes again.
func TestAnimalsComeAndGo(t *testing.T) {
	for _, c := range []struct {
		name         string
		season, hour float64
		acts         []Act
		most         float64
	}{
		{"squirrel", 2.4, 14, []Act{Climbing, Going, Resting, Digging}, 160},
		{"owl", 1.5, 23.5, []Act{Flying, Resting}, 360},
		{"fox", 3.4, 14, []Act{Going, Resting, Digging}, 120},
	} {
		for i, seed := range []string{"462740612", "KILOSU", "REPAGEN", "1"} {
			w := visitWorld([]int{320, 384, 256, 640}[i], seed, c.season, c.hour, 0.2)
			w.P.Extras.Visitors, w.P.Extras.Wonders = false, false
			if _, err := w.Visit(c.name); err != nil {
				t.Errorf("%s on tree %s: %v", c.name, seed, err)
				continue
			}
			b, seen := w.beast(c.name), map[Act]bool{}
			var was Beast
			secs, jump := 0.0, 0.0
			for ; secs < 500 && (secs < 1 || b.On); secs += 1.0 / 30 {
				w.Step(1.0/30, w.Now, Music{})
				if b.On && was.On && was.Act == b.Act {
					jump = max(jump, math.Hypot(b.X-was.X, b.Y-was.Y))
				}
				if was = *b; b.On {
					seen[b.Act] = true
				}
			}
			for _, a := range c.acts {
				if !seen[a] {
					t.Errorf("%s on tree %s never did %d", c.name, seed, a)
				}
			}
			if secs > c.most || jump > 6 {
				t.Errorf("%s on tree %s stayed %.0f s and jumped %.1f px", c.name, seed, secs, jump)
			}
			if c.name == "fox" && len(w.Animals.Tracks) < w.W/8 {
				t.Errorf("the fox left %d tracks on %d px", len(w.Animals.Tracks), w.W)
			}
		}
	}
}

func TestNest(t *testing.T) {
	w := visitWorld(320, "462740612", 0.6, 10, 0.1)
	fed, gaped := 0, false
	was := parentAway
	runFor(w, 180, func() {
		n := &w.Animals.Nest
		if n.Parent.state == parentFeeding && was != parentFeeding {
			fed++
		}
		was = n.Parent.state
		gaped = gaped || n.Gape
	})
	n := &w.Animals.Nest
	t.Logf("fed %d times in three minutes", fed)
	if fed < 3 || fed > 14 || !gaped || n.Chicks != 3 || n.Built != 1 {
		t.Errorf("fed %d, gaped %v, %+v", fed, gaped, *n)
	}
	w.P.Time = 23.5
	runFor(w, 60, nil)
	if !n.Parent.On || n.Parent.state != parentCovering {
		t.Error("nobody covers the chicks at night")
	}
	w.P.Time, w.P.Storm = 10, true
	runFor(w, 40, nil)
	if n.Parent.state != parentCovering || n.Built != 1 {
		t.Error("nobody covers the chicks in a storm")
	}
	w.P.Storm = false
	w.Dismiss("nest")
	runFor(w, 20, nil)
	if n.Built != 0 {
		t.Error("the nest cannot be sent away")
	}
	w.Visit("nest")
	runFor(w, 20, nil)
	if n.Built != 1 {
		t.Error("the nest does not come back")
	}
	w.P.Season = 2.4
	runFor(w, 40, nil)
	if n.Built != 0 || n.Parent.On {
		t.Error("a nest in autumn")
	}
}

// They come by themselves in their time and stay away otherwise.
func TestAnimalsKnowTheirTime(t *testing.T) {
	came := func(season, hour float64, on bool) (who string) {
		w := visitWorld(320, "462740612", season, hour, 0.1)
		w.P.Extras = Extras{Animals: on}
		runFor(w, 1, nil)
		for _, n := range []string{"squirrel", "owl", "fox"} {
			w.beast(n).next = 1
		}
		runFor(w, 12, nil)
		for _, n := range []string{"squirrel", "owl", "fox"} {
			if w.beast(n).On {
				who += n
			}
		}
		if w.Animals.Nest.Built > 0 {
			who += "nest"
		}
		return who
	}
	for _, c := range []struct {
		season, hour float64
		on           bool
		want         string
	}{{0.6, 12, true, "nest"}, {1.5, 12, true, ""}, {2.4, 13, true, "squirrel"}, {2.4, 23.5, true, "owl"}, {3.4, 13, true, "fox"},
		{3.4, 23.5, true, "owlfox"}, {0.6, 12, false, ""}, {2.4, 13, false, ""}, {3.4, 23.5, false, ""}} {
		if got := came(c.season, c.hour, c.on); got != c.want {
			t.Errorf("%+v: %q came", c, got)
		}
	}
}

// Whatever changes under them, nothing breaks and they leave.
func TestAnimalsLeaveWhenThingsChange(t *testing.T) {
	for name, at := range map[string][2]float64{"squirrel": {2.4, 14}, "owl": {1.5, 23.5}, "fox": {3.4, 14}} {
		for change, do := range map[string]func(w *World){
			"dismissed": func(w *World) { w.Dismiss(name) },
			"all sent":  func(w *World) { w.Visit("none") },
			"storm":     func(w *World) { w.P.Storm = true },
			"new tree":  func(w *World) { w.Tree = visitWorld(320, "KILOSU", at[0], at[1], 0).Tree },
			"sapling":   func(w *World) { w.Tree.SetMature(0.05, 0.1, w.Foliage()) },
			"summer":    func(w *World) { w.P.Season, w.P.Time = 1.5, 12 },
		} {
			for _, secs := range []float64{0.5, 4, 9, 20} {
				w := visitWorld(320, "462740612", at[0], at[1], 0.2)
				w.Visit(name)
				runFor(w, secs, nil)
				do(w)
				gone := false
				runFor(w, 45, func() { gone = gone || !w.beast(name).On })
				leaves := change != "new tree" && !(change == "summer" && name == "squirrel") && !(change == "sapling" && name == "fox")
				if leaves && !gone {
					t.Errorf("%s, %s after %.1f s: still here", name, change, secs)
				}
			}
		}
	}
	w := visitWorld(320, "462740612", 1.5, 23.5, 0)
	w.Visit("owl")
	runFor(w, 15, nil)
	o := &w.Animals.Owl
	w.Scare(o.X+3, o.Y-6, 14)
	runFor(w, 15, nil)
	if o.On {
		t.Error("the owl does not mind the mouse")
	}
}
