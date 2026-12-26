package sim

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
	"time"
)

// Now and then somebody comes by. A visit is a few actors, each with a list of
// deeds: walk there, sit down, play, leave. Visitors have their own random
// numbers and leave the tree alone, apart from the cloths tied to it and the
// one leaf the aliens take.

// Who a figure is.
type Who int

const (
	Guitarist Who = iota
	Photographer
	Woman
	Man
	Dad
	Child
	Wisher
	Wirt
	Greg
)

// Pose is what a figure is doing; not everybody can do everything.
type Pose int

const (
	Walk  Pose = iota // frames 0..3, and 4 for standing still
	Carry             // walking with something in the hands
	Stand
	Crouch // on the way down or up
	Sit    // for the picnic: 0 listening, 1 talking, 2 drinking
	Play   // guitar; bits of the frame: hand down, nodding, other chord
	Aim    // through the camera
	Kneel
	Look // at the back of the camera
	Point
	Fly   // holding the line of the kite
	Run   // the same, running
	Climb // seen from behind
	Tie
	Push    // a ball of snow
	Cheer   // both arms in the air
	SwingOn // 0 legs stretched, 1 down, 2 tucked in
)

// Figure is somebody in the picture, ready to be drawn.
type Figure struct {
	Who   Who
	Pose  Pose
	Frame int
	X, Y  float64 // the ground under the feet
	Left  bool    // facing left
	Bare  bool    // gave the hat away
}

// Blanket of the picnic, with the basket.
type Blanket struct {
	X, Y   float64 // middle of its front edge
	Open   float64 // 0 rolled up .. 1
	Side   float64 // where it is unrolled from
	Basket bool
}

type Ladder struct {
	Carried      bool
	X, Y, TX, TY float64 // foot and top
}

type Kite struct {
	Up           bool // in the air, not under an arm
	X, Y         float64
	HandX, HandY float64
	Clock        float64 // for the tail
	line         float64
}

type Plane struct {
	On    bool
	X, Y  float64
	Left  bool
	Clock float64
}

type Saucer struct {
	On     bool
	X, Y   float64
	Clock  float64
	Beam   float64 // 0..1
	Taking bool    // something floats up in the beam:
	TX, TY float64
	Leaf   bool // a leaf, or a bit of the ground when the tree is bare
	Tone   int
	Hue    float64
}

// Wish is a cloth that somebody tied to a branch.
type Wish struct {
	Node int       `json:"node"`
	Dye  int       `json:"dye"`
	Day  time.Time `json:"day"`
}

// Dyes is how many colours cloths come in, and maxWishes how many stay.
const (
	Dyes      = 6
	maxWishes = 12
)

// Visits is everything about visitors.
type Visits struct {
	Who      string // name of the visit going on, or empty
	People   []Figure
	Blanket  *Blanket
	Ladder   *Ladder
	Kite     *Kite
	Plane    Plane
	Saucer   Saucer
	Balls    []*Ball
	Beatrice *Beatrice
	Snowman  *Snowman
	Wishes   []Wish // on this tree, oldest first
	Fallen   Cloth
	Due      time.Time // when the next rare event may come

	rng     *rand.Rand
	cast    []*actor
	t       float64 // since they came
	stay    float64
	from    float64 // the side they came from
	settled bool    // they reached their place
	going   bool    // time to pack up
	hurry   bool    // because of the weather, or somebody else is waiting
	called  bool    // the user asked for them, so the hour does not matter
	waits   string
	next    float64
	last    string
	shower  float64 // seconds left of a called shower
}

// Cloth is one on its way down.
type Cloth struct {
	On   bool
	X, Y float64
	Dye  int
	t    float64
}

type outing struct {
	name, title string
	rare        bool
	start       func(w *World)
}

// VisitNames lists what Visit understands.
func VisitNames() []string {
	var names []string
	for _, o := range outings() {
		names = append(names, o.name)
	}
	return names
}

func outings() []outing {
	return []outing{
		{"guitarist", "the guitarist", false, (*World).guitarist},
		{"photographer", "the photographer", false, (*World).photographer},
		{"picnic", "the picnic", false, (*World).picnic},
		{"kite", "the child with the kite", false, (*World).kiteDay},
		{"snowman", "somebody who wants a snowman", false, (*World).buildSnowman},
		{"swing", "a child for the swing", false, (*World).swingTime},
		{"otgw", "Wirt, Greg and Beatrice", false, (*World).overTheGardenWall},
		{"aviator", "the aviator", false, (*World).aviator},
		{"wish", "somebody with a wish", true, (*World).wish},
		{"aliens", "a visitor from far away", true, (*World).aliens},
		{"newyear", "New Year's Eve", true, (*World).watchFireworks},
		{"train", "the train", true, (*World).callTrain},
		{"nest", "the nest", true, nil}, // animals look after themselves, see animals.go
		{"squirrel", "the squirrel", true, nil},
		{"owl", "the owl", true, nil},
		{"fox", "the fox", true, nil},
		{"hedgehog", "the hedgehog", true, nil},
		{"meteors", "a meteor shower", true, func(w *World) { w.Visits.shower = 150 }},
	}
}

func findOuting(name string) *outing {
	for _, o := range outings() {
		if o.name == name {
			return &o
		}
	}
	return nil
}

func (w *World) snowy() bool  { return w.Season > 2.9 || w.Season < 0.08 } // what falls is snow
func (w *World) stormy() bool { return math.Hypot(w.P.Wind, w.P.Lift) > 0.88 }

// Welcoming reports whether people would come in this weather.
func (w *World) Welcoming() bool {
	defer w.feel()()
	return w.refuses("photographer") == nil
}

// Guest is somebody who can be called.
type Guest struct {
	Name, Title  string
	Here, Coming bool
	Why          string // why they cannot come now, or empty
}

// Guests lists everybody for the panel.
func (w *World) Guests() []Guest {
	defer w.feel()()
	v := &w.Visits
	var all []Guest
	for _, o := range outings() {
		g := Guest{Name: o.name, Title: o.title, Here: o.name == v.Who && !v.going, Coming: o.name == v.waits}
		if o.name == "meteors" {
			g.Here = v.shower > 0
		}
		if o.name == "train" {
			g.Here = w.Train.On
		}
		if o.name == "nest" {
			g.Here = w.Animals.Nest.Built > 0 && !w.Animals.Nest.off
		} else if b := w.beast(o.name); b != nil {
			g.Here, g.Coming = b.On && !b.leaving, !b.On && b.called
		}
		if err := w.refuses(o.name); err != nil && !g.Here {
			g.Why, _, _ = strings.Cut(err.Error(), " (")
		}
		all = append(all, g)
	}
	return all
}

// Dismiss sends one guest home, or tells them not to come.
func (w *World) Dismiss(name string) {
	v := &w.Visits
	if isAnimal(name) {
		w.dismissAnimal(name)
		return
	}
	switch name {
	case "":
	case "meteors":
		v.shower = 0
	case v.waits:
		v.waits = ""
	case v.Who:
		v.going, v.hurry = true, true
	}
}

// refuses says why a visit cannot be now, whoever asks.
func (w *World) refuses(name string) error {
	if isAnimal(name) {
		return w.shies(name)
	}
	season, hour := w.heading() // so that a change counts at once
	dark := daylight(season, hour) < 0.08
	switch {
	case name == "aliens" || name == "meteors":
		if !dark || w.Wet > 0.3 {
			return errors.New("that needs a dark, clear sky (try: willow set time 23)")
		}
	case name == "train":
		if !w.P.Extras.Village {
			return errors.New("there is no village")
		}
		return nil
	case name == "newyear":
		if w.P.Cycle {
			return errors.New("not in a fast year")
		}
		return nil // no weather stops it
	case name == "wish" && (w.Tree.Age < 0.7 || w.branch() < 0):
		return errors.New("the tree is still too small")
	case name == "snowman" && w.Visits.Who != name && w.Visits.Snowman != nil:
		return errors.New("there is a snowman already")
	case name == "snowman" && w.Visits.Snowman == nil && math.Max(w.Snow, snowTarget(season)) < 0.5:
		return errors.New("a snowman needs snow (try: willow set season winter)")
	case name == "swing" && w.Visits.Who != name && (!w.Swing.On || w.Tree.Age < 0.7):
		if !w.P.Extras.Swing {
			return errors.New("there is no swing (try: willow set swing on)")
		}
		return errors.New("no branch for a swing yet")
	case w.stormy() || w.P.Storm:
		return errors.New("nobody comes in a storm")
	case w.Wet > 0.3 && !w.snowy():
		return errors.New("nobody comes in the rain")
	case w.Wet > 0.3 && (name == "guitarist" || name == "picnic"):
		return errors.New("not while it snows")
	}
	return nil
}

// comes says whether a visit would happen by itself now.
func (w *World) comes(name string) bool {
	v := &w.Visits
	if w.refuses(name) != nil {
		return false
	}
	rise, set := SunTimes(w.Season)
	from, to := rise+0.5, set-0.3
	switch name {
	case "guitarist":
		from, to = rise+2.5, max(set+1.5, 22.5)
	case "picnic":
		from, to = max(rise+2, 10), set-0.6
		if w.Season > 2.75 || w.Season < 0.3 {
			return false
		}
	case "kite":
		if w.Snow > 0.5 && v.Snowman == nil {
			return false // first things first
		}
	case "otgw": // an autumn story, best at dusk
		if w.Season < 2 || w.Season > 2.95 {
			return false
		}
		from, to = rise+1, set+1.5
	case "aliens", "meteors":
		return true
	case "newyear":
		return w.P.Extras.Wonders && w.midnight() > 60
	}
	if w.P.Cycle && v.Who != "" && name != "guitarist" {
		to = set - 9*w.dayPace() // time to walk home
	} else if w.P.Cycle && v.Who == "" {
		// A day is short: all have the same chance in the morning, and are
		// back before dark.
		from = max(from, rise+2.5, 10)
		to = max(from+1.5, min(to, set-32*w.dayPace()))
	}
	return w.Hour > from && w.Hour < to
}

// Visit calls somebody. Whoever is there leaves first. An empty name picks
// one, "none" only sends them away.
func (w *World) Visit(name string) (string, error) {
	defer w.feel()()
	v := &w.Visits
	w.seedVisits()
	name = strings.ToLower(name)
	if name == "none" {
		v.waits, v.going, v.hurry, v.shower = "", true, true, 0
		for _, name := range []string{"squirrel", "owl", "fox", "hedgehog"} { // the nest stays
			w.dismissAnimal(name)
		}
		return "ok", nil
	}
	if name == "" {
		var can []string
		for _, o := range outings() {
			if !o.rare && o.name != v.Who && w.refuses(o.name) == nil {
				can = append(can, o.name)
			}
		}
		if len(can) == 0 {
			return "", w.refuses("photographer")
		}
		name = can[v.rng.Intn(len(can))]
	}
	o := findOuting(name)
	if o == nil {
		return "", fmt.Errorf("nobody is called %q, try: %s", name, strings.Join(VisitNames(), ", "))
	}
	if err := w.refuses(name); err != nil {
		return "", err
	}
	if isAnimal(name) {
		return w.callAnimal(name, o.title), nil
	}
	is, come := " is", " comes"
	if strings.Contains(o.title, " and ") {
		is, come = " are", " come"
	}
	if name == v.Who && !v.going {
		return o.title + is + " here already", nil
	}
	if name == "meteors" {
		o.start(w)
		return o.title + " begins", nil
	}
	if name == "train" {
		if !w.Train.On {
			o.start(w)
		}
		return o.title + " is coming", nil
	}
	v.waits = name
	if v.Who != "" {
		v.going, v.hurry = true, true
		return o.title + come + " when the others have left", nil
	}
	return o.title + is + " coming", nil
}

func (w *World) seedVisits() {
	v := &w.Visits
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(w.Now.UnixNano() ^ 0x7e57))
		v.next = 240 + 480*v.rng.Float64()
		if v.Due.IsZero() {
			v.Due = w.Now.Add(time.Duration(24+48*v.rng.Float64()) * time.Hour)
		}
	}
}

func (w *World) stepVisits(dt float64) {
	v := &w.Visits
	w.seedVisits()
	v.shower = math.Max(0, v.shower-dt)
	w.stepFallenCloth(dt)
	w.stepSnowman(dt)
	if v.Who == "" {
		if w.invite(dt); v.Who == "" {
			return
		}
	}
	v.t += dt
	o := findOuting(v.Who)
	on := w.P.Extras.Visitors
	if o.rare {
		on = w.P.Extras.Wonders
	}
	switch {
	case v.Who == "wish": // takes a minute, and is worth getting wet for
	case !on && !v.called, w.refuses(v.Who) != nil:
		v.going, v.hurry = true, true
	case v.t > v.stay, !v.called && !w.comes(v.Who):
		v.going = true
	}
	if v.going && !v.settled { // not even there yet: turn round
		v.settled = true
		for _, a := range v.cast {
			a.deeds, a.begun = nil, false
			a.walk(a.Pose, w.edge(v.from))
		}
		if b := v.Beatrice; b != nil {
			b.leaving, b.TX = true, w.edge(v.from)
		}
	}
	busy := v.Plane.On || v.Saucer.On || w.meltBalls(dt)
	v.People = v.People[:0]
	for _, a := range v.cast {
		if w.act(a, dt) {
			busy = true
			v.People = append(v.People, a.Figure)
		}
	}
	w.stepKite(dt)
	w.stepPlane(dt)
	w.stepSaucer(dt)
	w.stepBeatrice(dt)
	if !busy {
		w.endVisit()
	}
}

func (w *World) endVisit() {
	v := &w.Visits
	if v.Who != "" {
		v.last, v.next = v.Who, 2700+1800*v.rng.Float64()
		if w.P.Cycle {
			v.next = 20 + 50*v.rng.Float64()
		}
	}
	v.Who, v.People, v.cast, v.Balls = "", nil, nil, nil
	if v.Snowman != nil {
		v.Snowman.Stage = finished
	}
	w.Swing.rider = false
	v.Blanket, v.Ladder, v.Kite, v.Plane, v.Saucer = nil, nil, nil, Plane{}, Saucer{}
	v.Beatrice = nil
}

// invite starts whoever was called, or somebody when it is time.
func (w *World) invite(dt float64) {
	v := &w.Visits
	begin := func(name string, called bool) {
		v.Who, v.t, v.stay, v.called = name, 0, 180+150*v.rng.Float64(), called
		v.settled, v.going, v.hurry = true, false, false
		if w.P.Cycle && !called {
			v.stay = 18 + 8*v.rng.Float64()
		}
		findOuting(name).start(w)
	}
	if name := v.waits; name != "" {
		if v.waits = ""; w.refuses(name) == nil {
			begin(name, true)
		}
		return
	}
	e := &w.P.Extras
	if w.P.Cycle {
		v.next = math.Min(v.next, 60) // switched on just now
	}
	if !w.NewYear.came && w.comes("newyear") {
		begin("newyear", false)
		return
	}
	if v.next -= dt; v.next > 0 || !e.Visitors && !e.Wonders {
		return
	}
	v.next = 60 // when nobody can come now, look again in a minute
	if w.P.Cycle {
		v.next = 1
	}
	able := func(rare bool) (can []string) {
		for _, o := range outings() {
			if o.rare == rare && o.name != "meteors" && o.name != "newyear" && o.name != "train" && !isAnimal(o.name) && o.name != v.last && w.comes(o.name) {
				can = append(can, o.name)
			}
		}
		return can
	}
	var can []string
	rare := false
	if e.Wonders && !w.Now.Before(v.Due) {
		can = able(true)
		rare = len(can) > 0
	}
	if !rare && e.Visitors {
		can = able(false)
	}
	if len(can) == 0 {
		return
	}
	if rare {
		v.Due = w.Now.Add(time.Duration(24*(7+7*v.rng.Float64())) * time.Hour)
	}
	begin(can[v.rng.Intn(len(can))], false)
}

// actor is a figure with a mind.
type actor struct {
	Figure
	deeds []deed
	begun bool
	t     float64 // in this deed
	pace  float64 // pixels a second
	depth float64 // how far in front of the ridge
	went  float64
	off   float64 // above the ground, on a ladder
}

// deed is one thing to do. It ends when they are there, after some seconds or
// when done says so.
type deed struct {
	pose   Pose
	to     *float64 // walk there
	secs   float64
	done   func() bool
	begin  func()
	during func(dt float64)
	spare  bool // skipped when it is time to go
	build  bool // skipped when they are sent away before the snowman stands
}

func (w *World) enter(who Who, x, depth float64) *actor {
	a := &actor{Figure: Figure{Who: who, X: x}, pace: 13, depth: depth}
	w.Visits.cast = append(w.Visits.cast, a)
	return a
}

func (a *actor) do(d deed) { a.deeds = append(a.deeds, d) }

func (a *actor) walk(pose Pose, x float64) { a.do(deed{pose: pose, to: &x}) }

func (a *actor) be(pose Pose, secs float64) { a.do(deed{pose: pose, secs: secs}) }

// act does the next bit and reports whether there is anything left to do.
func (w *World) act(a *actor, dt float64) bool {
	v := &w.Visits
	for len(a.deeds) > 0 {
		d := &a.deeds[0]
		over := d.spare && v.going || d.build && v.hurry && v.Snowman == nil
		if !over {
			if !a.begun {
				a.begun, a.t = true, 0
				if d.begin != nil {
					d.begin()
				}
			}
			a.Pose = d.pose
			if d.to == nil {
				a.Frame = 0
				if d.pose == Walk || d.pose == Carry {
					a.Frame = 4
				}
			}
			a.t += dt
			if d.during != nil {
				d.during(dt)
			}
			switch {
			case d.to != nil:
				over = w.stride(a, *d.to, dt)
			case d.done != nil:
				over = d.done()
			default:
				over = a.t >= d.secs
			}
		}
		if !over {
			a.Y = w.ridgeAt(a.X) + a.depth - a.off
			return true
		}
		a.deeds, a.begun = a.deeds[1:], false
		dt = 0
	}
	return false
}

func (w *World) stride(a *actor, to, dt float64) bool {
	pace := a.pace
	if w.Visits.hurry || w.P.Cycle && !w.Visits.called {
		pace *= 1.7
	}
	left := to - a.X
	step := math.Min(math.Abs(left), pace*dt)
	if step > 0 {
		a.Left = left < 0
	}
	a.X += math.Copysign(step, left)
	a.went += step
	a.Frame = int(a.went/3) & 3
	w.shoo(a.X)
	return math.Abs(to-a.X) < 0.01
}

// shoo makes birds on the ground give way.
func (w *World) shoo(x float64) {
	for i := range w.Birds {
		if b := &w.Birds[i]; b.state == sitting && b.node < 0 && math.Abs(b.X-x) < 14 {
			w.Scare(x, w.ridgeAt(x), 22)
			return
		}
	}
}

// edge is just outside the picture; side is -1 or 1.
func (w *World) edge(side float64) float64 {
	if side < 0 {
		return -16
	}
	return float64(w.W) + 16
}

func (v *Visits) coin() float64 { return float64(v.rng.Intn(2)*2 - 1) }

// face turns somebody towards a place.
func (a *actor) face(x float64) { a.Left = x < a.X }

// SetWishes hangs up the cloths that were tied to this tree before.
func (w *World) SetWishes(all []Wish) {
	w.Visits.Wishes = slices.DeleteFunc(slices.Clone(all), func(q Wish) bool {
		return q.Node < 1 || q.Node >= len(w.Tree.Nodes) || q.Dye < 0 || q.Dye >= Dyes
	})
	if n := len(w.Visits.Wishes); n > maxWishes {
		w.Visits.Wishes = w.Visits.Wishes[n-maxWishes:]
	}
}

// clearTree takes down what belongs to the tree before it is replaced.
func (w *World) clearTree() {
	if w.Visits.Who == "wish" {
		w.endVisit()
	}
	w.Visits.Wishes = nil
}
