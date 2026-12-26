package art

// Over the Garden Wall visitors: Wirt, Greg (with Jason Funderburker), and Beatrice.
// Uses the exact same dye palette (`dyes`) and drawing helpers (`draw`, `put`, `nod`, `walk`)
// as internal/art/people.go. Every human frame stands on row 0 and is 12..24 px tall.
//
// Palette notes (all already in internal/art/people.go):
//   r, R : Wirt's pointy red hat
//   b, B : Wirt's navy cloak & Beatrice's wings/back
//   y, o : Wirt's gold buttons, Woodsman's lantern glow, Beatrice's beak
//   K, k : Wirt's charcoal trousers, shoes, clarinet, lantern frame
//   l, L : Greg's upside-down steel teapot & Beatrice's bright blue highlight
//   g, G : Greg's green overalls & Jason Funderburker (the frog)
//   n, N : Greg's brown satchel
//   w, W : shirts, socks, teapot shine, Beatrice's belly
//   z, Z : Beatrice's warm russet-orange eastern-bluebird breast

import (
	"math"

	"github.com/aable0/willow/internal/sim"
)

// --- Wirt (24 px tall with pointy red hat, mid=5) ---

var wirtTrousers = [4][]string{{
	"...KKKKk....",
	"...KKKKk....",
	"..kkKKKK....",
	"..kk..KK....",
	".kkk..KKK...",
	".kk....KK...",
	".kk....KK...",
	"kK.....ww...",
	"k......kkk..",
}, {
	"...KKKKk....",
	"...KKKKk....",
	"...KKKk.....",
	"...KKKkk....",
	"...KKKkk....",
	"..kkKK......",
	".wk.KK......",
	".k..ww......",
	"....kkk.....",
}, {
	"...KKKKk....",
	"...KKKkk....",
	"..KKKkkk....",
	"..KK..kk....",
	".KKK..kkk...",
	".KK....kk...",
	".KK....kk...",
	"ww.....kk...",
	"k......kkk..",
}, {
	"...KKKKk....",
	"...KKKKk....",
	"...Kkkk.....",
	"...KKkkk....",
	"...KKkkk....",
	"..KKkk......",
	".wK.kk......",
	".k..ww......",
	"....kkk.....",
}}

var wirtStanding = []string{
	"...KKKKk....",
	"...KKKKk....",
	"...KK.Kk....",
	"...Kk.Kk....",
	"...Kk.Kk....",
	"...Kk.Kk....",
	"...Kk..k....",
	"...ww..W....",
	"...kkk.kk...",
}

var wirtCrouching = []string{
	"...KKKKKk...",
	"..KKKKKKk...",
	"..kk.KKk....",
	"..kk.kkk....",
}

var (
	wirtUp = []string{
		"...r........",
		"...rr.......",
		"...rrr......",
		"..rrrrR.....",
		"..rrrrRR....",
		"...hssss....",
		"...hssss....",
		"....hssS....",
		"....wws.....",
		"...bbbbB....",
		"..bbbbbby...",
		"..bBbbbbB...",
		".BBbbBbby...",
		".BBbbBbbB...",
		".BBbBBbbB...",
	}
	wirtLantern = []string{ // holding the Woodsman's dark iron lantern
		"...r............",
		"...rr...........",
		"...rrr..........",
		"..rrrrR.........",
		"..rrrrRR........",
		"...hssss........",
		"...hssss........",
		"....hssS........",
		"....wws.........",
		"...bbbbB........",
		"..bbbbbbbss.k...",
		"..bBbbbbBs.kkk..",
		".BBbbBbbB..kyk..",
		".BBbbBbbB..kok..",
		".BBbBBbbB..kkk..",
	}
	wirtLook = []string{
		"....r.......",
		"....rr......",
		"...rrrR.....",
		"...rrrRR....",
		"..rrrrRR....",
		"...hssss....",
		"...hssss....",
		"....hssS....",
		"....wws.....",
		"...bbbbB....",
		"..bbbbbby...",
		"..bBbbbbB...",
		".BBbbBbby...",
		".BBbbBbbB...",
		".BBbBBbbB...",
	}
	wirtSits = []string{
		"...r...............",
		"...rr..............",
		"...rrr.............",
		"..rrrrR............",
		"..rrrrRR...........",
		"...hssss...........",
		"...hssss...........",
		"....hssS...........",
		"....wws............",
		"...bbbbB...........",
		"..bbbbbbb..........",
		"..bBbbbbbss........",
		".BBbbBbbB.s.k......",
		".BBbbBbbB..KKKk....",
		".BBbbbbBB.KKKKk....",
		"..BBBBBBKKKk.Kk....",
		"..KKKKKKkKk..ww....",
		"...kkkkkk....kkk...",
	}
	wirtClarinet = []string{
		"...r...............",
		"...rr..............",
		"...rrr.............",
		"..rrrrR............",
		"..rrrrRR...........",
		"...hssss...........",
		"...hssss...........",
		"....hssSk..........",
		"....wws.sk.........",
		"...bbbbB.sk........",
		"..bbbbbbb.sk.......",
		"..bBbbbbBs.kK......",
		".BBbbBbbB...kk.....",
		".BBbbBbbB..KKKk....",
		".BBbbbbBB.KKKKk....",
		"..BBBBBBKKKk.Kk....",
		"..KKKKKKkKk..ww....",
		"...kkkkkk....kkk...",
	}
)

// wirtPlays returns 4 frames of Wirt sitting and playing the clarinet:
// bit 0 moves fingers along the keys, bit 1 nods his head to the beat.
func wirtPlays() (f []drawing) {
	for i := range 4 {
		rows := wirtClarinet
		if i&1 != 0 {
			rows = with(rows, 9, "...bbbbB.ks........", "..bbbbbbbsk........")
		}
		d := draw(5, rows...)
		if i&2 != 0 {
			d = nod(d, 8)
		}
		f = append(f, d)
	}
	return f
}

// --- Greg (16 px tall with upside-down teapot, mid=4) ---

var gregLegs = [4][]string{{
	"..gggG....",
	".GGggg....",
	".QQ.qq....",
	"ww...ww...",
	"k....kk...",
}, {
	"..gggG....",
	"..gggG....",
	"..qqQQ....",
	".wQww.....",
	"...kkk....",
}, {
	"..gggG....",
	".ggGGG....",
	".qq.QQ....",
	"ww...ww...",
	"k....kk...",
}, {
	"..gggG....",
	"..ggGG....",
	"..QQqq....",
	".wqww.....",
	"...kkk....",
}}

var gregStanding = []string{
	"..gggG....",
	"..gggG....",
	"..qQ.Q....",
	"..ww.W....",
	"..kk.kk...",
}

var (
	gregUp = []string{
		"...lll....",
		".l.lwllL..",
		"l..lllLLl.",
		".llllLLL..",
		"..hssss...",
		"..hssss...",
		"...ssS....",
		"..wwwww...",
		".nggggG...",
		".NgsggG...",
		"..ggggG...",
	}
	gregFrog = []string{ // holding Jason Funderburker out in front
		"...lll......",
		".l.lwllL....",
		"l..lllLLl...",
		".llllLLL....",
		"..hssss.....",
		"..hssss.....",
		"...ssS......",
		"..wwwww..g..",
		".ngggggssyg.",
		".NggggG.sGG.",
		"..ggggG.....",
	}
	gregRun = []string{
		"...lll....",
		".l.lwllL..",
		"l..lllLLl.",
		".llllLLL..",
		"..hssss...",
		"..hssss...",
		"...ssS....",
		".swwwws...",
		".nggggG...",
		".NggggG...",
		"..ggggG...",
	}
	gregCheer = []string{
		"s...lll...s",
		"s.l.lwllL.s",
		"wl..lllLLlw",
		".wllllLLLw.",
		"..whssssw..",
		"...hssss...",
		"....ssS....",
		"...wwwww...",
		"..nggggG...",
		"..NggggG...",
		"...ggggG...",
		"...gggG....",
		"...qQ.Q....",
		"...ww.W....",
		"...kk.kk...",
	}
	gregSits = []string{ // sitting on the grass with Jason Funderburker beside him
		"...lll........",
		".l.lwllL......",
		"l..lllLLl.....",
		".llllLLL......",
		"..hssss.......",
		"..hssss.......",
		"...ssS........",
		"..wwwww.......",
		".nggggGs..g...",
		".NggggG.sgyg..",
		"..ggggGqqGGG..",
		".GGGGGGqqwwk..",
	}
)

func walkGreg(upper []string) (f []drawing) {
	for _, l := range append(gregLegs[:], gregStanding) {
		f = append(f, draw(4, append(append([]string{}, upper...), l...)...))
	}
	return f
}

// --- Beatrice (Eastern Bluebird companion, drawn like birds/kite) ---

var (
	beatriceUp = draw(4,
		"..B......",
		"..bB.....",
		"...bB....",
		"B..blllb.",
		".Bblbllko",
		"...zzzw..")
	beatriceLevel = draw(4,
		"B....llb.",
		".Bblbllko",
		"BBBB.zzw.")
	beatriceDown = draw(4,
		"B....llb.",
		".Blblllko",
		"...Bbzzw.",
		"..BBb....",
		"..B......")
	beatriceGlide = draw(4,
		"B....llb.",
		".Bblbllko",
		".BBBzzw..")
	beatriceSit = draw(3,
		"...llb.",
		"...llko",
		".Bllzz.",
		".Bblzz.",
		"BBbzw..",
		"B..k...")
	beatriceTalk = draw(3,
		"...llb..",
		"...llk.o",
		".Bllzz.o",
		".Bblzz..",
		"BBbzw...",
		"B..k....")
	beatriceFly = [4]drawing{beatriceUp, beatriceLevel, beatriceDown, beatriceGlide}
)

// Register these entries in internal/art/people.go's `drawings` map:
//
//	{sim.Wirt, sim.Walk}:   walk(wirtUp, wirtTrousers, wirtStanding),
//	{sim.Wirt, sim.Carry}:  walk(wirtLantern, wirtTrousers, wirtStanding),
//	{sim.Wirt, sim.Stand}:  {put(wirtUp, wirtStanding...)},
//	{sim.Wirt, sim.Look}:   {put(wirtLook, wirtStanding...)},
//	{sim.Wirt, sim.Crouch}: {put(wirtUp, wirtCrouching...)},
//	{sim.Wirt, sim.Sit}:    {draw(5, wirtSits...)},
//	{sim.Wirt, sim.Play}:   wirtPlays(),
//
//	{sim.Greg, sim.Walk}:  walkGreg(gregUp),
//	{sim.Greg, sim.Carry}: walkGreg(gregFrog),
//	{sim.Greg, sim.Run}:   walkGreg(gregRun),
//	{sim.Greg, sim.Stand}: {draw(4, append(append([]string{}, gregUp...), gregStanding...)...)},
//	{sim.Greg, sim.Cheer}: {draw(5, gregCheer...)},
//	{sim.Greg, sim.Sit}:   {draw(4, gregSits...)},
//
// And in `wool`:
//	sim.Wirt: 'r', sim.Greg: 'o',

// beatrice draws Beatrice flying, perched, or lecturing Wirt.
// Call this from Renderer.visitors(w) when w.Visits.Beatrice != nil.
func (r *Renderer) beatrice(b *sim.Beatrice) {
	d := &beatriceFly[b.Wing&3]
	if b.Perched {
		d = &beatriceSit
		if b.Talking {
			d = &beatriceTalk
		}
	}
	x, y, dir := round(b.X), round(b.Y), 1
	if b.Left {
		dir = -1
	}
	for _, p := range d.dots {
		r.C.Set(x+dir*p.x, y+p.y, r.pal.People[p.c])
	}
}

// lanternGlow adds a warm dithered glow around Wirt's lantern at dusk/twilight.
// Call this from Renderer.visitors(w) right before drawing Wirt when f.Who == sim.Wirt && f.Pose == sim.Carry.
func (r *Renderer) lanternGlow(f *sim.Figure) {
	if r.pal.Night < 0.15 {
		return
	}
	dir := 1
	if f.Left {
		dir = -1
	}
	lx, ly := round(f.X)+dir*8, round(f.Y)-11
	// The shader paints the ground, so nothing can be read back here: the light
	// is a warm shade of the ground, thinning out in a dither.
	near := mix(r.pal.Grass[2][1], hex(0xf0d27a), 0.45)
	far := mix(r.pal.Grass[2][1], hex(0xf0d27a), 0.22)
	for dy := -9; dy <= 9; dy++ {
		for dx := -9; dx <= 9; dx++ {
			dist := math.Hypot(float64(dx), float64(dy))
			x, y := lx+dx, ly+dy
			if a := (1 - dist/9) * (0.5 + 0.5*r.pal.Night); dist > 9 || a < dither(x, y) {
				continue
			}
			if dist < 4.5 {
				r.C.Set(x, y, near)
			} else {
				r.C.Set(x, y, far)
			}
		}
	}
}
