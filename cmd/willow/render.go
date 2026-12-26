package main

import (
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"

	"github.com/aable0/willow/internal/art"
)

func savePNG(path string, c *art.Canvas, scale int) error {
	img := image.NewRGBA(image.Rect(0, 0, c.W*scale, c.H*scale))
	for y := 0; y < c.H*scale; y++ {
		for x := 0; x < c.W*scale; x++ {
			v := c.Pix[y/scale*c.W+x/scale]
			img.SetRGBA(x, y, color.RGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// saveGIF records frames at 20 a second. Pixel art has few colours, so each
// frame normally keeps its exact ones; pixels that did not change stay clear,
// which keeps the file small.
func saveGIF(path string, scale, frames int, next func() *art.Canvas) error {
	var g gif.GIF
	var last []art.Color
	for n := 0; n < frames; n++ {
		c := next()
		index := map[art.Color]uint8{}
		pal := color.Palette{color.RGBA{}}
		img := image.NewPaletted(image.Rect(0, 0, c.W*scale, c.H*scale), nil)
		for i, v := range c.Pix {
			k := uint8(0)
			if last == nil || last[i] != v {
				var ok bool
				if k, ok = index[v]; !ok {
					rgb := color.RGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255}
					if len(pal) < 256 {
						k = uint8(len(pal))
						pal = append(pal, rgb)
					} else {
						k = uint8(pal[1:].Index(rgb) + 1)
					}
					index[v] = k
				}
			}
			if k == 0 {
				continue
			}
			x0, y0 := i%c.W*scale, i/c.W*scale
			for y := y0; y < y0+scale; y++ {
				row := img.Pix[y*img.Stride:]
				for x := x0; x < x0+scale; x++ {
					row[x] = k
				}
			}
		}
		img.Palette = pal
		last = append(last[:0], c.Pix...)
		g.Image, g.Delay, g.Disposal = append(g.Image, img), append(g.Delay, 5), append(g.Disposal, gif.DisposalNone)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := gif.EncodeAll(f, &g); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
