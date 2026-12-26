package wl

import (
	"encoding/binary"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/gpu"
	"github.com/aable0/willow/internal/sim"
)

// Every canvas pixel must land on its own scale x scale block, right way up,
// with its exact colour. Nothing is shown: the surface never gets a buffer.
func TestPixelsLandExactly(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("needs a Wayland desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := Open(); err != nil {
		t.Skip(err)
	}
	defer Close()
	pw, ph := Size()
	const scale = 6
	w, h := (pw+scale-1)/scale, (ph+scale-1)/scale
	pix := make([]byte, w*h*4)
	want := func(x, y int) uint32 { return uint32(x&255) | uint32(y&255)<<8 | uint32((x*7+y*13)&255)<<16 | 255<<24 }
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			binary.LittleEndian.PutUint32(pix[(y*w+x)*4:], want(x, y))
		}
	}
	for _, p := range [][2]int{{0, 0}, {5, 5}, {6, 5}, {5, 6}, {pw / 2, ph / 3}, {pw - 1, 0}, {0, ph - 1}, {pw - 1, ph - 1}, {101, 743}} {
		if got := probe(pix, w, h, scale, p[0], p[1]); got != want(p[0]/scale, p[1]/scale) {
			t.Errorf("screen pixel %v: %08x, want %08x", p, got, want(p[0]/scale, p[1]/scale))
		}
	}
}

// The same for a picture painted by the shaders, which never leaves the GPU.
func TestShaderPictureLandsExactly(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("needs a Wayland desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := Open(); err != nil {
		t.Skip(err)
	}
	defer Close()
	pw, ph := Size()
	const scale = 6
	w, h := (pw+scale-1)/scale, (ph+scale-1)/scale
	g, err := gpu.New(w, h)
	if err != nil {
		t.Skip(err)
	}
	defer g.Free()
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	world := sim.NewWorld(w, h, sim.DefaultParams(), 1, now)
	world.Tree.SetMature(1, 1, world.Foliage())
	r := art.NewRenderer(w, h)
	want := make([]art.Color, w*h)
	for i := 0; i < 30; i++ { // painting and showing take turns, as in the app
		world.Step(1.0/60, now, sim.Music{})
		g.Paint(r.Prepare(world))
		g.Read(want)
		x, y := (i*379+11)%pw, (i*i*97+5)%ph
		if got := probeTexture(g.Texture(), w, h, scale, x, y); got != uint32(want[y/scale*w+x/scale]) {
			t.Errorf("frame %d, screen pixel %d,%d: %08x, want %08x", i, x, y, got, want[y/scale*w+x/scale])
		}
	}
}

// The imitated displays only darken the edge of each pixel: a grid leaves the
// rest untouched, scan lines keep every row's brightest line close to it.
func TestScreensKeepColours(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("needs a Wayland desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := Open(); err != nil {
		t.Skip(err)
	}
	defer Close()
	defer SetScreen(0)
	pw, ph := Size()
	const scale = 6
	w, h := (pw+scale-1)/scale, (ph+scale-1)/scale
	pix := make([]byte, w*h*4)
	for i := range pix {
		pix[i] = 200
	}
	red := func(kind, x, y int) int {
		SetScreen(kind)
		return int(probe(pix, w, h, scale, x, y) & 255)
	}
	for i := 0; i < 40; i++ {
		x, y := (i*379+11)%(w-2)*scale, (i*97+5)%(h-2)*scale
		if v := red(0, x, y+5); v != 200 {
			t.Fatalf("plain: %d at %d,%d", v, x, y)
		}
		if in, edge := red(1, x+2, y+2), red(1, x+5, y+2); in != 200 || edge > 180 || edge < 140 {
			t.Errorf("grid at %d,%d: inside %d, edge %d", x, y, in, edge)
		}
		best, worst := 0, 255
		for k := 0; k < scale; k++ {
			v := red(2, x, y+k)
			best, worst = max(best, v), min(worst, v)
		}
		if best < 195 || worst > 185 || worst < 130 {
			t.Errorf("scan lines at %d,%d: %d to %d", x, y, worst, best)
		}
	}
}
