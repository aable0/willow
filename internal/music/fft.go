package music

import (
	"math"
	"math/bits"
	"math/cmplx"
)

// turns holds the rotations of a transform of fftSize points.
var turns = func() (t [fftSize / 2]complex128) {
	for i := range t {
		t[i] = cmplx.Rect(1, -2*math.Pi*float64(i)/fftSize)
	}
	return t
}()

// fft is an in-place radix-2 transform; len(x) must be a power of two, at most
// fftSize.
func fft(x []complex128) {
	n := len(x)
	shift := bits.LeadingZeros64(uint64(n)) + 1
	for i := range x {
		if j := int(bits.Reverse64(uint64(i)) >> shift); i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half, step := size/2, fftSize/size
		for s := 0; s < n; s += size {
			lo, hi := x[s:s+half], x[s+half:s+size]
			for k := range lo {
				a, b := lo[k], hi[k]*turns[k*step]
				lo[k], hi[k] = a+b, a-b
			}
		}
	}
}
