package art

import (
	"math"
	"strings"

	"github.com/aable0/willow/internal/sim"
)

// The people who come by, and what they bring. Everybody faces right in the
// drawings. A grown-up is 22 pixels high.

// dyes are the letters of the drawings: mostly pairs of light and shade.
// The last four are snow and take the colours of the snow on the ground.
const dyes = "sShHrRbBgGwWoOnNkKtTpPyYlLqQzZaAcC"

var dyeColors = [len(dyes)]uint32{
	0xe3ad84, 0xb98262, 0x3a2a28, 0x5d4032, 0xb8573f, 0x8b3d33, 0x54698a, 0x3d4d69, 0x858a52, 0x61683f,
	0xeae0c6, 0xc9ba98, 0xd6a045, 0xa97830, 0xb0713a, 0x7f4a28, 0x2b2427, 0x4a4042, 0x5b9690, 0x41716f,
	0xd08a83, 0xa86367, 0xf0d27a, 0xd6a045, 0x8fa3b8, 0x66798f, 0xe3ad84, 0xb98262, // q, Q: bare legs
	0xd9772f, 0xa8551f, 0, 0, 0, 0,
}

func dye(letter rune) int {
	i := strings.IndexRune(dyes, letter)
	if i < 0 {
		panic("no dye " + string(letter))
	}
	return i
}

// drawing is one frame of a figure, stored around the point under its feet.
type drawing struct {
	dots []dot
	high int
}

func draw(mid int, rows ...string) drawing {
	d := drawing{high: len(rows)}
	for y, row := range rows {
		for x, ch := range row {
			if ch != '.' {
				d.dots = append(d.dots, dot{x - mid, y - len(rows) + 1, dye(ch)})
			}
		}
	}
	return d
}

// put joins an upper body and legs.
func put(upper []string, legs ...string) drawing {
	return draw(5, append(append([]string{}, upper...), legs...)...)
}

// nod lowers the head, which is everything above the neck.
func nod(d drawing, neck int) drawing {
	n := drawing{high: d.high}
	top := 1 - d.high
	for _, p := range d.dots {
		if p.y-top != neck {
			if p.y-top < neck {
				p.y++
			}
			n.dots = append(n.dots, p)
		}
	}
	return n
}

// walk puts an upper body on four frames of moving legs and one of standing.
func walk(upper []string, legs [4][]string, still []string) (f []drawing) {
	for _, l := range append(legs[:], still) {
		f = append(f, put(upper, l...))
	}
	return f
}

var trousers = [4][]string{{
	"...bbbbB....",
	"...bbbbB....",
	"..BBbbbb....",
	"..BB..bb....",
	".BBB..bbb...",
	".BB....bb...",
	".BB....bb...",
	"kB.....bb...",
	"k......kkk..",
}, {
	"...bbbbB....",
	"...bbbbB....",
	"...bbbB.....",
	"...bbbBB....",
	"...bbbBB....",
	"..BBbb......",
	".kB.bb......",
	".k..bb......",
	"....kkk.....",
}, {
	"...bbbbB....",
	"...bbbBB....",
	"..bbbBBB....",
	"..bb..BB....",
	".bbb..BBB...",
	".bb....BB...",
	".bb....BB...",
	"kb.....BB...",
	"k......kkk..",
}, {
	"...bbbbB....",
	"...bbbbB....",
	"...bBBB.....",
	"...bbBBB....",
	"...bbBBB....",
	"..bbBB......",
	".kb.BB......",
	".k..BB......",
	"....kkk.....",
}}

var standing = []string{
	"...bbbbB....",
	"...bbbbB....",
	"...bb.bB....",
	"...bB.bB....",
	"...bB.bB....",
	"...bB.bB....",
	"...bB..B....",
	"...bB..B....",
	"...kkk.kk...",
}

var crouching = []string{
	"...bbbbbB...",
	"..bbbbbbB...",
	"..BB.bbB....",
	"..kk.kkk....",
}

// Under a skirt.
var bare = [4][]string{{
	"...QQ.qq....",
	"..QQ..qq....",
	"..QQ...qq...",
	".QQ....qq...",
	".kQ....qq...",
	".k.....kkk..",
}, {
	"....qqQ.....",
	"....qqQ.....",
	"....qqQ.....",
	"..QQqq......",
	".kQ.qq......",
	".k..kkk.....",
}, {
	"...qq.QQ....",
	"..qq..QQ....",
	"..qq...QQ...",
	".qq....QQ...",
	".kq....QQ...",
	".k.....kkk..",
}, {
	"....QQq.....",
	"....QQq.....",
	"....QQq.....",
	"..qqQQ......",
	".kq.QQ......",
	".k..kkk.....",
}}

var bareStanding = []string{
	"....qq.Q....",
	"....qQ.Q....",
	"....qQ.Q....",
	"....qQ.Q....",
	"....qQ.Q....",
	"....kk.kk...",
}

var kidLegs = [4][]string{{
	"..bbbB...",
	".BBbbb...",
	".BB.bb...",
	"BB...bb..",
	"k....kk..",
}, {
	"..bbbB...",
	"..bbbB...",
	"..bbBB...",
	".kBbb....",
	"...kkk...",
}, {
	"..bbbB...",
	".bbBBB...",
	".bb.BB...",
	"bb...BB..",
	"k....kk..",
}, {
	"..bbbB...",
	"..bbBB...",
	"..BBbb...",
	".kbBB....",
	"...kkk...",
}}

var kidStanding = []string{
	"..bbbB...",
	"..bbbB...",
	"..bB.B...",
	"..bB.B...",
	"..kk.kk..",
}

var (
	guitaristUp = []string{ // the guitar on the back
		"....hhhh....",
		"...hhhhhh...",
		"...hhhsss...",
		"K..hhssss...",
		"KK..hssS....",
		".K...ss.....",
		".KNrrrrr....",
		"..nnrrrrR...",
		".nnnrrRrR...",
		".nknrrRrR...",
		".nnnrrRrR...",
		".Nnnrrsr....",
		"..NNrrrrR...",
	}
	guitaristSits = []string{
		"....hhhh...........",
		"...hhhhhh..........",
		"...hhhsss..........",
		"...hhssss..........",
		"....hssS...........",
		".....ss..........k.",
		"...rrrrr.......kk..",
		"..rrrrrrR.....Kk...",
		"..rrrrrrRR..sK.....",
		"..rrRrrrrRRsK......",
		"..rrRnnnn.K........",
		"..rrRnnnnnn..bb....",
		"...rrnkknnN.bbbB...",
		"...nnnkknnNbbbbB...",
		"..bnnnnnnNbbB.bB...",
		"..bbNNNNNbbB..bB...",
		"..BbbbbbbbB...bB...",
		"...BBBBBBB....kkk..",
	}
	photographerUp = []string{
		"....ooooo...",
		"...ooooooO..",
		"..OooooooOO.",
		"....hssss...",
		"....hssss...",
		"....hsssS...",
		".....Ss.....",
		"....gggG....",
		"...ggggGG...",
		"...ggGkkk...",
		"...gggsKk...",
		"..nnggGG....",
		"..nNggGG....",
	}
	photographerAims = []string{
		"....ooooo.....",
		"...ooooooO....",
		"..OooooooOO...",
		"....hssss.....",
		"....hsskkkk...",
		"....hssskkKk..",
		".....SSskkk...",
		"....gggsss....",
		"...ggggggs....",
		"...gggggGG....",
		"...gggkgG.....",
		"...ggkggG.....",
		"..nngggG......",
	}
	womanUp = []string{
		"....HHHH....",
		"...HHHHHH...",
		"...HHHsss...",
		"...HHssss...",
		"...HHHssS...",
		"...HH.ss....",
		"...HtttT....",
		"...HttttT...",
		"....tttTT...",
		"....tttTs...",
		"....tttT....",
		"...wwwwW....",
		"...wwwwwW...",
		"..wwwwwwW...",
		"..wwwwwwWW..",
		"..WWWWWWWW..",
	}
	womanCarries = []string{
		"....HHHH.......",
		"...HHHHHH......",
		"...HHHsss......",
		"...HHssss......",
		"...HHHssS......",
		"...HH.ss.......",
		"...HtttT.......",
		"...HttttT......",
		"....tttTT......",
		"....tttTTnnn...",
		"....tttT.s..n..",
		"...wwwwWnnnnnN.",
		"...wwwwwnNnNnN.",
		"..wwwwwwnnnnnN.",
		"..wwwwwwWNNNN..",
		"..WWWWWWWW.....",
	}
	manUp = []string{
		"....hhhh....",
		"...hhhhhh...",
		"...hhssss...",
		"...hhssss...",
		"...hhsssS...",
		".....ss.....",
		"....ooooO...",
		"...oooooO...",
		"...ooOooOO..",
		"...ooOooO...",
		"...ooOooO...",
		"...ooOooO...",
		"....osooO...",
	}
	manCarries = []string{ // the blanket, rolled up
		"....hhhh....",
		"...hhhhhh...",
		"...hhssss...",
		"...hhssss...",
		"...hhsssS...",
		".....ss.....",
		"....ooooO...",
		"...oooooO...",
		"...ooOooOO..",
		".rwwrOoorrw.",
		".rrwwrrsswr.",
		".RRWWRRssWR.",
		"....ooooO...",
	}
	dadUp = []string{
		"....hhhh....",
		"...hhhhhh...",
		"...hhssss...",
		"...hhssss...",
		"....hsssS...",
		".....ss.....",
		"....llllL...",
		"...lllllL...",
		"...llLllLL..",
		"...llLllLL..",
		"...llLllL...",
		"...llsllL...",
		"....kkkk....",
	}
	dadStands = []string{ // a hand on the hip
		"....hhhh....",
		"...hhhhhh...",
		"...hhssss...",
		"...hhssss...",
		"....hsssS...",
		".....ss.....",
		"...lllllL...",
		"..llllllLL..",
		"..lLllllLLL.",
		"..lLllllL.L.",
		"..lLllllLsl.",
		"..sLllllLL..",
		"....kkkk....",
	}
	dadPoints = []string{
		"....hhhh......",
		"...hhhhhh....s",
		"...hhssss...s.",
		"...hhssss..l..",
		"....hsssS.lL..",
		".....ss..lL...",
		"...lllllllL...",
		"..llllllLL....",
		"..lLllllL.....",
		"..lLllllL.....",
		"..lLllllL.....",
		"..sLllllL.....",
		"....kkkk......",
	}
	childUp = []string{
		"..rrrr...",
		".rrrrrr..",
		".hssss...",
		".hssss...",
		"..ssS....",
		"..yyyy...",
		".yyyyyO..",
		".yyOyyO..",
		"..ysyO...",
		"..yyyO...",
	}
	childFlies = []string{
		"........s",
		"..rrrr..s",
		".rrrrrr.y",
		".hssss.y.",
		".hssss.y.",
		"..ssS.yy.",
		"..yyyyy..",
		".yyyyO...",
		".syyyO...",
		"..yyyO...",
	}
	wisherUp = []string{
		"....HHHH....",
		"...HHHHHH...",
		"...HHHsss...",
		"...HHssss...",
		"...HHHssS...",
		"...HH.ss....",
		"...HpppP....",
		"...HppppP...",
		"....pppPP...",
		"....pppPs...",
		"....pppP....",
		"....kkkk....",
		"...lllllL...",
		"...lllllL...",
		"..llllllLL..",
		"..lllllLLL..",
	}
	wisherCarries = []string{ // an arm up to the ladder
		"....HHHH....",
		"...HHHHHH...",
		"...HHHsss...",
		"...HHssss...",
		"...HHHssSs..",
		"...HH.ss.p..",
		"...HppppPP..",
		"...HpppPP...",
		"....pppP....",
		"....pppP....",
		"....pppP....",
		"....kkkk....",
		"...lllllL...",
		"...lllllL...",
		"..llllllLL..",
		"..lllllLLL..",
	}
	wisherClimbs = []string{ // from behind
		"....HHHH....",
		"...HHHHHH..s",
		"...HHHHHH.ss",
		"...HHHHHH.p.",
		"....HHHH.pp.",
		"s..ppppppP..",
		"sspppppPP...",
		"..ppppppP...",
		"...ppppP....",
		"...ppppP....",
		"...kkkkk....",
		"..lllllLL...",
		"..lllllLL...",
		"..llllLLL...",
		"...qQ.qQ....",
		"...qQ.kk....",
		"...qQ.......",
		"...kk.......",
	}
	wisherTies = []string{
		"...s..s.....",
		"..sHHHHs....",
		"..pHHHHHp...",
		"..pHHHHHp...",
		"..pHHHHHp...",
		"..ppHHHpp...",
		"..pppppPP...",
		"...ppppP....",
		"...ppppP....",
		"...ppppP....",
		"...kkkkk....",
		"..lllllLL...",
		"..lllllLL...",
		"..llllLLL...",
		"...qQ.qQ....",
		"...qQ.qQ....",
		"...qQ.qQ....",
		"...kk.kk....",
	}
	womanSits = []string{
		"....HHHH......",
		"...HHHHHH.....",
		"...HHHsss.....",
		"...HHssss.....",
		"...HHHssS.....",
		"...HH.ss......",
		"...HtttT......",
		"...HttttT.....",
		"....tttTs.....",
		"....tttT.s....",
		"....ttttT.....",
		"...wwwwwww....",
		"..wwwwwwwwwqq.",
		"..WWWWWWWWqqqk",
	}
	manSits = []string{
		"...hhhh......",
		"..hhhhhh.....",
		"..hhsss......",
		"..hhssss.....",
		"...hsssS.....",
		".....ss......",
		"...ooooO.....",
		"...oooooO....",
		"..ooooooos...",
		"..oOoooo..s..",
		"..osOooo.....",
		"..Bsbbbbbb...",
		".Bbbbbbbbbb..",
		".kkbbBBBbbkk.",
	}
)

var (
	dadPushes = []string{
		"....hhhh......",
		"...hhhhhh.....",
		"...hhssss.....",
		"...hhssss.....",
		"....hsssS.....",
		".....ss.......",
		"...llllL......",
		"..llllllL.....",
		"..lLlllllLss..",
		"..lLllllLLs...",
		"..lLlllL......",
		"...kkkk.......",
	}
	childPushes = []string{
		"..rrrr....",
		".rrrrrr...",
		".hssss....",
		".hssss....",
		"..ssS.....",
		".yyyyyyss.",
		".yyyyOs...",
		"..yyyO....",
	}
	childCheers = []string{
		"s......s",
		"s.rrrr.s",
		"yrrrrrry",
		"yhssss.y",
		".yssssy.",
		".yyyyyy.",
		"..yyyO..",
		"..yyyO..",
		"..yyyO..",
		"..bbbB..",
		"..bbbB..",
		"..bB.B..",
		"..kk.kk.",
	}
)

// with replaces some rows of a drawing.
func with(rows []string, at int, by ...string) []string {
	r := append([]string{}, rows...)
	copy(r[at:], by)
	return r
}

func playing() (f []drawing) {
	for i := range 8 {
		rows := guitaristSits
		if i&4 != 0 { // the other hand slides down the neck
			rows = with(rows, 7, "..rrrrrrR.....Kk...", "..rrrrrrR....K.....", "..rrRrrrrRRssK.....", "..rrRnnnnRs........")
		}
		if i&1 != 0 {
			rows = with(rows, 11, "..rrRnnnnnn..bb....", "...rrrrkknN.bbbB...", "...nnnrssnNbbbbB...")
		} else {
			rows = with(rows, 11, "..rrrrssnnn..bb....", "...nnnkknnN.bbbB...", "...nnnkknnNbbbbB...")
		}
		d := draw(5, rows...)
		if i&2 != 0 {
			d = nod(d, 5)
		}
		f = append(f, d)
	}
	return f
}

type part struct {
	who  sim.Who
	pose sim.Pose
}

// drawings holds the frames of everybody in every pose they can take.
var drawings = map[part][]drawing{
	{sim.Guitarist, sim.Walk}:   walk(guitaristUp, trousers, standing),
	{sim.Guitarist, sim.Crouch}: {put(guitaristUp, crouching...)},
	{sim.Guitarist, sim.Play}:   playing(),

	{sim.Photographer, sim.Walk}:  walk(photographerUp, trousers, standing),
	{sim.Photographer, sim.Stand}: {put(photographerUp, standing...)},
	{sim.Photographer, sim.Aim}:   {put(photographerAims, standing...)},
	{sim.Photographer, sim.Look}:  {nod(put(photographerUp, standing...), 6)},
	{sim.Photographer, sim.Kneel}: {put(photographerAims, "...bbbbbbb..", "..BBbbb.bb..", ".BBBB...bb..", ".kkBB...kkk.")},

	{sim.Woman, sim.Walk}:   walk(womanUp, bare, bareStanding),
	{sim.Woman, sim.Carry}:  walk(womanCarries, bare, bareStanding),
	{sim.Woman, sim.Crouch}: {put(womanUp, "...kk.kk....")},
	{sim.Woman, sim.Sit}: {
		draw(5, womanSits...),
		draw(5, with(womanSits, 7, "...HttttTsss..", "....tttTT.....", "....tttT......")...),
		draw(5, with(womanSits, 3, "...HHsssskk...", "...HHHssSssT..", "...HH.ss.tT...", "...HttttttT...", "...HttttT.....", "....tttT......", "....tttT......")...),
	},

	{sim.Man, sim.Walk}:   walk(manUp, trousers, standing),
	{sim.Man, sim.Carry}:  walk(manCarries, trousers, standing),
	{sim.Man, sim.Crouch}: {put(manUp, crouching...)},
	{sim.Man, sim.Sit}: {
		draw(5, manSits...),
		draw(5, with(manSits, 7, "...ooooooss..", "..ooooooO.s..", "..oOooooO....")...),
		draw(5, with(manSits, 3, "..hhsssskk...", "...hsssSssO..", ".....ss.oO...", "...ooooooO...", "...oooooO....", "..ooooooO....", "..oOoooo.....")...),
	},

	{sim.Dad, sim.Walk}:  walk(dadUp, trousers, standing),
	{sim.Dad, sim.Stand}: {put(dadStands, standing...)},
	{sim.Dad, sim.Push}:  walk(dadPushes, trousers, standing),
	{sim.Dad, sim.Point}: {put(dadPoints, standing...)},

	{sim.Child, sim.Walk}:    walkKid(childUp),
	{sim.Child, sim.Push}:    walkKid(childPushes),
	{sim.Child, sim.Cheer}:   {draw(4, childCheers...)},
	{sim.Child, sim.Carry}:   walkKid(childUp),
	{sim.Child, sim.SwingOn}: {draw(4, sitting("..bbbbbbk", "..bbbbbkk", ".........")...), draw(4, sitting("..bbbbb..", "..bbbBb..", "....kk.kk")...), draw(4, sitting("..bbbbb..", "...bBBb..", "..kkkk...")...)},
	{sim.Child, sim.Stand}:   {draw(4, append(append([]string{}, childUp...), kidStanding...)...)},
	{sim.Child, sim.Fly}:     {draw(4, append(append([]string{}, childFlies...), kidStanding...)...)},
	{sim.Child, sim.Run}:     walkKid(childFlies),

	{sim.Wisher, sim.Walk}:  walk(wisherUp, bare, bareStanding),
	{sim.Wisher, sim.Carry}: walk(wisherCarries, bare, bareStanding),
	{sim.Wisher, sim.Stand}: {put(wisherUp, bareStanding...)},
	{sim.Wisher, sim.Climb}: {draw(5, wisherClimbs...), draw(6, mirrored(wisherClimbs)...)},
	{sim.Wisher, sim.Tie}:   {draw(5, wisherTies...), draw(5, with(wisherTies, 0, "....s.s.....")...)},

	{sim.Wirt, sim.Walk}:   walk(wirtUp, wirtTrousers, wirtStanding),
	{sim.Wirt, sim.Carry}:  walk(wirtLantern, wirtTrousers, wirtStanding),
	{sim.Wirt, sim.Stand}:  {put(wirtUp, wirtStanding...)},
	{sim.Wirt, sim.Look}:   {put(wirtLook, wirtStanding...)},
	{sim.Wirt, sim.Crouch}: {put(wirtUp, wirtCrouching...)},
	{sim.Wirt, sim.Sit}:    {draw(5, wirtSits...)},
	{sim.Wirt, sim.Play}:   wirtPlays(),

	{sim.Greg, sim.Walk}:  walkGreg(gregUp),
	{sim.Greg, sim.Carry}: walkGreg(gregFrog),
	{sim.Greg, sim.Run}:   walkGreg(gregRun),
	{sim.Greg, sim.Stand}: {draw(4, append(append([]string{}, gregUp...), gregStanding...)...)},
	{sim.Greg, sim.Cheer}: {draw(5, gregCheer...)},
	{sim.Greg, sim.Sit}:   {draw(4, gregSits...)},
}

// sitting is the child on the swing, a hand on the rope.
func sitting(legs ...string) []string {
	return append(with(childUp, 5, "..yyyy.s.", ".yyyyyys.", ".yyOyyy..", "..yyyO...", "..yyyO..."), legs...)
}

func walkKid(upper []string) (f []drawing) {
	for _, l := range append(kidLegs[:], kidStanding) {
		f = append(f, draw(4, append(append([]string{}, upper...), l...)...))
	}
	return f
}

func mirrored(rows []string) []string {
	var out []string
	for _, row := range rows {
		b := []byte(row)
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
		out = append(out, string(b))
	}
	return out
}

// wool is the colour of everybody's hat and scarf in the cold.
var wool = map[sim.Who]rune{sim.Guitarist: 't', sim.Photographer: 'r', sim.Woman: 'o', sim.Man: 'r', sim.Dad: 'g', sim.Child: 'r', sim.Wisher: 'w'}

func (r *Renderer) figure(w *sim.World, f *sim.Figure) {
	fs := drawings[part{f.Who, f.Pose}]
	if len(fs) == 0 {
		return
	}
	d := &fs[f.Frame%len(fs)]
	x, y, dir := round(f.X), round(f.Y), 1
	if f.Left {
		dir = -1
	}
	letter, wrapped := wool[f.Who] // who is not in the list has a hat of their own
	cold, hat := w.Snow > 0.3 && wrapped, 0
	if wrapped {
		hat = dye(letter)
	}
	hair, hair2, skin, skin2, leg, leg2, sock, sock2 := dye('h'), dye('H'), dye('s'), dye('S'), dye('q'), dye('Q'), dye('K'), dye('k')
	top := 1 - d.high
	neck := top + 5
	if f.Who == sim.Photographer {
		neck++
	} else if f.Pose == sim.Walk || f.Pose == sim.Carry || f.Pose == sim.Stand || f.Pose == sim.Push {
		if f.Who == sim.Child { // the arm in the air makes the other poses higher
			neck--
		}
	}
	behind := f.Pose == sim.Climb || f.Pose == sim.Tie
	for _, p := range d.dots {
		c := p.c
		if cold {
			switch {
			case c == leg:
				c = sock
			case c == leg2:
				c = sock2
			case f.Bare && p.y < top+3:
			case p.y < top+3 && (c == hair || c == hair2) && (p.y < top+2 || behind):
				c = hat
			case p.y == top+2 && (c == hair || c == hair2):
				c = hat + 1
			case p.y == neck && !behind && (c == skin || c == skin2):
				c = hat
			}
		}
		r.C.Set(x+dir*p.x, y+p.y, r.pal.People[c])
	}
}

// underfoot is the shade on the ground from x0 to x1.
func (r *Renderer) underfoot(w *sim.World, x0, x1, y int) {
	if r.pal.Night > 0.7 {
		return
	}
	col := r.pal.Grass[seasonAt(w.Season, 0.5)][3]
	if w.Snow > 0.5 {
		col = r.pal.Snow[2]
	}
	for x := x0; x <= x1; x++ {
		r.C.Set(x, y, col)
		if (x+y)%2 == 0 {
			r.C.Set(x, y+1, col)
		}
	}
}

// visitors draws who is here, in front of the tree.
func (r *Renderer) visitors(w *sim.World) {
	r.lanterns(w)
	v := &w.Visits
	for i := range v.Wishes {
		n := &w.Tree.Nodes[v.Wishes[i].Node]
		if n.Size > 0.5 {
			r.cloth(n.X, n.Y, w.Wind.At(n.X), w.T+float64(i)*1.7, v.Wishes[i].Dye)
		}
	}
	if c := &v.Fallen; c.On {
		r.cloth(c.X, c.Y, math.Sin(w.T*1.3), w.T, c.Dye)
	}
	if v.Snowman != nil {
		r.snowman(w)
	}
	for i := range v.Balls {
		b := v.Balls[i]
		for _, d := range snowball[min(max(round(b.R), 2), 5)-2].dots {
			r.C.Set(round(b.X)+d.x, round(b.Y)+d.y, r.pal.People[d.c])
		}
	}
	if l := v.Ladder; l != nil && !l.Carried {
		r.ladder(l)
	}
	if v.Blanket != nil {
		r.blanket(v.Blanket)
	}
	r.swing(w)
	for i := range v.People {
		f := &v.People[i]
		x, y := round(f.X), round(f.Y)
		switch f.Pose {
		case sim.Climb, sim.Tie, sim.Sit, sim.SwingOn:
		case sim.Play:
			if f.Left {
				r.underfoot(w, x-13, x+4, y)
			} else {
				r.underfoot(w, x-4, x+13, y)
			}
		default:
			if b := v.Blanket; b == nil || math.Abs(f.X-b.X) > 25 {
				r.underfoot(w, x-4, x+4, y)
			}
		}
		if f.Who == sim.Wirt && f.Pose == sim.Carry {
			r.lanternGlow(f)
		}
		r.figure(w, f)
	}
	if v.Beatrice != nil {
		r.beatrice(v.Beatrice)
	}
	p := &r.pal
	if b := v.Blanket; b != nil && b.Basket {
		for _, d := range basket.dots {
			r.C.Set(round(b.X)+d.x, round(b.Y)-4+d.y, p.People[d.c])
		}
	}
	if l := v.Ladder; l != nil && l.Carried {
		x, y := round(l.X), round(l.Y)
		for i := -15; i <= 15; i++ {
			r.C.Set(x+i, y, p.People[dye('n')])
			r.C.Set(x+i, y+3, p.People[dye('N')])
			if (i+15)%4 == 2 {
				r.C.Set(x+i, y+1, p.People[dye('N')])
				r.C.Set(x+i, y+2, p.People[dye('N')])
			}
		}
	}
	r.meadowlife(w)
	r.animals(w)
	if v.Kite != nil {
		r.kite(v.Kite)
	}
	if s := &v.Saucer; s.Taking {
		x, y := round(s.TX), round(s.TY)
		col := p.Snow[1]
		if s.Leaf {
			col = p.Leaf[leafRamp(w.Season, s.Hue)][max(3, s.Tone)]
		} else if w.Snow < 0.3 {
			col = p.Grass[seasonAt(w.Season, 0.5)][0]
		}
		if math.Abs(s.TX-s.X) < 7 {
			col = mix(col, hex(0xe8f7c8), 0.75) // lit by the beam
		}
		for _, o := range tumble[int(s.Clock*2)&3] {
			r.C.Set(x+o[0], y+o[1], col)
		}
	}
}

// cloth hangs from a knot and streams in the wind.
func (r *Renderer) cloth(x, y, wind, clock float64, color int) {
	c := dye([sim.Dyes]rune{'r', 'w', 't', 'y', 'p', 'l'}[color])
	light, shade := r.pal.People[c], r.pal.People[c+1]
	lean := 1.35 * math.Tanh(1.3*wind)
	r.C.Set(round(x), round(y)-1, shade)
	r.C.Set(round(x)+1, round(y)-1, shade)
	for k := range 7 {
		u := float64(k) / 6
		a := lean*(0.45+0.55*u) + 0.22*math.Sin(clock*2.1-u*2.4)*(0.4+u)
		px, py := round(x), round(y)
		if math.Abs(a) < 0.85 {
			r.C.Set(px, py, light)
			r.C.Set(px+1, py, shade)
		} else {
			r.C.Set(px, py, light)
			r.C.Set(px, py+1, shade)
		}
		x += math.Sin(a)
		y += math.Cos(a)
	}
}

func (r *Renderer) ladder(l *sim.Ladder) {
	x0, y0, n := round(l.X), round(l.Y), round(l.Y-l.TY)
	near, far := r.pal.People[dye('n')], r.pal.People[dye('N')]
	for k := 0; k <= n; k++ {
		x := x0 - 3 + round((l.TX-l.X)*float64(k)/math.Max(1, float64(n)))
		if k%4 == 2 {
			for i := 1; i < 5; i++ {
				r.C.Set(x+i, y0-k, far)
			}
		}
		r.C.Set(x, y0-k, near)
		r.C.Set(x+5, y0-k, far)
	}
}

func (r *Renderer) blanket(b *sim.Blanket) {
	const half, rows = 24, 7
	red, dark, white := r.pal.People[dye('r')], r.pal.People[dye('R')], r.pal.People[dye('w')]
	x0, y0 := round(b.X), round(b.Y)
	open := round(b.Open * 2 * half) // columns, from the side it is unrolled from
	for k := range rows {
		y := y0 - k
		in := k / 2
		for x := -half + in; x < half-in; x++ {
			from := x + half
			if b.Side > 0 {
				from = half - 1 - x
			}
			if from >= open {
				continue
			}
			col := white
			if ((x+half)/3+(k+1)/2)%2 == 0 {
				col = red
			}
			if k == 0 {
				col = dark
			}
			r.C.Set(x0+x, y, col)
		}
	}
	if open > 0 && open < 2*half { // what is still rolled up
		x := x0 - half + open
		if b.Side > 0 {
			x = x0 + half - open
		}
		for k := range rows {
			r.C.Set(x, y0-k, dark)
			r.C.Set(x+1, y0-k-1, red)
			r.C.Set(x+2, y0-k-1, dark)
		}
	}
}

var (
	basket    = draw(3, "..nnnn..", ".n....n.", "nnnnnnnN", "nNnNnNnN", "nnnnnnnN", ".NNNNNN.")
	kiteShape = draw(4, "....r....", "...rry...", "..rrryy..", ".rrrryyy.", "..ooorr..", "...oor...", "....o....")
	plane     = [2]drawing{airplane("k", "k"), airplane("K", ".")}
	saucer    = draw(9,
		".......tttt.......",
		"......twttTT......",
		".....tttttTTT.....",
		"..llllllllllllLL..",
		".lllllllllllllLLL.",
		"LLLLLLLLLLLLLLLLLL",
		"...LLLLLLLLLLLL...",
		".....KKKKKKKK.....")
)

// airplane is a small biplane; the propeller is all that changes.
func airplane(tip, end string) drawing {
	return draw(10,
		"......wwwwwwwwww....",
		"......WWWWWWWWWW....",
		".......K..hh..K..."+end+"..",
		"rr.....K.osso.K..."+tip+"..",
		"rrr....K.nssn.K..kk..",
		"rrrrrrrrrrrrrrrrNNk.",
		".rRRRRRRRRRRRRRRNNk.",
		"......wwwwwwwwwwR.kk",
		"......WWWWWWWWWW.."+tip+".",
		".........K..K....."+end+".",
		"........kk..kk......")
}

func (r *Renderer) kite(k *sim.Kite) {
	p := &r.pal
	x, y := round(k.X), round(k.Y)
	if k.Up {
		string := mix(p.Sky[2], p.Cloud[0], 0.9)
		// A string with a little slack, seen against the sky.
		dx, dy := k.X-k.HandX, k.Y+3-k.HandY
		n := int(math.Max(1, math.Max(math.Abs(dx), math.Abs(dy))))
		for i := range n {
			u := float64(i) / float64(n)
			sag := 0.07 * math.Hypot(dx, dy) * 4 * u * (1 - u)
			r.C.Set(round(k.HandX+dx*u), round(k.HandY+dy*u+sag), string)
		}
		sway := (k.X - k.HandX) / 60
		for i := 1; i <= 13; i++ {
			c := 'r'
			if i%4 >= 2 {
				c = 'y'
			}
			u := float64(i)
			r.C.Set(round(k.X+0.55*sway*u+0.11*u*math.Sin(k.Clock-u*0.7)), y+3+i, p.People[dye(c)])
		}
	}
	for _, d := range kiteShape.dots {
		r.C.Set(x+d.x, y+3+d.y, p.People[d.c])
	}
}

const beamColor = 0x9fe6c8

// farVisitors draws who passes behind the tree.
func (r *Renderer) farVisitors(w *sim.World) {
	v, p := &w.Visits, &r.pal
	if a := &v.Plane; a.On {
		dir := 1
		if a.Left {
			dir = -1
		}
		for _, d := range plane[int(a.Clock*12)&1].dots {
			r.C.Set(round(a.X)+dir*d.x, round(a.Y)+4+d.y, p.People[d.c])
		}
	}
	s := &v.Saucer
	if !s.On {
		return
	}
	x, y := round(s.X), round(s.Y)
	if s.Beam > 0 {
		for j := y + 3; j < r.C.H; j++ {
			half := 3 + float64(j-y)*0.16
			for i := int(math.Ceil(-half)); i <= int(half); i++ {
				if x+i < 0 || x+i >= r.C.W || j > r.ridge[x+i]+3 || dither(x+i, j) > 0.36*s.Beam {
					continue
				}
				sky := p.Sky[min(4, 5*j/max(1, r.C.H*7/8))]
				r.C.Set(x+i, j, mix(sky, hex(beamColor), 0.42))
			}
		}
	}
	for _, d := range saucer.dots {
		r.C.Set(x+d.x, y+3+d.y, mix(p.People[d.c], hex(dyeColors[d.c]), 0.35))
	}
	lit := int(s.Clock*1.7) & 3 // the lamps go round slowly
	for i, at := range [4]int{-7, -2, 3, 7} {
		col := mix(p.People[dye('o')], hex(dyeColors[dye('o')]), 0.4)
		if i == lit {
			col = hex(dyeColors[dye('y')])
		}
		r.C.Set(x+at, y+1, col)
	}
}
