package art

import (
	"math"
	"strings"

	"github.com/aable0/willow/internal/sim"
)

// furs are the letters used in the drawings below.
const furs = "oOfwkrRlnNbBtygsSdup"

var furColors = [len(furs)]uint32{
	0xd9763a, 0xb2552c, 0xf0a35e, 0xf3ead8, 0x2a2226, // fox: coat, shade, light; white; black
	0xa9532b, 0x7c3a22, 0xd07f45, 0x8a6034, 0x5c3d22, // squirrel: coat, shade, light; nut
	0x7d6248, 0x57432f, 0xb99b72, 0xf2c14a, 0xd18a3a, // owl: coat, dark, light; eyes; beak
	0x7a5a38, 0xb08d58, 0x54391f, 0x8d8079, 0xe0705f, // nest: straw, light, dark; chicks: down, throat
}

func fur(letter rune) int { return strings.IndexRune(furs, letter) }

// beast reads a drawing whose lowest row stands on the ground at column ox.
func beast(ox int, rows ...string) []dot {
	var ds []dot
	for y, row := range rows {
		for x, ch := range row {
			if c := fur(ch); c >= 0 {
				ds = append(ds, dot{x - ox, y - len(rows) + 1, c})
			}
		}
	}
	return ds
}

func foxWalks(legs ...string) []dot {
	return beast(12, append([]string{
		"....................k..k.",
		"....................ok.ok",
		"....................ooooo",
		"wf.................oookoo",
		"wwoo....ooooooooooooooowwk",
		".wwoooOoffffffooooooww...",
		"..wooOOooooooooooooow....",
		"....OO.oooooooooooow.....",
	}, legs...)...)
}

var (
	foxWalk = [4][]dot{
		foxWalks(".......OOoo.....ooO......", "......Ok..oo...Ok..oo....", "......k....k...k....k....", ".....k.....k..k.....k...."),
		foxWalks(".......OOo......ooO......", ".......Ook......Ook......", ".......kk.......kk.......", "........k........k......."),
		foxWalks(".......oOO......OOo......", "......oo..Ok...oo..Ok....", ".......k...k....k...k....", "......k....k...k....k...."),
		foxWalks(".......OOo......ooO......", ".......oOk......oOk......", ".......kk.......kk.......", ".......k........k........"),
	}
	foxSniff = [2][]dot{
		beast(12,
			"wf.......................",
			"wwo......................",
			".wwoo..oooooooo..........",
			"..wooOoffffffoooo........",
			"...oOOooooooooooooo.k.k..",
			".....OoooooooooooooooOoO.",
			".......Ooo...oowooookoo..",
			".......Ok.o...oO.wwooowwk",
			".......k..k...k.k...ww...",
			".......k..k...k.k........"),
		beast(12,
			".........................",
			"wff......................",
			"wwwoo..oooooooo..........",
			"..wooOoffffffoooo........",
			"...oOOooooooooooooo......",
			".....Oooooooooooooooo.k.k",
			".......Ooo...oowoooooOoO.",
			".......Ok.o...oO.wwoookoo",
			".......k..k...k.k..wooowwk",
			".......k..k...k.k....ww.."),
	}
	foxSit = beast(6,
		"......k...k",
		"......ok.ok",
		"......ooooo",
		"......okoko",
		".......wwkw",
		"......owwk.",
		".....ooww..",
		"....oofww..",
		"...ooffww..",
		"...ooofwo..",
		".oooooooo..",
		"wwoooOoko..",
		"wwwoOkkkk..")

	squirrelRun = [2][]dot{
		beast(6,
			".ll..........",
			"lrrl......r..",
			".rrrrrrrrrrr.",
			"..rrrlllrrrkr",
			"...rrrrrrrrw.",
			"...rr...r.r..",
			"..r......r..."),
		beast(6,
			"...ll........",
			"..lrrl....r..",
			"..rrr.rrrrrr.",
			"...rrrrllrrkr",
			"....rrrrrrrw.",
			".....rr.rr...",
			"......r.r...."),
	}
	squirrelEat = [2][]dot{
		beast(5,
			"..ll.......",
			".lrrl..r.r.",
			"lrrrrl.rrr.",
			"lrRrrl.rkrr",
			".rrRrlrrrw.",
			"..rRrrrrw..",
			"..rRrrlrNn.",
			"..rrrrrwNN.",
			"...rrrrww..",
			"....rrrrr.."),
		beast(5,
			"..ll.......",
			".lrrl..r.r.",
			"lrrrrl.rrr.",
			"lrRrrl.rkrr",
			".rrRrlrrrwn",
			"..rRrrrrrNN",
			"..rRrrlrw..",
			"..rrrrrww..",
			"...rrrrww..",
			"....rrrrr.."),
	}
	squirrelDig = [2][]dot{
		beast(6,
			"ll..........",
			"rrl.........",
			"lrrl........",
			".rrrrrr.....",
			"..rrlllrr...",
			"..rrrrrrrrr.",
			"...rr..rrkrr",
			"..rr...r.wrN"),
		beast(6,
			".ll.........",
			".rrl........",
			"lrrl........",
			".rrrrrr.....",
			"..rrlllrrr..",
			"..rrrrrrrrr.",
			"...rr...rkrr",
			"..rr....rwr."),
	}
	squirrelClimb = [2][]dot{
		beast(3, "..r.r.", "..rrr.", "..rkrr", "..rrw.", ".rrrr.", "..rlr.", ".rrlr.", "..rrrr", ".rrrr.", "..rr..", ".lrr..", "lrrl..", "lrrl..", ".ll..."),
		beast(3, "..r.r.", "..rrr.", "..rkrr", "..rrw.", "..rrrr", ".rrlr.", "..rlr.", ".rrrr.", "..rrrr", "..rr..", "..rrl.", ".lrrl.", ".lrrl.", "..ll.."),
	}

	owlSit = [3][]dot{
		beast(3, "B.....B", "bBbbbBb", "bwwbwwb", "wykwykw", "bwwgwwb", "tbwbwbt", "Bttwttb", "Bbtttbb", "Bbbtbbb", ".Bbtbb.", "..g.g..", "..B.B.."),
		beast(3, "B.....B", "bBbbbBb", "bttbttb", "bkkbkkb", "bwwgwwb", "tbwbwbt", "Bttwttb", "Bbtttbb", "Bbbtbbb", ".Bbtbb.", "..g.g..", "..B.B.."),
		beast(3, "B....B.", "bBbbBb.", "bbwwbww", "bbwkywk", "bbwwgwb", "tbbwbwt", "Bttwttb", "Bbtttbb", "Bbbtbbb", ".Bbtbb.", "..g.g..", "..B.B.."),
	}
	owlFly = [2][]dot{
		beast(8, "BB.............BB", ".BbbB.......BbbB.", "..BbbttBbBttbbB..", "...BtttbwbwtttB..", ".....BykgkyB.....", "......bwbwb......", "......Bttb.......", ".......Bb........"),
		beast(8, "B...............B", "bB.............Bb", ".bb...B...B...bb.", "..bbB.BbbbB.Bbb..", "...bbbwbwbwbbb...", "....bbykgkybb....", "......bwbwb......", "......Bttb.......", ".......Bb........"),
	}

	nestRows = [5]string{"d.............s", "dsdSddsdSddsdsS", ".sSdsSdssSdsSS.", "..SsdSsSdsSsS..", "....SSsSSsS...."}
	chick    = [2][]dot{beast(1, "uuu", "kuk", "uyu", "uuu"), beast(1, "y.y", "ypy", "uyu", "kuk", "uuu", "uuu")} // looking out, and begging
)

func (r *Renderer) dots(ds []dot, x, y float64, left bool) {
	dir := 1
	if left {
		dir = -1
	}
	for _, d := range ds {
		r.C.Set(round(x)+dir*d.x, round(y)+d.y, r.pal.Fur[d.c])
	}
}

// animals draws whoever lives here, in front of the tree.
func (r *Renderer) animals(w *sim.World) {
	a := &w.Animals
	r.nest(w)
	if b := &a.Owl; b.On {
		if b.Act == sim.Flying {
			r.dots(owlFly[b.Frame&1], b.X, b.Y, b.Left)
		} else {
			r.dots(owlSit[b.Frame%3], b.X, b.Y, b.Left)
		}
	}
	for i := range a.Tracks {
		t := &a.Tracks[i]
		dark, light := r.pal.Snow[3], r.pal.Snow[0]
		if r.pal.Night < 0.7 {
			dark = mix(dark, hex(0x4f6288), 0.45)
		}
		if old := t.Age / sim.TrackLife; old > 0.4 { // it fills with snow
			dark, light = mix(dark, r.pal.Snow[1], (old-0.4)/0.6), r.pal.Snow[1]
		}
		x, y := round(t.X), round(t.Y)
		r.C.Set(x, y, dark)
		r.C.Set(x+1, y, dark)
		r.C.Set(x, y+1, dark)
		r.C.Set(x+1, y+1, light)
	}
	if b := &a.Squirrel; b.On {
		r.squirrel(w, b)
	}
	if b := &a.Hedgehog; b.On {
		d := hedgehog[b.Frame&1]
		switch b.Act {
		case sim.Curled:
			d = hedgeball
		case sim.Digging:
			d = hedgeSniffs[b.Frame&1]
		}
		r.underfoot(w, round(b.X)-4, round(b.X)+4, round(b.Y))
		r.dots(d, b.X, b.Y, b.Left)
	}
	if b := &a.Fox; b.On {
		switch b.Act {
		case sim.Resting:
			r.underfoot(w, round(b.X)-5, round(b.X)+4, round(b.Y))
			r.dots(foxSit, b.X, b.Y, b.Left)
		case sim.Digging:
			r.underfoot(w, round(b.X)-6, round(b.X)+6, round(b.Y))
			r.dots(foxSniff[b.Frame&1], b.X, b.Y, b.Left)
		default:
			r.underfoot(w, round(b.X)-6, round(b.X)+6, round(b.Y))
			r.dots(foxWalk[b.Frame&3], b.X, b.Y, b.Left)
		}
	}
}

func (r *Renderer) squirrel(w *sim.World, b *sim.Beast) {
	switch b.Act {
	case sim.Climbing:
		for _, d := range squirrelClimb[b.Frame&1] {
			x, y := round(b.X)+d.x, round(b.Y)+d.y
			if b.Down { // head first
				y = round(b.Y) - 13 - d.y
			}
			if b.Clip > b.ClipL && (float64(x) < math.Round(b.ClipL) || float64(x) > math.Round(b.Clip)) {
				continue
			}
			r.C.Set(x, y, r.pal.Fur[d.c])
		}
	case sim.Resting:
		r.underfoot(w, round(b.X)-3, round(b.X)+4, round(b.Y))
		r.dots(squirrelEat[b.Frame&1], b.X, b.Y, b.Left)
	case sim.Digging:
		r.underfoot(w, round(b.X)-3, round(b.X)+4, round(b.Y))
		r.dots(squirrelDig[b.Frame&1], b.X, b.Y, b.Left)
	default:
		r.dots(squirrelRun[b.Frame>>1&1], b.X, b.Y, b.Left)
	}
}

func (r *Renderer) nest(w *sim.World) {
	n := &w.Animals.Nest
	if n.Built <= 0 {
		return
	}
	x, y := round(n.X), round(n.Y)
	for i := range n.Chicks {
		d, up := chick[0], 0.0
		if n.Gape {
			d = chick[1]
			if math.Mod(n.Clock*1.7+float64(i)*0.37, 1) < 0.5 { // each stretches in turn
				up = 1
			}
		} else if math.Mod(n.Clock*0.31+float64(i)*0.41, 1) < 0.35 { // asleep, deep in the nest
			up = -1
		}
		r.dots(d, float64(x-4+4*i), float64(y-3)-up, false)
	}
	rows := int(math.Ceil(n.Built * float64(len(nestRows)))) // straw by straw, from below
	for j := len(nestRows) - rows; j < len(nestRows); j++ {
		for i, ch := range nestRows[j] {
			if c := fur(ch); c >= 0 {
				r.C.Set(x-7+i, y-len(nestRows)+1+j, r.pal.Fur[c])
			}
		}
	}
	if p := &n.Parent; p.On {
		shape, dir := birdFly[p.Wing&3], 1
		if p.Sitting {
			shape = birdSit
		}
		if p.Left {
			dir = -1
		}
		for _, d := range shape {
			r.C.Set(round(p.X)+dir*d.x, round(p.Y)+d.y, r.pal.Bird[0][d.c])
		}
	}
}
