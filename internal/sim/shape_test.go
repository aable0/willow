package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math/rand"
	"testing"
)

// sum is a checksum over everything that makes a tree look the way it does.
func (t *Tree) sum() uint64 {
	h := fnv.New64a()
	for i := range t.Nodes {
		n := &t.Nodes[i]
		binary.Write(h, binary.LittleEndian, []float64{float64(n.Parent), n.restA, n.length, n.Radius, n.birth, n.depth, n.flex, n.trunk, n.freq, n.refM})
	}
	for i := range t.Leaves {
		l := &t.Leaves[i]
		if l.back { // came later, and changes nothing about the others
			continue
		}
		binary.Write(h, binary.LittleEndian, []float64{float64(l.Node), l.dx, l.dy, float64(l.Tone), float64(l.Shape), l.Rank, l.Hue, l.phase, l.slow, l.fast})
	}
	return h.Sum64()
}

// Somebody has these trees on their desk. They must never change. (Once, on
// purpose, the darkest leaves got lighter; every branch and leaf kept its place.)
func TestOldSeedsKeepTheirTree(t *testing.T) {
	for seed, want := range map[int64]uint64{1: 0x6b38e79333d70bfe, 3: 0x689189c562fbf493, 42: 0x5d125e5d69bcf895, 295160835: 0xb475befa687a5d6f} {
		if got := NewTree(seed).sum(); got != want {
			t.Errorf("seed %d: %#x, was %#x", seed, got, want)
		}
	}
}

func TestShapesDiffer(t *testing.T) {
	r, seen := rand.New(rand.NewSource(2)), map[string]int{}
	ratio := map[string]float64{} // height by width
	for range 60 {
		name := NewName(r)
		seed, _, _ := SeedOf(name)
		tr, kind := NewTree(seed), shapeOf(seed).name
		if tr.sum() != NewTree(seed).sum() {
			t.Fatalf("%s: two trees from one seed", name)
		}
		tr.SetMature(1, 0.775, 1) // scale 1
		tr.place(0, 0)
		lo, hi, top := 0.0, 0.0, 0.0
		for i := range tr.Leaves {
			l := &tr.Leaves[i]
			n := &tr.Nodes[l.Node]
			lo, hi, top = min(lo, n.X+l.dx), max(hi, n.X+l.dx), max(top, -n.Y+l.dy)
		}
		if lo < -97 || hi > 97 || top < 90 || top > 146 {
			t.Errorf("%s, %s: from %.0f to %.0f, %.0f high", name, kind, lo, hi, top)
		}
		if n := len(tr.Leaves); n < 3000 || n > 11500 || len(tr.Nodes) > 900 {
			t.Errorf("%s, %s: %d leaves, %d nodes", name, kind, n, len(tr.Nodes))
		}
		seen[kind]++
		ratio[kind] += top / (hi - lo)
	}
	for _, s := range shapes {
		if seen[s.name] < 4 {
			t.Errorf("%d of 60 trees are %s", seen[s.name], s.name)
		}
	}
	if tall, wide := ratio["tall"]/float64(seen["tall"]), ratio["wide"]/float64(seen["wide"]); tall < 2*wide {
		t.Errorf("tall trees are %.2f times as high as wide, wide ones %.2f", tall, wide)
	}
}
