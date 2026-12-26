// Package sim holds everything that moves: wind, the tree, leaves, weather and
// birds. It knows nothing about colours or windows.
//
// World coordinates are canvas pixels with y pointing down.
package sim

import (
	"math"
	"slices"
	"time"
)

type Weather int

const (
	WeatherAuto Weather = iota
	WeatherClear
	WeatherWet // rain, or snow in winter
)

// Params are the user's settings.
type Params struct {
	Wind       float64 `json:"wind"`    // -1..1, left to right
	Lift       float64 `json:"lift"`    // -1..1, down to up
	Shift      float64 `json:"shift"`   // 0 blows one way .. 1 swings every way
	Gusts      float64 `json:"gusts"`   // 0 even .. 1 wild
	Leaves     float64 `json:"leaves"`  // 0..1
	Height     float64 `json:"height"`  // 0..1
	Gravity    float64 `json:"gravity"` // -1..2, 1 is normal
	Growth     float64 `json:"growth"`  // 0..1, 0 stops growing
	Season     float64 `json:"season"`  // 0..4: spring, summer, autumn, winter
	SeasonAuto bool    `json:"season_auto"`
	Time       float64 `json:"time"` // 0..24
	TimeAuto   bool    `json:"time_auto"`
	Cycle      bool    `json:"cycle"`
	Weather    Weather `json:"weather"`
	Music      bool    `json:"music"`
	Delay      float64 `json:"delay"` // seconds, matches late speakers
	Dance      float64 `json:"dance"` // 0..1, how much the scene sways on the beat
	Birds      float64 `json:"birds"` // 0..1, how many
	Flock      float64 `json:"flock"` // 0 loners .. 1 tight flock
	Perch      float64 `json:"perch"` // 0 always flying .. 1 mostly sitting
	Extras     Extras  `json:"extras"`
	Mood       Mood    `json:"mood"` // empty for none
	Effects    Effects `json:"effects"`
	Mouse      bool    `json:"mouse"`  // whether the mouse stirs air, birds and tree
	Gentle     bool    `json:"gentle"` // everything moves less, for tired eyes
	Storm      bool    `json:"storm"`  // everything goes wild
	Turf       Turf    `json:"grass"`
}

// Turf is how the grass looks, each 0..1. In the middle it is the usual meadow.
type Turf struct {
	Density float64 `json:"density"`
	Height  float64 `json:"height"`
	Flowers float64 `json:"flowers"`
	Motion  float64 `json:"motion"`  // 0 stands still
	Patches float64 `json:"patches"` // 0 even .. 1 strong light and dark patches
}

// Meadow is the usual grass.
var Meadow = Turf{0.5, 0.5, 0.5, 0.5, 0.5}

func DefaultParams() Params {
	return Params{Wind: 0.3, Leaves: 0.3, Height: 0.75, Gravity: 1, Growth: 0.5,
		SeasonAuto: true, TimeAuto: true, Season: 1.5, Time: 12, Delay: 0.15,
		Shift: 0.35, Gusts: 0.6, Dance: 0.5, Birds: 0.4, Flock: 0.6, Perch: 0.5, Mouse: true,
		Extras: Extras{true, true, true, true, true, true, true, true, true, true, true}, Effects: Effects{Beams: true, Halo: true, Edge: true, Haze: true}, Turf: Meadow}
}

// Clamp forces every value into range, so a hand-edited state file or a bad
// command cannot break the simulation.
func (p *Params) Clamp() {
	d := DefaultParams()
	fix := func(v *float64, lo, hi, def float64) {
		if math.IsNaN(*v) || math.IsInf(*v, 0) {
			*v = def
		}
		*v = clamp(*v, lo, hi)
	}
	fix(&p.Wind, -1, 1, d.Wind)
	fix(&p.Lift, -1, 1, d.Lift)
	fix(&p.Shift, 0, 1, d.Shift)
	fix(&p.Gusts, 0, 1, d.Gusts)
	fix(&p.Dance, 0, 1, d.Dance)
	fix(&p.Birds, 0, 1, d.Birds)
	fix(&p.Flock, 0, 1, d.Flock)
	fix(&p.Perch, 0, 1, d.Perch)
	fix(&p.Leaves, 0, 1, d.Leaves)
	fix(&p.Height, 0, 1, d.Height)
	fix(&p.Gravity, -1, 2, d.Gravity)
	fix(&p.Growth, 0, 1, d.Growth)
	fix(&p.Season, 0, 4, d.Season)
	fix(&p.Time, 0, 24, d.Time)
	fix(&p.Delay, 0, 0.6, d.Delay)
	for _, v := range []*float64{&p.Turf.Density, &p.Turf.Height, &p.Turf.Flowers, &p.Turf.Motion, &p.Turf.Patches} {
		fix(v, 0, 1, 0.5)
	}
	if p.Weather < WeatherAuto || p.Weather > WeatherWet {
		p.Weather = WeatherAuto
	}
	if !slices.Contains(Moods[:], p.Mood) {
		p.Mood = ""
	}
	p.Effects.clamp()
}

// SeasonOf maps a date to 0..4, with spring starting on 1 March.
func SeasonOf(t time.Time) float64 {
	starts := [5]time.Time{}
	y := t.Year()
	if t.Month() < time.March {
		y--
	}
	for i := range starts {
		starts[i] = time.Date(y, time.March+time.Month(3*i), 1, 0, 0, 0, 0, t.Location())
	}
	for i := 0; i < 4; i++ {
		if t.Before(starts[i+1]) {
			return float64(i) + float64(t.Sub(starts[i]))/float64(starts[i+1].Sub(starts[i]))
		}
	}
	return 0
}

// HourOf maps a clock time to 0..24.
func HourOf(t time.Time) float64 {
	return float64(t.Hour()) + float64(t.Minute())/60 + float64(t.Second())/3600
}

// SunTimes gives sunrise and sunset hours for a season, for mid-northern latitudes.
func SunTimes(season float64) (rise, set float64) {
	// Longest day is about a sixth of the way into summer.
	half := 6 + 1.45*math.Cos((season-1.23)*math.Pi/2)
	return 13 - half, 13 + half
}

func clamp(v, lo, hi float64) float64 { return max(lo, min(hi, v)) }

func smooth(a, b, x float64) float64 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

// approach moves v towards target with time constant tau.
func approach(v, target, tau, dt float64) float64 {
	return target + (v-target)*math.Exp(-dt/tau)
}

func hash01(n int64) float64 {
	x := uint64(n) * 0x9E3779B97F4A7C15
	x ^= x >> 31
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 29
	x *= 0x94D049BB133111EB
	x ^= x >> 32
	return float64(x>>11) / (1 << 53)
}

// noise is smooth 1D noise in 0..1.
func noise(x float64, seed int64) float64 {
	f := math.Floor(x)
	i := int64(f)
	t := x - f
	t = t * t * (3 - 2*t)
	a, b := hash01(i+seed*7919), hash01(i+1+seed*7919)
	return a + (b-a)*t
}

var sineTable = func() (t [1024]float64) {
	for i := range t {
		t[i] = math.Sin(float64(i) * 2 * math.Pi / 1024)
	}
	return
}()

// wave is a quick sine, exact enough for motion of a pixel or two.
func wave(x float64) float64 { return sineTable[int(x*(1024/(2*math.Pi)))&1023] }
