package sim

import "math/rand"

// shaped marks the seeds that come from words. Their trees have one of several
// shapes. All other seeds grow the round tree they always have.
const shaped = 1 << 62

// lobe is an oval of the crown that twigs reach into, relative to the root.
type lobe struct{ x, y, rx, ry float64 }

// stem is a trunk: how high it goes, and how far it leans at its foot and at its
// top, in radians to the right.
type stem struct{ height, foot, top float64 }

// shape is how a kind of tree is laid out. lean is 1 or -1, the side it favours.
type shape struct {
	name  string
	lobes func(r *rand.Rand, lean float64) []lobe
	stems func(r *rand.Rand, lean float64) []stem
	limbs int     // limbs leave the trunk above this many tenths of it
	foot  float64 // height at which several stems part
	girth float64 // of the trunk
	clear float64 // no leaves before the trunk up to here; 0 is all of it
}

var round = shape{"round", func(r *rand.Rand, lean float64) []lobe {
	lobes := []lobe{
		{lean * (6 + 8*r.Float64()), 92 + 8*r.Float64(), 30 + 6*r.Float64(), 22 + 4*r.Float64()},
		{lean * (36 + 10*r.Float64()), 70 + 10*r.Float64(), 25 + 7*r.Float64(), 15 + 5*r.Float64()},
		{-lean * (28 + 10*r.Float64()), 74 + 12*r.Float64(), 24 + 6*r.Float64(), 15 + 5*r.Float64()},
	}
	if r.Float64() < 0.75 { // a low arm on one side
		lobes = append(lobes, lobe{-lean * (44 + 12*r.Float64()), 53 + 8*r.Float64(), 16 + 5*r.Float64(), 9 + 3*r.Float64()})
	}
	if r.Float64() < 0.5 {
		lobes = append(lobes, lobe{lean * (56 + 8*r.Float64()), 88 + 8*r.Float64(), 13 + 4*r.Float64(), 9 + 3*r.Float64()})
	}
	return lobes
}, func(r *rand.Rand, lean float64) []stem { // crooked: leans one way, then corrects
	return []stem{{34 + 9*r.Float64(), lean * (-0.30 - 0.18*r.Float64()), lean * (0.34 + 0.2*r.Float64())}}
}, 6, 0, 6, 0}

var shapes = []shape{
	round,
	{"tall", func(r *rand.Rand, lean float64) []lobe {
		at := func(side, x, y, rx, ry float64) lobe {
			return lobe{side * (x + 5*r.Float64()), y + 4*r.Float64(), rx + 5*r.Float64(), ry + 3*r.Float64()}
		}
		return []lobe{at(lean, 0, 120, 7, 10), at(-lean, 2, 106, 13, 12), at(lean, 4, 90, 18, 13), at(-lean, 5, 74, 21, 13), at(lean, 6, 59, 20, 10)}
	}, func(r *rand.Rand, lean float64) []stem {
		return []stem{{50 + 10*r.Float64(), lean * (-0.12 - 0.12*r.Float64()), lean * (0.12 + 0.14*r.Float64())}}
	}, 5, 0, 5.2, 32},
	{"wide", func(r *rand.Rand, lean float64) []lobe {
		return []lobe{
			{lean * (4 + 8*r.Float64()), 84 + 5*r.Float64(), 32 + 5*r.Float64(), 11 + 3*r.Float64()},
			{lean * (46 + 8*r.Float64()), 72 + 7*r.Float64(), 27 + 5*r.Float64(), 9 + 3*r.Float64()},
			{-lean * (40 + 10*r.Float64()), 75 + 8*r.Float64(), 28 + 5*r.Float64(), 9 + 3*r.Float64()},
		}
	}, func(r *rand.Rand, lean float64) []stem {
		return []stem{{36 + 7*r.Float64(), lean * (-0.22 - 0.25*r.Float64()), lean * (0.25 + 0.25*r.Float64())}}
	}, 7, 0, 6, 0},
	{"windswept", func(r *rand.Rand, lean float64) []lobe {
		return []lobe{
			{lean * (18 + 6*r.Float64()), 84 + 6*r.Float64(), 24 + 5*r.Float64(), 13 + 4*r.Float64()},
			{lean * (46 + 6*r.Float64()), 76 + 6*r.Float64(), 23 + 5*r.Float64(), 11 + 3*r.Float64()},
			{lean * (64 + 4*r.Float64()), 65 + 6*r.Float64(), 13 + 3*r.Float64(), 8 + 2*r.Float64()},
			{-lean * (4 + 6*r.Float64()), 70 + 6*r.Float64(), 15 + 4*r.Float64(), 9 + 3*r.Float64()},
		}
	}, func(r *rand.Rand, lean float64) []stem {
		return []stem{{38 + 7*r.Float64(), lean * (0.10 + 0.12*r.Float64()), lean * (0.62 + 0.2*r.Float64())}}
	}, 6, 0, 6, 0},
	{"twin", func(r *rand.Rand, lean float64) []lobe {
		return []lobe{
			{lean * (32 + 8*r.Float64()), 88 + 7*r.Float64(), 26 + 5*r.Float64(), 18 + 4*r.Float64()},
			{-lean * (30 + 8*r.Float64()), 74 + 7*r.Float64(), 24 + 5*r.Float64(), 16 + 4*r.Float64()},
			{lean * (2 + 6*r.Float64()), 97 + 6*r.Float64(), 20 + 5*r.Float64(), 11 + 4*r.Float64()},
		}
	}, func(r *rand.Rand, lean float64) []stem {
		return []stem{
			{50 + 8*r.Float64(), lean * (0.34 + 0.16*r.Float64()), lean * (0.16 + 0.12*r.Float64())},
			{36 + 7*r.Float64(), -lean * (0.62 + 0.2*r.Float64()), -lean * (0.10 + 0.2*r.Float64())},
		}
	}, 6, 9, 6.4, 0},
}

func shapeOf(seed int64) *shape {
	if seed&shaped == 0 || seed < 0 {
		return &round
	}
	return &shapes[(seed&(shaped-1))%int64(len(shapes))]
}
