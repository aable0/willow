package art

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"sort"
	"testing"

	"github.com/aable0/willow/internal/sim"
)

// Every pose somebody can take needs a drawing that stands on the ground. Set
// WILLOW_SHEET to a file name to get all drawings on one sheet.
func TestDrawings(t *testing.T) {
	var parts []part
	for p, fs := range drawings {
		parts = append(parts, p)
		for i, d := range fs {
			lowest := -99
			for _, q := range d.dots {
				lowest = max(lowest, q.y)
			}
			if lowest != 0 && p.pose != sim.SwingOn || d.high < 12 || d.high > 24 {
				t.Errorf("%v frame %d: lowest row %d, %d rows", p, i, lowest, d.high)
			}
		}
	}
	name := os.Getenv("WILLOW_SHEET")
	if name == "" {
		return
	}
	sort.Slice(parts, func(i, j int) bool {
		return parts[i].who < parts[j].who || parts[i].who == parts[j].who && parts[i].pose < parts[j].pose
	})
	const cw, ch, cols, z = 26, 27, 14, 5
	var cells []func(c *Canvas, x, y int)
	r := NewRenderer(320, 200)
	for _, snow := range []float64{0, 1} {
		w := wildWorld(1.5, 12, 0, false)
		if snow > 0 {
			w = wildWorld(3.4, 12, 0, false)
		}
		w.Snow = snow
		pal := buildPalette(w)
		for _, p := range parts {
			for i := range drawings[p] {
				cells = append(cells, func(c *Canvas, x, y int) {
					r.C, r.pal = c, pal
					r.figure(w, &sim.Figure{Who: p.who, Pose: p.pose, Frame: i, X: float64(x), Y: float64(y)})
				})
			}
		}
	}
	rows := (len(cells) + cols - 1) / cols
	c := NewCanvas(cols*cw, rows*ch)
	for i := range c.Pix {
		c.Pix[i] = hex(0x7a9a60)
		if (i%c.W/cw+i/c.W/ch)%2 == 0 {
			c.Pix[i] = hex(0x86a56b)
		}
	}
	for i, f := range cells {
		f(c, i%cols*cw+9, i/cols*ch+ch-3)
	}
	img := image.NewRGBA(image.Rect(0, 0, c.W*z, c.H*z))
	for y := range c.H * z {
		for x := range c.W * z {
			r, g, b := c.Pix[y/z*c.W+x/z].rgb()
			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, img)
}
