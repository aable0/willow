package music

import (
	_ "embed"
	"encoding/binary"
	"math"
)

// The net hears the drums and the bass. It is small, and was taught with songs
// whose drums had been separated from the rest, so it has learned which rise is
// a kick and which is only a plucked bass.

const (
	nLook  = 33 // bands it looks at
	nSeen  = 16 // what it makes of one frame
	nPast  = 8  // frames it looks back from the one it judges
	nAhead = 3  // and forward: a drum is known by how it goes on
	nSpan  = nPast + 1 + nAhead
	nThink = 32
	nHeard = 4 // kick, snare, hat, bass
)

// lookAt holds the edges of the bands in bins: one by one in the low end, where
// a kick and a bass must be told apart, wider and wider above.
var lookAt = [nLook + 1]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 14, 16, 19, 22, 26, 30, 35, 41, 48, 57, 67, 79, 93, 110, 130, 153, 181, 213, 252, 297, 351, 414, 491}

// look sums up a spectrum in bands, on a scale of loudness, relative to ref.
func look(mag []float64, ref float64) (out [nLook]float32) {
	k := 1 / math.Max(ref, 1e-9)
	for i := range out {
		sum := 0.0
		for _, m := range mag[lookAt[i]:lookAt[i+1]] {
			sum += m * m
		}
		out[i] = float32(math.Log1p(1000*k*math.Sqrt(sum)) / 6)
	}
	return out
}

//go:embed net.bin
var netFile []byte

// weights as they lie in net.bin.
type weights struct {
	Mean, Width [nLook]float32
	See         [nSeen][nLook]float32
	SeeBias     [nSeen]float32
	Think       [nThink][nSpan * nSeen]float32
	ThinkBias   [nThink]float32
	Hear        [nHeard][nThink]float32
	HearBias    [nHeard]float32
}

var learned = func() *weights {
	w := &weights{}
	if n, err := binary.Decode(netFile, binary.LittleEndian, w); err != nil || n != len(netFile) {
		panic("music: net.bin does not fit the net")
	}
	return w
}()

// net keeps what it has seen in the latest frames.
type net struct {
	seen [nSpan * nSeen]float32 // oldest frame first
}

// hear takes the next frame and returns, for the frame nAhead before it, how
// sure it is of a kick, a snare and a hi-hat starting there, and the level of
// the bass. All are between 0 and 1.
func (n *net) hear(x *[nLook]float32) (out [nHeard]float32) {
	w := learned
	copy(n.seen[:], n.seen[nSeen:])
	now := n.seen[len(n.seen)-nSeen:]
	for i := range now {
		sum := w.SeeBias[i]
		for j, v := range x {
			sum += w.See[i][j] * (v - w.Mean[j]) / w.Width[j]
		}
		now[i] = max(0, sum)
	}
	var think [nThink]float32
	for i := range think {
		sum := w.ThinkBias[i]
		row := &w.Think[i]
		for j, v := range &n.seen {
			sum += row[j] * v
		}
		think[i] = max(0, sum)
	}
	for i := range out {
		sum := w.HearBias[i]
		for j, v := range think {
			sum += w.Hear[i][j] * v
		}
		out[i] = float32(1 / (1 + math.Exp(-float64(sum))))
	}
	return out
}
