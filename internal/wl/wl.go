// Package wl puts one full-screen surface on the desktop background layer and
// shows a small RGBA image on it, scaled up by a whole number.
//
// All functions must be called from one OS thread.
package wl

/*
#cgo pkg-config: wayland-client wayland-egl egl glesv2
#cgo CFLAGS: -O2 -Wno-unused-parameter
#include "shim.h"
*/
import "C"

import (
	"errors"
	"unsafe"
)

type EventKind int

const (
	Motion EventKind = iota + 1
	Leave
	Button
	Key
)

// LeftButton is the Linux code for the main mouse button.
const LeftButton = 0x110

type Event struct {
	Kind    EventKind
	X, Y    float64 // physical pixels
	Code    int
	Pressed bool
}

var ErrClosed = errors.New("the desktop closed the wallpaper surface")

func Open() error {
	var buf [256]C.char
	if C.pt_open(&buf[0], C.int(len(buf))) != 0 {
		msg := C.GoString(&buf[0])
		C.pt_close()
		return errors.New(msg)
	}
	return nil
}

func Close() { C.pt_close() }

// Pump waits up to timeoutMS (-1 = forever) for desktop events or data on wakeFD.
func Pump(timeoutMS, wakeFD int) error {
	switch C.pt_pump(C.int(timeoutMS), C.int(wakeFD)) {
	case 0:
		return nil
	case 1:
		return ErrClosed
	}
	return errors.New("lost the Wayland connection")
}

func NextEvent() (Event, bool) {
	var e C.pt_event
	if C.pt_next_event(&e) == 0 {
		return Event{}, false
	}
	return Event{EventKind(e._type), float64(e.x), float64(e.y), int(e.button), e.pressed != 0}, true
}

// CanDraw reports whether the compositor wants a new frame. It stays false
// while the surface cannot be seen.
func CanDraw() bool { return C.pt_can_draw() != 0 }

// Size is the surface size in physical pixels.
func Size() (int, int) {
	var w, h C.int
	C.pt_size(&w, &h)
	return int(w), int(h)
}

// Draw shows pix (w*h RGBA) with every pixel drawn scale x scale.
func Draw(pix []byte, w, h, scale int) error {
	if len(pix) < w*h*4 {
		return errors.New("wl: short pixel buffer")
	}
	if C.pt_draw(0, unsafe.Pointer(&pix[0]), C.int(w), C.int(h), C.int(scale)) != 0 {
		return errors.New("wl: swap failed")
	}
	return nil
}

// DrawTexture shows a w*h GL texture made in this package's context.
func DrawTexture(tex uint32, w, h, scale int) error {
	if C.pt_draw(C.uint(tex), nil, C.int(w), C.int(h), C.int(scale)) != 0 {
		return errors.New("wl: swap failed")
	}
	return nil
}

// SetScreen picks an old display to imitate: 0 none, 1 a pixel grid, 2 scan lines.
func SetScreen(kind int) { C.pt_set_screen(C.int(kind)) }

func probeTexture(tex uint32, w, h, scale, x, y int) uint32 {
	return uint32(C.pt_probe(C.uint(tex), nil, C.int(w), C.int(h), C.int(scale), C.int(x), C.int(y)))
}

// SetFront raises the surface above all windows, or returns it to the background.
func SetFront(front bool) {
	f := C.int(0)
	if front {
		f = 1
	}
	C.pt_set_front(f)
}

// probe draws pix off screen and returns the colour of one physical pixel.
func probe(pix []byte, w, h, scale, x, y int) uint32 {
	return uint32(C.pt_probe(0, unsafe.Pointer(&pix[0]), C.int(w), C.int(h), C.int(scale), C.int(x), C.int(y)))
}
