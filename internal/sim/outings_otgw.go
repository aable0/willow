package sim

// Over the Garden Wall outing: Wirt, Greg (with Jason Funderburker), and Beatrice
// wander through the woods past the tree, pause to rest (Wirt plays his clarinet or
// watches the tree, Greg plays with his frog, Beatrice perches on a branch or hovers
// nearby lecturing Wirt), and then head off into the Unknown.
//
// The characters belong to Cartoon Network; this is a fan's homage.

import "math"

// Beatrice is the bluebird traveling with Wirt and Greg.
type Beatrice struct {
	X, Y    float64
	TX, TY  float64 // target point (branch perch, near Wirt, or offscreen)
	Left    bool
	Perched bool
	Talking bool
	Wing    int
	clock   float64
	leaving bool
	perch   func() (x, y float64) // the branch moves in the wind
}

// overTheGardenWall brings Wirt, Greg, and Beatrice across the hill.
func (w *World) overTheGardenWall() {
	v := &w.Visits
	side := v.coin()
	v.from, v.settled = side, false

	// At dusk/evening Wirt carries the Woodsman's lantern.
	walkPose := Walk
	if daylight(w.Season, w.Hour) < 0.55 {
		walkPose = Carry
	}

	root := w.RootX()
	seat := clamp(root+side*(5+8*w.Tree.Scale), 24, float64(w.W)-24)
	gregSpot := w.aside(clamp(seat+side*24, 16, float64(w.W)-16))

	wirt := w.enter(Wirt, w.edge(side)+side*18, 5)
	greg := w.enter(Greg, w.edge(side), 7)
	wirt.pace = 12
	greg.pace = 15

	b := &Beatrice{
		X:    w.edge(side) + side*8,
		Y:    w.ridgeAt(clamp(w.edge(side), 0, float64(w.W)-1)) - 26,
		Left: side > 0,
	}
	v.Beatrice = b

	// Find a low branch for Beatrice to perch on, or hover above Wirt.
	perchNode := w.branch()
	perchPos := func() (float64, float64) {
		if perchNode >= 0 && perchNode < len(w.Tree.Nodes) {
			n := &w.Tree.Nodes[perchNode]
			return n.X, n.Y - 1
		}
		return wirt.X + side*6, wirt.Y - 26
	}

	// Wirt walks to the trunk, sits down, and plays his clarinet (to the beat if music is on).
	outward := func() { wirt.Left = side < 0 }
	wirt.walk(walkPose, seat)
	wirt.do(deed{pose: Crouch, secs: 0.4, begin: outward})
	own, playing := 0.0, false
	wirt.do(deed{
		pose:  Play,
		spare: true,
		done:  func() bool { return false },
		begin: func() {
			v.settled = true
			outward()
			b.perch = perchPos
		},
		during: func(dt float64) {
			beat := w.beat
			if w.playing > 0.4 && w.groove > 0.3 {
				playing = true
			} else {
				own += dt * 1.1
				beat = own
				playing = math.Mod(own, 42) < 30
			}
			wirt.Frame = 0
			if !playing {
				return
			}
			if f := beat - math.Floor(beat); f < 0.5 {
				wirt.Frame |= 1
			}
			if f := beat/2 - math.Floor(beat/2); f < 0.22 {
				wirt.Frame |= 2
			}
		},
	})
	wirt.do(deed{pose: Crouch, secs: 0.4})
	wirt.do(deed{pose: Look, secs: 1.0, begin: func() {
		b.leaving = true
		b.Perched = false
		b.TX, b.TY = w.edge(-side), w.ridgeAt(root)-34
	}})
	wirt.walk(walkPose, w.edge(-side))

	// Greg skips ahead holding Jason Funderburker, cheers, sits with his frog, then wanders off.
	greg.walk(Carry, gregSpot)
	greg.do(deed{pose: Cheer, secs: 1.6, begin: func() { greg.face(seat) }, spare: true})
	for range 8 {
		greg.do(deed{pose: Sit, secs: 10 + 12*v.rng.Float64(), begin: func() { greg.face(seat) }, spare: true})
		roam := w.aside(clamp(gregSpot+side*(-10+20*v.rng.Float64()), 14, float64(w.W)-14))
		greg.do(deed{pose: Run, to: &roam, spare: true})
		greg.do(deed{pose: Cheer, secs: 1.4, begin: func() { greg.face(seat) }, spare: true})
	}
	greg.do(deed{pose: Stand, secs: 0.8, begin: func() { greg.face(wirt.X) }})
	greg.walk(Carry, w.edge(-side))
}

// stepBeatrice updates Beatrice's flight, perching, and chatter.
// Call this from World.stepVisits(dt) alongside stepKite / stepPlane.
func (w *World) stepBeatrice(dt float64) {
	v := &w.Visits
	b := v.Beatrice
	if b == nil {
		return
	}
	b.clock += dt
	if b.perch != nil && !b.leaving {
		b.TX, b.TY = b.perch()
	}

	// While walking in, Beatrice flutters ahead/above Wirt.
	if !v.settled && !b.leaving {
		for _, a := range v.cast {
			if a.Who == Wirt {
				dir := 1.0
				if a.Left {
					dir = -1
				}
				b.TX = a.X + dir*14 + 5*math.Sin(b.clock*1.3)
				b.TY = a.Y - 24 + 3*math.Sin(b.clock*2.1)
				break
			}
		}
	}

	dx, dy := b.TX-b.X, b.TY-b.Y
	dist := math.Hypot(dx, dy)
	if dist > 1.5 {
		b.Perched = false
		b.Talking = false
		speed := 28.0
		if b.leaving {
			speed = 36.0
		}
		step := math.Min(dist, speed*dt)
		b.X += dx / dist * step
		b.Y += dy / dist * step
		b.Left = dx < 0
		b.Wing = int(b.clock*10) & 3
	} else if !b.leaving {
		b.X, b.Y = b.TX, b.TY
		b.Perched = true
		b.Talking = math.Mod(b.clock, 7.5) < 1.8 && int(b.clock*6)&1 == 0
	}
}
