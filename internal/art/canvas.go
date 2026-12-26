// Package art draws a sim.World as pixel art on a small canvas.
package art

import (
	"math"
	"unsafe"
)

// Color is packed so that its bytes in memory are R, G, B, A.
type Color uint32

func hex(v uint32) Color {
	return Color(v>>16&255 | v>>8&255<<8 | v&255<<16 | 0xff000000)
}

func (c Color) rgb() (r, g, b float64) {
	return float64(c & 255), float64(c >> 8 & 255), float64(c >> 16 & 255)
}

// brightness is a rough one, for comparing.
func brightness(c Color) int { return int(c>>16&255) + int(c>>8&255) + int(c&255) }

func rgb(r, g, b float64) Color {
	f := func(v float64) uint32 { return uint32(math.Max(0, math.Min(255, v+0.5))) }
	return Color(f(r) | f(g)<<8 | f(b)<<16 | 0xff000000)
}

func mix(a, b Color, t float64) Color {
	ar, ag, ab := a.rgb()
	br, bg, bb := b.rgb()
	return rgb(ar+(br-ar)*t, ag+(bg-ag)*t, ab+(bb-ab)*t)
}

type Canvas struct {
	W, H int
	Pix  []Color
	dots *[]Dot // when set, pixels are listed here instead of painted
}

func NewCanvas(w, h int) *Canvas { return &Canvas{W: w, H: h, Pix: make([]Color, w*h)} }

func (c *Canvas) Set(x, y int, col Color) {
	if x >= 0 && y >= 0 && x < c.W && y < c.H {
		if c.dots != nil {
			*c.dots = append(*c.dots, Dot{int16(x), int16(y), behindWood, col})
			return
		}
		c.Pix[y*c.W+x] = col
	}
}

func (c *Canvas) Rect(x, y, w, h int, col Color) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.Set(i, j, col)
		}
	}
}

// Line is a plain one-pixel line.
func (c *Canvas) Line(x0, y0, x1, y1 int, col Color) {
	c.line(x0, y0, x1, y1, func(x, y int) { c.Set(x, y, col) })
}

func (c *Canvas) line(x0, y0, x1, y1 int, set func(x, y int)) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x1-x0), sign(y1-y0)
	e := dx + dy
	for {
		set(x0, y0)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * e
		if e2 >= dy {
			e += dy
			x0 += sx
		}
		if e2 <= dx {
			e += dx
			y0 += sy
		}
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func sign(a int) int {
	if a > 0 {
		return 1
	}
	if a < 0 {
		return -1
	}
	return 0
}

func round(v float64) int { return int(math.Floor(v + 0.5)) }

var bayer = [16]float64{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}

// dither is an ordered 4x4 threshold in 0..1.
func dither(x, y int) float64 { return (bayer[(y&3)*4+x&3] + 0.5) / 16 }

// hash2 is a fixed random value in 0..1 for a pixel.
func hash2(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64((h^h>>16)&0xffff) / 65536
}

func clamp(v, lo, hi float64) float64 { return max(lo, min(hi, v)) }

func smooth(a, b, x float64) float64 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

// Hex makes a colour from 0xRRGGBB.
func Hex(v uint32) Color { return hex(v) }

// Bytes is the canvas as RGBA bytes, without copying.
func (c *Canvas) Bytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&c.Pix[0])), len(c.Pix)*4)
}
