package music

import (
	"math"
	"slices"

	"github.com/aable0/willow/internal/sim"
)

// Parts is what the band is doing.
type Parts = sim.Parts

// Judging a drum needs its end as well as its start: a hit is reported this
// many frames after it. The beat is predicted, so nobody sees the wait.
const (
	drumWait = nAhead + 1
	memory   = 32
)

// hits remembers how often and how strongly one drum has been played.
type hits struct {
	times [8]int // frames of the latest hits
	force [8]float64
	total int
}

func (h *hits) add(at int, force float64) {
	h.times[h.total%len(h.times)], h.force[h.total%len(h.times)] = at, force
	h.total++
}

// usual is the middle one of the latest strengths, so one odd hit changes
// little.
func (h *hits) usual() float64 {
	n := min(h.total, len(h.times))
	if n == 0 {
		return 0
	}
	f := h.force
	slices.Sort(f[:n])
	return f[(n-1)/2]
}

// bar is what a new hit has to reach. It sinks while nothing comes, so a part
// that turns quieter is found again.
func (h *hits) bar(now int, least, share float64) float64 {
	return math.Max(least, share*h.usual()*(0.5+0.5*math.Exp(-math.Max(0, h.last(now)-0.5)/2.5)))
}

// since counts the hits not older than the given number of seconds.
func (h *hits) since(now int, sec float64) int {
	n := 0
	for i := 0; i < min(h.total, len(h.times)); i++ {
		if float64(now-h.times[i])*frameS <= sec {
			n++
		}
	}
	return n
}

func (h *hits) last(now int) float64 { // seconds since the latest hit
	if h.total == 0 {
		return 1e9
	}
	return float64(now-h.times[(h.total-1)%len(h.times)]) * frameS
}

// rest is how long this drum may stay away before it has left: longer than the
// longest pause in what it has been playing.
func (h *hits) rest(factor float64) float64 {
	longest, n := 0.0, min(h.total, len(h.times))
	for i := 1; i < n; i++ {
		gap := float64(h.times[(h.total-i)%len(h.times)]-h.times[(h.total-i-1)%len(h.times)]) * frameS
		if gap > 2.2 {
			break // that was a break
		}
		longest = math.Max(longest, gap)
	}
	if longest == 0 {
		return 2.2
	}
	return clamp(factor*longest, 1.1, 2.6)
}

// ear decides which parts are playing.
type ear struct {
	net                    net
	sure                   [3][nHeard]float32 // what the net made of the latest frames, newest first
	mem                    [memory]Senses
	n                      int
	kick, snare, hat, note hits
	kickOn, snareOn, hatOn bool
	gap                    float64 // seconds without a kick before the latest one
	kicked                 float64 // seconds with a kick, in the whole song
	noteWait               int
	parts                  Parts
}

func (e *ear) ago(k int) *Senses { return &e.mem[(e.n-1-k+4*memory)%memory] }

// How sure the net must be of a kick, a snare and a hat, and how close, in
// frames, two of the same kind may follow each other.
var (
	need  = [3]float32{0.75, 0.75, 0.55}
	apart = [3]int{5, 4, 3}
)

// drum returns how sure the net is that a drum was hit drumWait frames ago, or
// 0 if it was not. Only the top of a rise counts, not the frames around it.
func (e *ear) drum(which int, h *hits) float64 {
	v := e.sure[1][which]
	if v < need[which] || v <= e.sure[2][which] || v < e.sure[0][which] ||
		h.last(e.n-drumWait) < (float64(apart[which])-0.5)*frameS {
		return 0
	}
	return float64(v)
}

// hearNote: new narrow peaks have come up.
func (e *ear) hearNote() float64 {
	if e.noteWait--; e.noteWait > 0 {
		return 0
	}
	s, p := e.ago(0), e.ago(1)
	v := math.Hypot(s.Note, p.Note)
	if v < e.note.bar(e.n, 0.03, 0.3) {
		return 0
	}
	if s.Pitch < 0.35 && s.Body-e.ago(3).Body > 0.2 {
		return 0 // the top of a kick on its way down
	}
	e.noteWait = 5
	return v
}

// kickIn decides whether a kick has come in: a thump now and then is not a kick
// drum. A kick the song has had before takes two hits that the net is certain
// of. The first time it takes company: other drums, or a third hit. A boom
// swells and hits again within a moment, so close ones count as one.
func (e *ear) kickIn() bool {
	known := e.kicked > 8
	sum, n, last := 0.0, 0, e.n+100
	for i := 1; i <= min(e.kick.total, len(e.kick.times)); i++ {
		k := (e.kick.total - i) % len(e.kick.times)
		at := e.kick.times[k]
		if float64(e.n-at)*frameS > 2.2 {
			break
		}
		if !known && float64(last-at)*frameS < 0.3 {
			continue
		}
		sum, n, last = sum+e.kick.force[k], n+1, at
	}
	return sum > 1.75 && (known || n > 2 || e.snare.since(e.n, 2.2)+e.hat.since(e.n, 2.2) >= 2)
}

func (e *ear) hear(s Senses) Parts {
	// The loud level climbs when a quiet intro ends. What is remembered moves
	// with it, or the first notes would make the next ones look weak.
	if e.n > 0 {
		k := e.ago(0).Ref / s.Ref
		for i := range e.mem {
			e.mem[i].scale(k)
		}
		for i := range e.note.force {
			e.note.force[i] *= k
		}
	}
	e.mem[e.n%memory] = s
	e.n++
	e.sure[2], e.sure[1] = e.sure[1], e.sure[0]
	e.sure[0] = e.net.hear(&s.Seen)
	p := &e.parts
	p.KickHit, p.SnareHit, p.HatHit, p.NoteHit = 0, 0, 0, 0
	if e.n < 14 {
		return *p
	}
	at := e.n - drumWait
	if v := e.drum(0, &e.kick); v > 0 {
		e.gap = e.kick.last(at)
		e.kick.add(at, v)
		p.KickHit = v
	}
	if v := e.drum(1, &e.snare); v > 0 {
		e.snare.add(at, v)
		p.SnareHit = v
	}
	if v := e.drum(2, &e.hat); v > 0 {
		e.hat.add(at, v)
		p.HatHit = v
	}
	if v := e.hearNote(); v > 0 {
		e.note.add(e.n, v)
		p.NoteHit = clamp(0.7*v/e.note.usual(), 0.2, 1)
	}

	// A part has come in after a few hits, and left when hits stay away for
	// longer than its rhythm explains.
	if e.kickOn {
		e.kickOn = e.kick.last(e.n) < e.kick.rest(2.3)
		e.kicked += frameS
	} else if p.KickHit > 0 {
		e.kickOn = e.kickIn()
	}
	e.snareOn = e.snare.last(e.n) < e.snare.rest(1.7) && (e.snareOn || e.snare.since(e.n, 4) >= 3)
	e.hatOn = e.hat.last(e.n) < 1.1 && (e.hatOn || e.hat.since(e.n, 1.2) >= 3)
	ease := func(v *float64, on bool, much float64) {
		to, tau := 0.0, 0.35
		if on {
			to, tau = much, 0.07
		}
		*v += (to - *v) * (1 - math.Exp(-frameS/tau))
	}
	ease(&p.Kick, e.kickOn, 1)
	ease(&p.Snare, e.snareOn, 1)
	ease(&p.Hats, e.hatOn, clamp(math.Sqrt(float64(e.hat.since(e.n, 1))/7), 0.3, 1))
	notes := e.note.since(e.n, 1.5)
	ease(&p.Melody, notes > 0, clamp(float64(notes)/5, 0.3, 1))

	// Bass is what stays in the low end between the kicks.
	var low [28]float64
	for i := range low {
		low[i] = e.ago(i).Low
	}
	slices.Sort(low[:])
	bass := clamp((low[7]-0.07)/0.28, 0, 1)
	ease(&p.Bass, bass > 0, bass)
	pads := clamp((s.Held-0.02)/0.14, 0, 1)
	ease(&p.Pads, pads > 0, pads)
	return *p
}
