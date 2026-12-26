package sim

import (
	"testing"
	"time"
)

// The real night, minute by minute, for somebody who has set the clock to an
// autumn evening and has a picnic going on.
func TestNewYearsEve(t *testing.T) {
	w := visitWorld(320, "1", 2.43, 18.7, 0.1)
	w.P.Weather = WeatherWet
	now := time.Date(2026, 12, 31, 11, 58, 0, 0, time.Local)
	run := func(until time.Time, each func()) {
		for now.Before(until) {
			now = now.Add(time.Second / 20)
			w.Step(0.05, now, Music{})
			if each != nil {
				each()
			}
		}
	}
	at := func(day, h, m int) time.Time { return time.Date(2026, 12, day, h, m, 0, 0, time.Local) }
	skip := func(to time.Time) { now = to } // nothing happens in between
	run(at(31, 11, 59), nil)
	if len(w.NewYear.Lanterns) > 0 {
		t.Fatal("lanterns in the morning")
	}
	run(at(31, 12, 2), nil)
	hung := len(w.NewYear.Lanterns)
	t.Logf("%d lanterns", hung)
	if hung < 6 || hung > 11 {
		t.Errorf("%d lanterns", hung)
	}
	for i := range w.NewYear.Lanterns {
		if l := &w.NewYear.Lanterns[i]; l.Light < 1 { // it is dusk in the scene
			t.Errorf("lantern %d is off at dusk", i)
		}
	}
	w.P.Weather = WeatherAuto
	skip(at(31, 23, 48))
	run(at(31, 23, 49), nil)
	w.Visit("picnic")
	run(at(31, 23, 50), nil)
	if w.Visits.Who != "picnic" || w.NewYear.night {
		t.Fatalf("%q at ten to, night %v", w.Visits.Who, w.NewYear.night)
	}
	w.P.Weather = WeatherWet
	run(at(31, 23, 59), nil)
	if w.Visits.Who != "newyear" || len(w.Visits.People) != 2 {
		t.Errorf("a minute before midnight %q is here with %d people", w.Visits.Who, len(w.Visits.People))
	}
	if w.Hour < 23.9 || w.Wet > 0.05 || w.Daylight() > 0.01 {
		t.Errorf("a minute before midnight: hour %.2f, wet %.2f", w.Hour, w.Wet)
	}
	run(at(31, 23, 60), func() {
		if len(w.NewYear.Rockets) > 0 && now.Before(at(31, 24, 0)) {
			t.Fatal("fireworks before midnight")
		}
	})
	most, first, cheered := 0, time.Time{}, false
	run(at(31, 24, 6), func() {
		if n := len(w.NewYear.Rockets); n > most {
			if most = n; first.IsZero() {
				first = now
			}
		}
		for _, f := range w.Visits.People {
			cheered = cheered || f.Pose == Cheer
		}
	})
	t.Logf("first rocket at %v, at most %d at once", first.Format("15:04:05"), most)
	if first.Sub(at(31, 24, 0)) > 3*time.Second || most < 3 || most > 12 || !cheered {
		t.Errorf("first rocket %v, at most %d, cheered %v", first, most, cheered)
	}
	run(at(31, 24, 11), nil)
	if w.Visits.Who != "" || len(w.NewYear.Rockets) > 0 {
		t.Errorf("eleven past: %q is here, %d rockets", w.Visits.Who, len(w.NewYear.Rockets))
	}
	if w.Hour < 18.6 || w.Hour > 18.8 {
		t.Errorf("the clock did not go back: %.2f", w.Hour)
	}
	if len(w.NewYear.Lanterns) != hung {
		t.Error("the lanterns are gone already")
	}
	skip(at(31, 31, 59))
	run(at(31, 32, 2), nil)
	if len(w.NewYear.Lanterns) > 0 {
		t.Error("lanterns on New Year's Day")
	}
}

func TestCalledNewYear(t *testing.T) {
	w := visitWorld(320, "42", 1.5, 14, 0.2)
	run := func(secs int, each func()) {
		for range secs * 30 {
			w.Step(1.0/30, w.Now.Add(time.Second/30), Music{})
			if each != nil {
				each()
			}
		}
	}
	for _, sentAway := range []bool{false, true} {
		if _, err := w.Visit("newyear"); err != nil {
			t.Fatal(err)
		}
		rockets := 0
		run(60, func() { rockets = max(rockets, len(w.NewYear.Rockets)) })
		if rockets < 2 || w.Daylight() > 0.01 || len(w.NewYear.Lanterns) < 5 {
			t.Errorf("after a minute: %d rockets, daylight %.2f, %d lanterns", rockets, w.Daylight(), len(w.NewYear.Lanterns))
		}
		if sentAway {
			w.Visit("none")
			run(50, nil)
		} else {
			run(100, nil)
		}
		if n := &w.NewYear; w.Visits.Who != "" || len(n.Rockets)+len(n.Lanterns) > 0 || w.Hour < 13.9 || w.Hour > 14.1 {
			t.Errorf("sent away %v: %q is here, %d rockets, %d lanterns, hour %.1f", sentAway, w.Visits.Who, len(n.Rockets), len(n.Lanterns), w.Hour)
		}
	}
	w.P.Cycle = true
	if _, err := w.Visit("newyear"); err == nil {
		t.Error("New Year in a fast year")
	}
}

func TestVillage(t *testing.T) {
	w := visitWorld(320, "1", 3.3, 12, 0)
	lit := func(hour float64) (n int) {
		w.Hour = hour
		for i := range 40 {
			if w.WindowLit(i) {
				n++
			}
		}
		return n
	}
	_, set := SunTimes(3.3)
	noon, dusk, evening, night := lit(12), lit(set-0.1), lit(20), lit(3)
	t.Logf("windows lit of 40: noon %d, dusk %d, evening %d, night %d", noon, dusk, evening, night)
	if noon != 0 || dusk < 10 || dusk > 32 || evening != 40 || night > 6 {
		t.Error("the village keeps odd hours")
	}
	w = visitWorld(320, "1", 3.3, 12, 0)
	trains, on := 0, false
	for range 30 * 60 * 60 {
		w.Step(1.0/30, w.Now, Music{})
		if w.Train.On && !on {
			trains++
		}
		on = w.Train.On
	}
	t.Logf("%d trains in an hour", trains)
	if trains < 3 || trains > 12 {
		t.Errorf("%d trains in an hour", trains)
	}
}
