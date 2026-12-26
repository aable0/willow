package sim

import (
	"math"
	"math/rand"
	"slices"
	"sort"
)

// FullHeight is the height in pixels of a mature tree at scale 1.
const FullHeight = 128.0

// Node is one short piece of wood ending in a springy joint. Nodes are stored
// parents first, so one forward pass places them and one backward pass sums
// forces.
type Node struct {
	Parent int
	restA  float64 // absolute rest angle, radians, y up
	length float64
	Radius float64 // full-size radius
	birth  float64 // maturity at which this piece starts to grow
	depth  float64 // path length from the root
	flex   float64 // how much it yields to a given moment
	trunk  float64 // its share when the trunk leans as a whole
	freq   float64 // natural frequency, rad/s

	th, om float64 // bend and bend speed
	Bend   float64 // bend summed from the root
	X, Y   float64 // end position on the canvas
	Size   float64 // current growth of this piece, 0..1
	Snow   float64

	Air NodeAir

	refM   float64
	fx, fy float64
	mom    float64
	area   float64
}

// NodeAir is what the leaves on a node feel, worked out once per step.
type NodeAir struct{ Wind, Up, Shiver, Sin, Cos float64 }

// Leaf is one mark of foliage fixed to a node.
type Leaf struct {
	Node   int
	dx, dy float64 // offset from the node at full size, y up
	Tone   int     // 0 dark .. 4 light
	Shape  int
	Rank   float64 // order of appearing: 0 first
	Hue    float64 // 0..1, shared mostly by a clump, for colour turning
	phase  float64
	young  bool    // only on saplings
	back   bool    // fills the gaps behind the others and never falls
	slow   float64 // shiver speeds, whole steps of 1/64 so the clock can wrap
	fast   float64
	Grow   float64
	wait   float64
	X, Y   float64
}

type Tree struct {
	Seed      int64
	Nodes     []Node
	Leaves    []Leaf  // in drawing order, back to front
	Age       float64 // maturity 0..1
	size      float64 // eased height slider
	Scale     float64 // current overall scale
	Dance     float64 // sway on the beat, -1..1
	Lean      float64 // how far the trunk leans to the right, radians
	Grown     float64 // Age reshaped so a sapling shoots up early
	rng       *rand.Rand
	LeafTicks int   // changes when any leaf grows or falls
	leafy     []int // nodes that carry leaves
	turn      int   // which share of the leaves is looked at next
}

type vec struct{ x, y float64 }

// NewTree grows a skeleton with space colonisation: twigs reach for points
// scattered through a few uneven lobes, which gives a natural, lopsided crown.
func NewTree(seed int64) *Tree {
	r := rand.New(rand.NewSource(seed))
	t := &Tree{Seed: seed, rng: rand.New(rand.NewSource(seed ^ 0x5eed))}
	lean := 1.0
	if r.Float64() < 0.5 {
		lean = -1
	}

	kind := shapeOf(seed)
	lobes := kind.lobes(r, lean)
	var points []vec
	for _, l := range lobes {
		n := int(l.rx * l.ry * 0.36)
		for i := 0; i < n; i++ {
			a, d := r.Float64()*2*math.Pi, math.Sqrt(r.Float64())
			points = append(points, vec{l.x + math.Cos(a)*d*l.rx, l.y + math.Sin(a)*d*l.ry})
		}
	}

	const step = 4.0
	pos := []vec{{0, 0}}
	parent := []int{-1}
	bare := []bool{true} // wood that no limb may leave
	forks := vec{}       // where the trunk divides
	stems := kind.stems(r, lean)
	foot := 0
	for ; pos[foot].y < kind.foot; foot++ {
		pos = append(pos, vec{pos[foot].x + 0.6*(r.Float64()-0.5), pos[foot].y + step})
		parent = append(parent, foot)
		bare = append(bare, true)
	}
	for _, m := range stems {
		first := len(pos)
		for at := foot; pos[at].y < m.height; at = len(pos) - 1 {
			p := pos[at]
			f := p.y / m.height
			a := math.Pi/2 - (m.foot*(1-f)+m.top*f)*smooth(0, 0.2, f+0.08) + 0.13*(r.Float64()-0.5)
			pos = append(pos, vec{p.x + math.Cos(a)*step, p.y + math.Sin(a)*step})
			parent = append(parent, at)
			bare = append(bare, true)
		}
		for i := first - 1 + (len(pos)-first+1)*kind.limbs/10; i < len(pos); i++ {
			bare[i] = false
		}
		top := pos[len(pos)-1]
		forks = vec{forks.x + top.x/float64(len(stems)), forks.y + top.y/float64(len(stems))}
	}
	twist := make([]float64, len(pos))
	for iter := 0; iter < 170 && len(points) > 0 && len(pos) < 900; iter++ {
		pull := make(map[int]vec)
		for _, p := range points {
			best, bd := -1, 1e18
			for i := range pos {
				if i < len(bare) && bare[i] {
					continue
				}
				dx, dy := p.x-pos[i].x, p.y-pos[i].y
				if d := dx*dx + dy*dy; d < bd {
					best, bd = i, d
				}
			}
			d := math.Sqrt(bd) + 1e-9
			v := pull[best]
			pull[best] = vec{v.x + (p.x-pos[best].x)/d, v.y + (p.y-pos[best].y)/d}
		}
		ids := make([]int, 0, len(pull))
		for i := range pull {
			ids = append(ids, i)
		}
		sort.Ints(ids) // map order is random; the same seed must give the same tree
		for _, i := range ids {
			v := pull[i]
			a := math.Atan2(v.y, v.x)
			tw := twist[i]*0.8 + (r.Float64()-0.5)*0.55
			a += tw
			np := vec{pos[i].x + math.Cos(a)*step, pos[i].y + math.Sin(a)*step}
			pos = append(pos, np)
			parent = append(parent, i)
			twist = append(twist, tw)
		}
		keep := points[:0]
		for _, p := range points {
			dead := false
			for i := len(pos) - len(ids); i < len(pos); i++ {
				dx, dy := p.x-pos[i].x, p.y-pos[i].y
				if dx*dx+dy*dy < 5*5 {
					dead = true
					break
				}
			}
			if !dead {
				keep = append(keep, p)
			}
		}
		points = keep
	}

	// Thickness: a branch carries what its children carry.
	n := len(pos)
	const e = 2.1
	w := make([]float64, n)
	kids := make([]int, n)
	for i := n - 1; i > 0; i-- {
		if w[i] == 0 {
			w[i] = 1
		}
		w[parent[i]] += w[i]
		kids[parent[i]]++
	}
	rootR := math.Pow(w[0], 1/e)
	maxDepth := 0.0
	t.Nodes = make([]Node, n)
	for i := range t.Nodes {
		nd := &t.Nodes[i]
		nd.Parent = parent[i]
		nd.Radius = 0.45 + kind.girth*math.Pow((math.Pow(w[i], 1/e)-1)/(rootR-1), 1.15)
		if i > 0 {
			q := pos[parent[i]]
			nd.length = math.Hypot(pos[i].x-q.x, pos[i].y-q.y)
			nd.restA = math.Atan2(pos[i].y-q.y, pos[i].x-q.x)
			nd.depth = t.Nodes[parent[i]].depth + nd.length
		}
		maxDepth = math.Max(maxDepth, nd.depth)
	}
	for i := range t.Nodes {
		nd := &t.Nodes[i]
		nd.birth = 0.80 * nd.depth / maxDepth
		thin := 1 - clamp((nd.Radius-0.45)/6, 0, 1)
		nd.flex = 0.024 + 0.115*thin*thin*thin
		nd.freq = 3.2 + 8*thin*thin
		if bole := 0.4 * maxDepth; nd.depth < bole { // the leans add up along the trunk
			nd.trunk = nd.length / bole
		}
		// Reference moment: what a steady 1.0 wind does to this joint at rest.
		nd.area = 1
	}
	t.referenceMoments(pos, parent)
	if kind.clear > 0 {
		forks.y = kind.clear
	}
	t.addLeaves(r, pos, kids, forks)
	seen := make([]bool, len(t.Nodes))
	for i := range t.Leaves {
		l := &t.Leaves[i]
		if !seen[l.Node] {
			seen[l.Node] = true
			t.leafy = append(t.leafy, l.Node)
		}
		l.slow = math.Round((2.1+l.Hue)*64) / 64
		l.fast = math.Round((9+3*l.Hue)*64) / 64
	}
	return t
}

func (t *Tree) referenceMoments(pos []vec, parent []int) {
	n := len(pos)
	area, cx, cy := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		area[i]++
		cx[i] += pos[i].x
		cy[i] += pos[i].y
		if p := parent[i]; p >= 0 {
			area[p] += area[i]
			cx[p] += cx[i]
			cy[p] += cy[i]
		}
	}
	for i := range t.Nodes {
		p := parent[i]
		if p < 0 {
			t.Nodes[i].refM = 1
			continue
		}
		dx, dy := cx[i]/area[i]-pos[p].x, cy[i]/area[i]-pos[p].y
		t.Nodes[i].refM = area[i] * (math.Hypot(dx, dy) + 2)
	}
}

func (t *Tree) addLeaves(r *rand.Rand, pos []vec, kids []int, fork vec) {
	// Clump centres: twig ends first, then other thin wood, kept apart.
	var order []int
	for i := range pos {
		if kids[i] == 0 && t.Nodes[i].Radius < 1.6 {
			order = append(order, i)
		}
	}
	r.Shuffle(len(order), func(a, b int) { order[a], order[b] = order[b], order[a] })
	var rest []int
	for i := range pos {
		if kids[i] > 0 && t.Nodes[i].Radius < 1.5 {
			rest = append(rest, i)
		}
	}
	r.Shuffle(len(rest), func(a, b int) { rest[a], rest[b] = rest[b], rest[a] })
	order = append(order, rest...)

	type clump struct {
		node   int
		radius float64
		key    float64
		hue    float64
		light  float64
	}
	var clumps []clump
	minX, maxX, minY, maxY := 1e9, -1e9, 1e9, -1e9
	for _, i := range order {
		// Leave the trunk and fork in view.
		ok := pos[i].y > fork.y+16 || math.Abs(pos[i].x-fork.x) > 20
		for _, c := range clumps {
			if math.Hypot(pos[i].x-pos[c.node].x, (pos[i].y-pos[c.node].y)*1.25) < 8.5 {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		clumps = append(clumps, clump{node: i, radius: 7.5 + 5.5*r.Float64()*r.Float64() + 2*r.Float64(),
			key: -pos[i].y*0.7 + 14*r.Float64(), hue: r.Float64()})
		minX, maxX = math.Min(minX, pos[i].x), math.Max(maxX, pos[i].x)
		minY, maxY = math.Min(minY, pos[i].y), math.Max(maxY, pos[i].y)
	}
	for i := range clumps {
		c := &clumps[i]
		u := (pos[c.node].x-minX)/(maxX-minX+1)*2 - 1
		v := (pos[c.node].y-minY)/(maxY-minY+1)*2 - 1
		c.light = -0.30*u + 0.42*v // whole crown is lit from the upper left
	}
	sort.SliceStable(clumps, func(a, b int) bool { return clumps[a].key < clumps[b].key })
	// Behind them all lies a quiet layer of darker foliage. Without it the sky
	// shows through hundreds of holes of a pixel or two, which blink whenever
	// the crown moves. It has its own random numbers: the tree stays as it was.
	q := rand.New(rand.NewSource(t.Seed ^ 0x1eaf))
	for i, c := range clumps {
		const step = 1.75
		reach := c.radius * 0.66           // single leaves make the edge
		phase := q.Float64() * 2 * math.Pi // a clump's layer moves as one
		for y := -0.65 * reach; y < reach; y += step {
			for x := -1.2 * reach; x < 1.2*reach; x += step {
				dx, dy := x+0.7*q.Float64(), y+0.7*q.Float64()
				ry := dy / reach
				if dy < 0 {
					ry /= 0.65
				}
				if math.Hypot(dx/reach/1.2, ry) > 1 {
					continue
				}
				at := vec{pos[c.node].x + dx, pos[c.node].y + dy}
				if slices.ContainsFunc(clumps[:i], func(o clump) bool { // filled already
					oy := (at.y - pos[o.node].y) / o.radius
					if oy < 0 {
						oy /= 0.65
					}
					return math.Hypot((at.x-pos[o.node].x)/o.radius/1.2, oy) < 0.7
				}) {
					continue
				}
				l := -0.55*dx/c.radius + 0.95*dy/c.radius + 0.8*c.light - 0.38 + 0.5*q.Float64()
				tone := 0
				for _, cut := range [3]float64{-0.50, 0.0, 0.46} {
					if l > cut {
						tone++
					}
				}
				t.Leaves = append(t.Leaves, Leaf{Node: c.node, dx: dx, dy: dy, Tone: tone, Shape: 6, Rank: q.Float64(),
					Hue: clamp(c.hue*0.8+0.25*q.Float64(), 0, 1), phase: phase, back: true})
			}
		}
	}
	for _, c := range clumps {
		count := int(c.radius * c.radius * 1.05)
		start := len(t.Leaves)
		for k := 0; k < count; k++ {
			a, d := r.Float64()*2*math.Pi, math.Sqrt(r.Float64())
			// Clumps are wide, flat-bottomed domes.
			dx, dy := math.Cos(a)*d*1.2, math.Sin(a)*d
			if dy < 0 {
				dy *= 0.65
			}
			l := -0.55*dx + 0.95*dy + c.light + 0.22*(r.Float64()-0.5)
			tone := 0
			for _, cut := range [4]float64{-0.50, 0.0, 0.46, 0.88} {
				if l > cut {
					tone++
				}
			}
			if tone == 0 && q.Float64() < 0.6*smooth(-1.6, -0.5, l) {
				tone = 1 // or the shady side would be one flat lump
			}
			t.Leaves = append(t.Leaves, Leaf{Node: c.node, dx: dx * c.radius, dy: dy * c.radius, Tone: tone,
				Shape: r.Intn(6), Rank: r.Float64(), Hue: clamp(c.hue*0.8+0.2*r.Float64(), 0, 1),
				phase: r.Float64() * 2 * math.Pi})
		}
		part := t.Leaves[start:]
		sort.SliceStable(part, func(a, b int) bool { return part[a].Tone < part[b].Tone })
	}
	// Saplings have no crown yet, so the shoot itself carries leaves.
	for i := 2; i < len(pos); i++ {
		if t.Nodes[i].birth > 0.55 || (i > 40 && r.Float64() < 0.6) {
			continue
		}
		for k := 0; k < 4; k++ {
			side := float64(1 - 2*(k%2))
			t.Leaves = append(t.Leaves, Leaf{Node: i, dx: side * (2 + 5*r.Float64()), dy: 5*r.Float64() - 1,
				Tone: 2 + r.Intn(3), Shape: r.Intn(6), Rank: r.Float64() * 0.6, Hue: r.Float64(),
				phase: r.Float64() * 6, young: true})
		}
	}
}

// SetMature skips straight to a full-grown tree in the given foliage state.
func (t *Tree) SetMature(age, height, foliage float64) {
	t.Age = age
	t.size = sizeFor(height)
	t.LeafTicks++
	for i := range t.Leaves {
		if t.Leaves[i].Rank < foliage {
			t.Leaves[i].Grow = 1
		} else {
			t.Leaves[i].Grow = 0
		}
	}
}

func sizeFor(height float64) float64 { return 0.38 + 0.80*height }

// place computes node positions from the bends.
func (t *Tree) place(rootX, rootY float64) {
	t.Grown = 0.15 + 0.85*math.Pow(t.Age, 0.7)
	t.Scale = t.size * (0.10 + 0.90*t.Grown)
	for i := range t.Nodes {
		n := &t.Nodes[i]
		n.Size = smooth(n.birth-0.10, n.birth+0.2, t.Grown)
		if n.Parent < 0 {
			n.Size, n.X, n.Y, n.Bend = 1, rootX, rootY, 0
			continue
		}
		p := &t.Nodes[n.Parent]
		n.Bend = p.Bend + n.th + n.flex*0.13*t.Dance + n.trunk*t.Lean
		l := n.length * t.Scale * n.Size
		// Positive bend leans to the right.
		s, c := math.Sincos(n.restA - n.Bend)
		n.X, n.Y = p.X+c*l, p.Y-s*l
	}
}

// stepPhysics advances the springs by dt.
func (t *Tree) stepPhysics(wind, up func(x float64) float64, puff func(x, y float64) float64, gravity, dt float64) {
	// One wind sample per few pixels is plenty.
	const cell = 6
	var cacheX, cacheY [512]float64
	var have [512]bool
	at := func(x float64) (float64, float64) {
		k := int(x/cell) + 60
		if k < 0 || k >= len(cacheX) {
			return wind(x), up(x)
		}
		if !have[k] {
			cacheX[k], cacheY[k], have[k] = wind(x), up(x), true
		}
		return cacheX[k], cacheY[k]
	}
	inv := 1 / math.Max(t.Scale, 0.05)
	for i := range t.Nodes {
		n := &t.Nodes[i]
		wx, wy := at(n.X)
		n.fx = (wx + mouseOnTree*puff(n.X, n.Y)) * n.Size
		n.fy = ((gravity-1)*0.42 - wy*0.75) * n.Size // drawn shape already includes normal gravity
		n.mom = 0
	}
	for i := len(t.Nodes) - 1; i > 0; i-- {
		n := &t.Nodes[i]
		p := &t.Nodes[n.Parent]
		// Clockwise moment about the parent's end, canvas y down.
		rx, ry := (n.X-p.X)*inv, (n.Y-p.Y)*inv
		m := n.mom + (-ry*n.fx + rx*n.fy)
		p.mom += m
		p.fx += n.fx
		p.fy += n.fy
		target := m / n.refM
		target = n.flex * 1.9 * math.Tanh(target*0.62)
		acc := n.freq*n.freq*(target-n.th) - 2*0.16*n.freq*n.om
		n.om += acc * dt
		n.th += n.om * dt
	}
}

// Hit reports whether a canvas point touches the tree.
func (t *Tree) Hit(x, y float64) bool {
	for i := range t.Nodes {
		n := &t.Nodes[i]
		r := math.Max(4, n.Radius*t.Scale+3)
		if n.Size > 0.3 && math.Hypot(n.X-x, n.Y-y) < r+3 {
			return true
		}
	}
	return false
}

// Birth is the maturity at which this piece starts to grow.
func (n *Node) Birth() float64 { return n.birth }

// Glint is highest for the short part of a leaf's cycle when it may shine.
func (l *Leaf) Glint(clock float64) float64 { return math.Sin(clock*l.slow + l.phase*5) }

// Fixed describes the parts of a leaf that never change, for drawing.
func (l *Leaf) Fixed() (dx, dy, phase, slow, fast float64) {
	return l.dx, l.dy, l.phase, l.slow, l.fast
}
