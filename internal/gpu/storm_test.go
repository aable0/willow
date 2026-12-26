package gpu

import (
	"testing"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/sim"
)

// Rain, clouds and lightning must look the same from both painters.
func TestStormMatchesTheReference(t *testing.T) {
	offscreen(t)
	for _, s := range []scene{
		{"storm", 320, 200, 1.6, 15, 0.3, 0, 0.75, 1, false, 295160835, 60},
		{"blizzard", 384, 216, 3.4, 22, -0.3, 0, 0.75, 1, false, 295160835, 60},
	} {
		w := s.world()
		w.P.Storm = true
		p, err := New(s.w, s.h)
		if err != nil {
			t.Fatal(err)
		}
		r, cpu := art.NewRenderer(s.w, s.h), art.NewRenderer(s.w, s.h)
		got := make([]art.Color, s.w*s.h)
		worst, sky, bolts := 0, 0, 0
		for at := range 40 * 60 {
			w.Step(1.0/60, w.Now, sim.Music{})
			if at%97 != 96 && (len(w.Storm.Bolts) == 0 || at%20 != 0) {
				continue
			}
			bolts += len(w.Storm.Bolts)
			want := cpu.Draw(w)
			p.Paint(r.Prepare(w))
			p.Read(got)
			diff, high := 0, 0
			for k := range got {
				if got[k] != want.Pix[k] {
					diff++
					if k/s.w < s.h/4 {
						high++ // clouds and bolts, above most of the tree
					}
				}
			}
			worst, sky = max(worst, diff), max(sky, high)
		}
		t.Logf("%s: at worst %d pixels, %d of them in the sky, %d pictures with a bolt", s.name, worst, sky, bolts)
		// In a gale some blades of grass land one pixel over, storm or not.
		if worst > s.w*s.h/200 || sky > 40 || bolts == 0 {
			t.Errorf("%s: %d pixels differ, %d in the sky, %d bolts", s.name, worst, sky, bolts)
		}
		p.Free()
	}
}
