package art

import (
	"github.com/aable0/willow/internal/sim"
	"math"
)

type sky [5]Color // top to horizon

func ramp5(a, b, c, d, e uint32) [5]Color { return [5]Color{hex(a), hex(b), hex(c), hex(d), hex(e)} }
func ramp4(a, b, c, d uint32) [4]Color    { return [4]Color{hex(a), hex(b), hex(c), hex(d)} }

// Daytime skies by season: spring, summer, autumn, winter.
var skyDay = [4]sky{
	ramp5(0x6aa5bf, 0x8abccb, 0xaccfd0, 0xcfdfcf, 0xeee6d0),
	ramp5(0x4a8cab, 0x6ba6b9, 0x94c0c2, 0xbfd6c4, 0xe4e4c4),
	ramp5(0x6c8f9e, 0x8ea8a9, 0xb3bda9, 0xd6cca4, 0xecd7a0),
	ramp5(0x8298a8, 0x9bafba, 0xb5c4ca, 0xced8d8, 0xe4e5dc),
}
var skyNight = [4]sky{
	ramp5(0x10182f, 0x15203b, 0x1c2c49, 0x273c58, 0x365067),
	ramp5(0x0d1730, 0x12203d, 0x18304c, 0x22425a, 0x315868),
	ramp5(0x12162b, 0x191f37, 0x232b45, 0x323b52, 0x474d5d),
	ramp5(0x141c30, 0x1c273e, 0x27354e, 0x37485f, 0x4d6072),
}
var skyDawn = ramp5(0x4a5f7e, 0x74808f, 0xa79a98, 0xd9b094, 0xf2cd9a)
var skyDusk = ramp5(0x2f4660, 0x55606f, 0x92716c, 0xcb8259, 0xecae62)

// Grass by season, light to dark.
var grass = [4][4]Color{
	ramp4(0xa9c46a, 0x7fa653, 0x5c8748, 0x426a40),
	ramp4(0x98b255, 0x6c9147, 0x4b743f, 0x365a39),
	ramp4(0xc7a95a, 0xa08a48, 0x7a6f40, 0x5b5838),
	ramp4(0xb5ab84, 0x91896b, 0x6f6b59, 0x55544c),
}
var snowRamp = ramp4(0xf3f4ee, 0xdbe4e6, 0xb9cad4, 0x94abbd)

// moonSnow keeps snow bright under the moon.
var moonSnow = [4]uint32{0xa9bac6, 0x8a9fb2, 0x6c829a, 0x526a85}

// Foliage, dark to light.
var blossom = ramp5(0x7d4757, 0xab6272, 0xd18e98, 0xebb9b6, 0xfae3d6)
var greens = ramp5(0x233f33, 0x345a3a, 0x4f7a40, 0x779b49, 0xa9bd5e)
var amber = ramp5(0x5c3524, 0x8f4f28, 0xc0732d, 0xdf9c3c, 0xf1c661)
var russet = ramp5(0x4e2526, 0x7c3329, 0xaa4a2d, 0xcf6d37, 0xe69a4c)

// Wood, dark to light.
var wood = ramp5(0x2a2325, 0x41332f, 0x5e493c, 0x80654c, 0xa38762)

var farHill = [4]Color{hex(0x93b3a9), hex(0x86aba0), hex(0xa9a58a), hex(0xb6c5cc)}
var nearHill = [4]Color{hex(0x739a78), hex(0x5f8b6d), hex(0x8f8560), hex(0x93a7b0)}

// light describes how the hour colours everything that is not sky.
type light struct{ mr, mg, mb, ar, ag, ab float64 }

var (
	lDay   = light{1, 1, 1, 0, 0, 0}
	lNight = light{0.32, 0.40, 0.52, 8, 13, 24}
	lDawn  = light{0.84, 0.76, 0.74, 14, 8, 10}
	lDusk  = light{0.82, 0.64, 0.56, 12, 6, 12}
)

func (l light) on(c Color) Color {
	r, g, b := c.rgb()
	return rgb(r*l.mr+l.ar, g*l.mg+l.ag, b*l.mb+l.ab)
}

func mixLight(a, b light, t float64) light {
	f := func(x, y float64) float64 { return x + (y-x)*t }
	return light{f(a.mr, b.mr), f(a.mg, b.mg), f(a.mb, b.mb), f(a.ar, b.ar), f(a.ag, b.ag), f(a.ab, b.ab)}
}

// Palette is every colour in use at one moment.
type Palette struct {
	Sky       sky
	Far, Near Color
	NearDark  Color
	Grass     [4][4]Color // by season
	Snow      [4]Color
	Leaf      [4][5]Color // blossom, green, amber, russet
	Wood      [5]Color
	Cloud     [3]Color
	Sun, Moon Color
	Star      Color
	Rain      Color
	Fur       [len(furs)]Color // of the animals
	Bird      [2][5]Color      // slate and brown: dark, back, breast, beak, eye
	Flake     [2]Color
	People    [len(dyes)]Color
	Night     float64
}

type paletteKey struct {
	season, hour, wet, snow int
	storm                   int
	village                 bool
	mood                    [4]int
}

func keyFor(w *sim.World) paletteKey {
	k := paletteKey{season: int(w.Season * 100), hour: int(w.Hour * 30), wet: int(w.Wet * 20), snow: int(w.Snow * 60), storm: int(w.Storm.Power*20 + 0.5), village: w.P.Extras.Village}
	for i, m := range w.Mood {
		k.mood[i] = int(m*40 + 0.5)
	}
	return k
}

func buildPalette(w *sim.World) Palette {
	s := math.Mod(w.Season, 4)
	i := int(s) & 3
	next := (i + 1) & 3
	f := smooth(0.72, 1, s-math.Floor(s)) // seasons hold, then turn

	var day, night sky
	for k := range day {
		day[k] = mix(skyDay[i][k], skyDay[next][k], f)
		night[k] = mix(skyNight[i][k], skyNight[next][k], f)
	}
	rise, set := sim.SunTimes(s)
	type key struct {
		h float64
		s sky
		l light
	}
	keys := []key{
		{rise - 1.3, night, lNight}, {rise + 0.1, skyDawn, lDawn}, {rise + 1.9, day, lDay},
		{set - 1.9, day, lDay}, {set - 0.1, skyDusk, lDusk}, {set + 1.3, night, lNight},
	}
	var p Palette
	l := lNight
	p.Sky = night
	for k := 0; k+1 < len(keys); k++ {
		a, b := keys[k], keys[k+1]
		if w.Hour >= a.h && w.Hour < b.h {
			t := (w.Hour - a.h) / (b.h - a.h)
			for q := range p.Sky {
				p.Sky[q] = mix(a.s[q], b.s[q], t)
			}
			l = mixLight(a.l, b.l, t)
		}
	}
	p.Night = 1 - w.Daylight()
	if k := w.Storm.Power; k > 0 { // little light comes through the clouds
		l = mixLight(l, lNight, 0.34*k*(1-p.Night))
	}
	// Rain and snow clouds pull the sky towards one flat grey.
	grey := l.on(hex(0x9aa6a8))
	for q := range p.Sky {
		p.Sky[q] = mix(p.Sky[q], grey, 0.45*w.Wet)
	}
	if k := w.Storm.Power; k > 0 { // slate above, a pale strip left at the horizon
		slate := [5]uint32{0x2b343f, 0x36424d, 0x46545d, 0x5d6c70, 0x7f8b86}
		for q := range p.Sky {
			p.Sky[q] = mix(p.Sky[q], l.on(hex(slate[q])), 0.8*k)
		}
	}
	horizon := p.Sky[4]
	p.Far = mix(l.on(mix(farHill[i], farHill[next], f)), horizon, 0.30)
	p.Near = mix(l.on(mix(nearHill[i], nearHill[next], f)), horizon, 0.12)
	p.NearDark = mix(p.Near, l.on(hex(0x2f4146)), 0.32)
	for a := range grass {
		for b := range grass[a] {
			p.Grass[a][b] = l.on(grass[a][b])
		}
	}
	for b := range snowRamp {
		p.Snow[b] = mix(l.on(snowRamp[b]), hex(moonSnow[b]), 0.55*p.Night)
	}
	for a, r := range [4][5]Color{blossom, greens, amber, russet} {
		for b := range r {
			p.Leaf[a][b] = l.on(r[b])
		}
	}
	for b := range wood {
		p.Wood[b] = l.on(wood[b])
	}
	p.Cloud = [3]Color{mix(p.Sky[4], l.on(hex(0xfbf6e8)), 0.65), mix(p.Sky[3], l.on(hex(0xe6e4dc)), 0.45), mix(p.Sky[2], l.on(hex(0xb8c0c4)), 0.4)}
	if k := w.Storm.Power; k > 0 {
		for q, c := range [3]uint32{0x6b7680, 0x515c67, 0x3b4550} {
			p.Cloud[q] = mix(p.Cloud[q], l.on(hex(c)), 0.85*k)
		}
	}
	p.Sun = mix(hex(0xfbedbb), hex(0xf2b765), clamp(1-math.Min(w.Hour-rise, set-w.Hour)/2, 0, 1))
	p.Moon = hex(0xeee9d2)
	p.Star = hex(0xd6dbd4)
	p.Rain = mix(p.Sky[4], l.on(hex(0xdfe8ea)), 0.5)
	for k, b := range [2][5]uint32{{0x2f3d4f, 0x4f6b80, 0xe9dcc0, 0x2a2a30, 0x14181f}, {0x4a3a35, 0x86664c, 0xe6d5b0, 0xd9a441, 0x1e1a1c}} {
		for i, c := range b {
			p.Bird[k][i] = l.on(hex(c))
		}
	}
	for i, c := range furColors {
		p.Fur[i] = l.on(hex(c))
	}
	for _, c := range "bBtgw" { // an owl one can find
		p.Fur[fur(c)] = mix(p.Fur[fur(c)], hex(furColors[fur(c)]), 0.38*p.Night)
	}
	p.Fur[fur('y')] = mix(p.Fur[fur('y')], hex(0xf2c14a), 0.6*p.Night) // eyes catch what light there is
	for i, c := range dyeColors {
		p.People[i] = l.on(hex(c))
	}
	copy(p.People[dye('a'):], p.Snow[:])
	p.Flake = [2]Color{mix(p.Snow[1], p.Star, 0.35*p.Night), mix(p.Snow[0], p.Star, 0.7*p.Night)}
	if w.Mood != (sim.MoodMix{}) {
		p.shade(w.Mood)
	}
	return p
}

// shade gives every colour the light of a mood. Colours stay flat; only the
// palette changes.
func (p *Palette) shade(m sim.MoodMix) {
	if k := m[3]; k > 0 { // dreamy skies run from periwinkle to rose, whatever the hour
		day := [5]uint32{0x8b90d6, 0xa79fdd, 0xc9b1e0, 0xebc3d8, 0xfbdccf}
		night := [5]uint32{0x1c1a45, 0x2a2459, 0x40306d, 0x5e3f7c, 0x86557f}
		for q := range p.Sky {
			p.Sky[q] = mix(p.Sky[q], mix(hex(day[q]), hex(night[q]), p.Night), 0.7*k)
		}
		air := p.Sky[4]
		p.Far, p.Near, p.NearDark = mix(p.Far, air, 0.4*k), mix(p.Near, air, 0.28*k), mix(p.NearDark, air, 0.18*k)
		for q := range p.Cloud {
			p.Cloud[q] = mix(p.Cloud[q], mix(air, p.Snow[0], 0.6-0.25*float64(q)), 0.6*k)
		}
	}
	on := func(cs []Color) {
		for i, c := range cs {
			r, g, b := c.rgb()
			grey := 0.30*r + 0.59*g + 0.11*b
			far := func(v, k float64) float64 { return grey + (v-grey)*k } // k above 1 is more colourful
			r0, g0, b0 := r, g, b
			add := func(k, r2, g2, b2 float64) { r, g, b = r+(r2-r0)*k, g+(g2-g0)*k, b+(b2-b0)*k }
			// Cozy is lamplight, melancholic drains the colour, epic deepens the
			// contrast, dreamy puts pale lilac air in between.
			add(m[0], r0*1.04+7, g0+1, b0*0.86)
			add(m[1], far(r0, 0.55)*0.88, far(g0, 0.55)*0.92, far(b0, 0.62)*0.98+4)
			add(m[2], far(r0, 1.22)*1.10-13, far(g0, 1.18)*1.08-13, far(b0, 1.18)*1.10-13)
			add(m[3], far(r0, 0.9)*0.86+34, far(g0, 0.9)*0.84+27, far(b0, 0.9)*0.86+36)
			cs[i] = rgb(r, g, b)
		}
	}
	on(p.Sky[:])
	for i := range p.Grass {
		on(p.Grass[i][:])
		on(p.Leaf[i][:])
	}
	for i := range p.Bird {
		on(p.Bird[i][:])
	}
	on(p.Snow[:])
	on(p.Wood[:])
	on(p.Cloud[:])
	on(p.Flake[:])
	on(p.People[:])
	on(p.Fur[:])
	for _, c := range []*Color{&p.Far, &p.Near, &p.NearDark, &p.Sun, &p.Moon, &p.Star, &p.Rain} {
		one := []Color{*c}
		on(one)
		*c = one[0]
	}
}
