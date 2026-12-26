// Package gpu paints an art.Frame with OpenGL ES 3 shaders into a small
// texture. All functions must run on the thread that owns the GL context.
package gpu

/*
#cgo pkg-config: egl glesv2
#cgo CFLAGS: -O2
#include "gpu.h"
*/
import "C"

import (
	"errors"
	"unsafe"

	"github.com/aable0/willow/internal/art"
)

// The C side reads these structs byte by byte.
var (
	_ [32]byte = [unsafe.Sizeof(art.Limb{})]byte{}
	_ [12]byte = [unsafe.Sizeof(art.Dot{})]byte{}
	_ [44]byte = [unsafe.Sizeof(art.BladeInfo{})]byte{}
	_ [40]byte = [unsafe.Sizeof(art.LeafInfo{})]byte{}
)

type Painter struct {
	w, h            int
	layout, species int
	sky, growth     int
	fx              bool
	over            int
}

func call(f func(buf *C.char, n C.int) C.int) error {
	var buf [1024]C.char
	if f(&buf[0], C.int(len(buf))) != 0 {
		return errors.New("gpu: " + C.GoString(&buf[0]))
	}
	return nil
}

// New sets up shaders for a canvas of w x h pixels.
func New(w, h int) (*Painter, error) {
	err := call(func(b *C.char, n C.int) C.int { return C.gpu_init(C.int(w), C.int(h), b, n) })
	if err != nil {
		C.gpu_free()
		return nil, err
	}
	return &Painter{w: w, h: h}, nil
}

func (p *Painter) Free() { C.gpu_free() }

func ptr[T any](s []T) unsafe.Pointer {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Pointer(&s[0])
}

// Paint draws the frame into the painter's texture.
func (p *Painter) Paint(f *art.Frame) {
	if f.Layout != p.layout {
		p.layout = f.Layout
		C.gpu_layout(ptr(f.Hill), ptr(f.Ridge), ptr(f.Blades), C.int(len(f.Blades)))
	}
	if f.Species != p.species {
		p.species = f.Species
		C.gpu_leaves(ptr(f.Leaves), C.int(len(f.Leaves)))
	}
	var base, grown, over unsafe.Pointer
	panel := C.int(0)
	if f.Sky != p.sky {
		p.sky, base = f.Sky, ptr(f.Base)
	}
	if f.Growth != p.growth {
		p.growth, grown = f.Growth, ptr(f.Grown)
	}
	if f.HasOverlay() {
		panel = 1
		if f.Drawn != p.over {
			p.over, over = f.Drawn, ptr(f.Over)
		}
	}
	var x *C.float
	if f.FX {
		if !p.fx {
			f.X[art.XBlend] = 1 // nothing to blend with yet
		}
		x = (*C.float)(unsafe.Pointer(&f.X[0]))
	}
	p.fx = f.FX
	C.gpu_frame(base, over, panel, grown, (*C.float)(ptr(f.Patches)), C.int(len(f.Patches)/4),
		(*C.float)(ptr(f.Clouds)), C.int(len(f.Clouds)), (*C.float)(ptr(f.Nodes)), C.int(len(f.Nodes)/8),
		ptr(f.Limbs), C.int(len(f.Limbs)), ptr(f.Dots), C.int(len(f.Dots)), ptr(f.Front), C.int(len(f.Front)), unsafe.Pointer(&f.Palette[0]), (*C.float)(unsafe.Pointer(&f.U[0])),
		x, unsafe.Pointer(&f.Ink[0]), (*C.float)(ptr(f.Flies)), C.int(len(f.Flies)/3))
}

// Texture is the GL name of the finished picture.
func (p *Painter) Texture() uint32 { return uint32(C.gpu_texture()) }

// Read copies the finished picture back, for tests and saved images.
func (p *Painter) Read(dst []art.Color) {
	if len(dst) < p.w*p.h {
		panic("gpu: short buffer")
	}
	C.gpu_read(unsafe.Pointer(&dst[0]))
}

// OpenOffscreen makes a GL context with no window, for tests.
func OpenOffscreen() error {
	return call(func(b *C.char, n C.int) C.int { return C.gpu_offscreen_open(b, n) })
}

func CloseOffscreen() { C.gpu_offscreen_close() }
