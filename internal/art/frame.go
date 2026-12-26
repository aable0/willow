package art

import (
	"math"

	"github.com/aable0/willow/internal/sim"
)

// Frame is everything the shaders need for one picture. The CPU draws the sky
// and the few things that pass in front; the thousands of leaves, blades and
// hill pixels are described here and painted by the GPU.
//
// The painters in scene.go are the reference: the picture must match theirs.
type Frame struct {
	W, H  int
	Base  []Color // sky and distant hills; transparent on the hill
	Sky   int     // changes when Base does
	Over  []Color // the panel, only while HasOverlay
	Drawn int     // counts how often Over was drawn anew

	Layout  int     // changes when Hill, Ridge or Blades do
	Hill    []uint8 // per pixel: tone, three grain values
	Ridge   []int32 // per column: ridge row, lowest row for wood
	Blades  []BladeInfo
	Species int // changes when Leaves does
	Leaves  []LeafInfo

	Grown   []uint8   // per leaf: 0 none, 1 bud, 2 half, 3 full
	Growth  int       // changes when Grown does
	Patches []float32 // per patch: lean, stand, sheen, phase
	Clouds  []float32
	Nodes   []float32 // per node: x, y, sin, cos; then per node: wind, up, shiver, 0
	Limbs   []Limb
	Dots    []Dot // thin wood, snow on it, and landed leaves behind it
	Front   []Dot // birds, falling leaves, rain: painted last, in order
	Palette [48]Color
	U       [24]float32

	FX    bool // any effect is on; see effects.go
	X     [numX]float32
	Ink   [numInk]Color
	Flies []float32 // x, y, light of each lit firefly

	panel bool // Over is in use
	ticks int
	sum   uint64
}

// behindWood is the order of a Dot that any wood covers.
const behindWood = 8000

type Limb struct {
	X0, Y0, X1, Y1, Ra, Rb float32
	ID, Order              int32 // lower order is in front
}

type Dot struct {
	X, Y  int16
	Order int32
	Color Color
}

type BladeInfo struct {
	X, Y, H, Tone, Flower, Patch       float32
	Splay, Phase, Buried, Turn, Season float32 // the last three are fixed random values
}

type LeafInfo struct {
	Node, DX, DY, Phase, Slow, Fast, Hue, Rank, Tone, Shape float32
}

// Uniform slots in Frame.U.
const (
	uSeason = iota
	uSnow
	uClock
	uSpread
	uLift
	uRustle
	uCrownY
	uFoliage
	uShadeX
	uShadeY
	uShadeR
	uShade
	uPatches
	uFlowers
	uRows   // of points in a blade
	uMotion // of the grass, 1 is usual
	uStill  // the same for its shine, never above 1
)

// Prepare describes the world for the shaders. The panel may still be drawn on
// Overlay before the frame is shown.
func (r *Renderer) Prepare(w *sim.World) *Frame {
	W, H := r.C.W, r.C.H
	r.refresh(w)
	f := r.frame
	if f == nil {
		f = &Frame{W: W, H: H, Base: r.C.Pix, Over: make([]Color, W*H), ticks: -1}
		r.frame = f
	}
	if f.Layout != r.laid {
		f.Layout = r.laid
		r.staticFrame(w, f)
	}
	if f.Species == 0 || r.leafTree != w.Tree {
		r.leafTree = w.Tree
		f.Species++
		f.Leaves = f.Leaves[:0]
		for i := range w.Tree.Leaves {
			l := &w.Tree.Leaves[i]
			dx, dy, ph, slow, fast := l.Fixed()
			f.Leaves = append(f.Leaves, LeafInfo{float32(l.Node), float32(dx), float32(dy), float32(ph), float32(slow), float32(fast),
				float32(l.Hue), float32(l.Rank), float32(l.Tone), float32(l.Shape)})
		}
		f.Grown = make([]uint8, len(f.Leaves))
		f.ticks = -1
	}

	if sum := r.skySum(w); sum != f.sum || f.Sky == 0 {
		f.sum = sum
		f.Sky++
		r.behind(w)
		for i := r.hillTop * W; i < W*H; i++ {
			if r.depthMap[i] >= 0 { // the hill is the shader's; hide the sun behind it
				r.C.Pix[i] = 0
			}
		}
	}
	if f.ticks != w.Tree.LeafTicks {
		f.ticks = w.Tree.LeafTicks
		f.Growth++
		for i := range w.Tree.Leaves {
			g, n := w.Tree.Leaves[i].Grow, uint8(3)
			switch {
			case g < 0.12:
				n = 0
			case g < 0.45:
				n = 1
			case g < 0.8:
				n = 2
			}
			f.Grown[i] = n
		}
	}
	f.Patches = f.Patches[:0] // the crown shines with them too
	for i := range w.Grass {
		g := &w.Grass[i]
		f.Patches = append(f.Patches, float32(g.Lean+g.Beat), float32(g.Stand), float32(g.Sheen), float32(g.Phase))
	}
	hl := r.hillLight(w)
	f.Clouds = f.Clouds[:0]
	for _, v := range hl.clouds {
		f.Clouds = append(f.Clouds, float32(v))
	}
	nodes := w.Tree.Nodes
	f.Nodes = f.Nodes[:0]
	for i := range nodes {
		n := &nodes[i]
		f.Nodes = append(f.Nodes, float32(n.X), float32(n.Y), float32(n.Air.Sin), float32(n.Air.Cos))
	}
	for i := range nodes {
		a := &nodes[i].Air
		f.Nodes = append(f.Nodes, float32(a.Wind), float32(a.Up), float32(a.Shiver), 0)
	}

	f.Limbs, f.Dots = f.Limbs[:0], f.Dots[:0]
	r.gpu, r.order = f, 0
	r.tree(w)
	r.gpu = nil
	r.C.dots = &f.Dots
	r.wildBehind(w)
	r.fallen(w, true)
	f.Front = f.Front[:0]
	r.C.dots = &f.Front
	r.inFront(w)
	r.C.dots = nil

	p := &r.pal
	k := 0
	put := func(cs []Color) { k += copy(f.Palette[k:], cs) }
	for s := range p.Grass {
		put(p.Grass[s][:])
	}
	put(p.Snow[:]) // 16
	for s := range p.Leaf {
		put(p.Leaf[s][:]) // 20
	}
	put(p.Wood[:]) // 40

	spread, lift := w.LeafFrame()
	b := func(v bool) float32 {
		if v {
			return 1
		}
		return 0
	}
	f.U[uSeason], f.U[uSnow], f.U[uClock] = float32(w.Season), float32(w.Snow), float32(w.LeafClock())
	f.U[uSpread], f.U[uLift], f.U[uRustle] = float32(spread), float32(lift), float32(w.Wind.Rustle)
	f.U[uCrownY], f.U[uFoliage] = float32(w.RootY()-40*w.Tree.Scale), float32(w.Foliage())
	f.U[uShadeX], f.U[uShadeY], f.U[uShadeR], f.U[uShade] = float32(hl.x), float32(hl.y), float32(hl.canopy), b(hl.shade)
	f.U[uPatches] = float32(len(w.Grass))
	f.U[uFlowers] = b(w.Season > 0.15 && w.Season < 1.7)
	move, still := turfMotion(w)
	f.U[uRows], f.U[uMotion], f.U[uStill] = float32(round(float64(r.tallest)*1.35)+1), float32(move), float32(still)

	r.effects(w, f)
	f.panel = false
	return f
}

// Overlay is the canvas for things drawn on top of everything, such as the
// panel. Asking for it switches the layer on for this frame.
func (f *Frame) Overlay() *Canvas {
	clear(f.Over)
	f.panel = true
	f.Drawn++
	return &Canvas{W: f.W, H: f.H, Pix: f.Over}
}

// KeepOverlay shows the layer as it was drawn last.
func (f *Frame) KeepOverlay() { f.panel = true }

// HasOverlay reports whether Over is in use.
func (f *Frame) HasOverlay() bool { return f.panel }

func (r *Renderer) staticFrame(w *sim.World, f *Frame) {
	f.Hill, f.Ridge, f.Blades = make([]uint8, 4*len(r.depthMap)), f.Ridge[:0], f.Blades[:0]
	for i, t := range r.depthMap {
		g := r.grain[i]
		copy(f.Hill[4*i:], []uint8{uint8(max(t, 0)), g[0], g[1], g[2]})
	}
	for x := range r.ridge {
		f.Ridge = append(f.Ridge, int32(r.ridge[x]), int32(r.soil[x]))
	}
	for i := range r.blades {
		b := &r.blades[i]
		depth := b.y - r.ridge[min(max(b.x, 0), f.W-1)]
		f.Blades = append(f.Blades, BladeInfo{float32(b.x), float32(b.y), float32(b.h), float32(b.tone), float32(b.flower),
			float32(w.GrassIndex(b.x, depth)), float32(b.splay), float32(math.Mod(b.phase, 2*math.Pi)),
			float32(hash2(b.x, b.y)), float32(hash2(b.x, b.y+31)), float32(hash2(b.x/3, 7))})
	}
}

// skySum is a fingerprint of everything the sky is drawn from, rounded the way
// it is drawn. While it stays the same, so does the picture; TestPrepareReuse
// checks that against skyObjects.
func (r *Renderer) skySum(w *sim.World) uint64 {
	h := uint64(14695981039346656037)
	add := func(v int) { h = (h ^ uint64(v)) * 1099511628211 }
	add(r.built)
	r.skyLayout(w, add)
	return h
}
