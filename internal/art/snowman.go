package art

import "github.com/aable0/willow/internal/sim"

// The snowman from its first face to the last bit of snow in spring.

var snowball = [4]drawing{
	draw(2, ".AA..", "AaaA.", "aaaAc", "AaAcC", ".AcC."),
	draw(3, "..AaA..", ".AaaaA.", "AaaaaAc", "AaaaaAc", "AaaaAcC", ".AAAcC.", "..ccC.."),
	draw(4, "..AaaA...", ".AaaaaA..", "AaaaaaaA.", "AaaaaaaAc", "AaaaaaAAc", "AaaaaaAcC", ".AaaAAcC.", "..AAAccC.", "...ccC..."),
	draw(5, "...AaaaA...", "..AaaaaaA..", ".AaaaaaaaA.", "AaaaaaaaaAc", "AaaaaaaaaAc", "AaaaaaaaAAc", "AaaaaaaaAcC", ".AaaaaAAcC.", ".AAaaAAccC.", "..AAAAccC..", "....ccC...."),
}

var (
	snowmanBuilt = [3]drawing{
		draw(7,
			".....aaaA.......",
			"....aakakA......",
			"....aaaaAc......",
			".....aaAc.......",
			"....aaaaaA...N..",
			"N...aaaaAAc.N...",
			".NNaaaakaAAN....",
			"..NaaaaaaANc....",
			"...aaaakaAAc....",
			"....aaaaAAc.....",
			"...aaaaaaaAAc...",
			"..aaaaaaaaAAcc..",
			"..aaaaaaaaAAcC..",
			"..aaaaaaaAAAcC..",
			"...aaaaaAAAcC...",
			"....AAAAcccC...."),
		draw(7,
			".....aaaA.......",
			"....aakakA......",
			"....aaaazzz.....",
			".....aaAc.......",
			"....rrrrrrR..N..",
			"N...aarraAAc.N..",
			".NNaaarRaAAcN...",
			"..NaaaRakAANc...",
			"...aaaaaaAAcc...",
			"....aaaakAcc....",
			"...aaaaaaaAAc...",
			"..aaaaaaaaAAcc..",
			"..aaaaaaaaAAcC..",
			"..aaaaaaaAAAcC..",
			"...aaaaaAAAcC...",
			"....AAAAcccC...."),
		draw(7,
			"......ggg.......",
			".....ggggG......",
			".....GGGGG......",
			".....aaaAc......",
			"....aakakAc.....",
			"....aaaazzz.....",
			".....aaaAc......",
			"....rrrrrrR..N..",
			"N...aarraAAc.N..",
			".NNaaarRaAAcN...",
			"..NaaaRakAANc...",
			"...aaaaaaAAcc...",
			"....aaaakAcc....",
			"...aaaaaaaAAc...",
			"..aaaaaaaaAAcc..",
			"..aaaaaaaaAAcC..",
			"..aaaaaaaAAAcC..",
			"...aaaaaAAAcC...",
			"....AAAAcccC...."),
	}
	snowmanMelts = [3]drawing{ // from the last bit up
		draw(7,
			"......ggg.......",
			".....ggggG...N..",
			".N..GGGGGG..N...",
			"..NAAaarrzzAc...",
			".AAAcAAAAcccCC.."),
		draw(7,
			".......ggg......",
			"......ggggG.....",
			".....GGGGGG.....",
			"....aakakAAc....",
			"N...rrrrzzrR.N..",
			".NNaaarraAAcNc..",
			".aaaaaRaaAAAccC.",
			"..AAAAAAAcccCC.."),
		draw(7,
			"......ggg.......",
			".....ggggG......",
			".....GGGGG......",
			"....aakakAc.....",
			"....aaaazzz.....",
			"....rrrrrrR.....",
			"N...aarrAAAc.N..",
			".NNaaaRakAAcN...",
			"...aaaaaaAAcc...",
			"..aaaaaaaaAAcc..",
			"..aaaaaaaAAAcC..",
			"...aaaAAAAccC..."),
	}
)

func (r *Renderer) snowman(w *sim.World) {
	s := w.Visits.Snowman
	d := &snowmanBuilt[max(1, min(s.Stage, 3))-1]
	if i := int(s.Whole * 4); s.Whole < 0.88 { // loses shape soon, and in three steps
		d = &snowmanMelts[min(i, 2)]
	}
	fx, fy := w.SnowmanAt()
	x, y := round(fx), round(fy)
	r.underfoot(w, x-5, x+7, y+1)
	for _, p := range d.dots {
		r.C.Set(x+p.x, y+p.y, r.pal.People[p.c])
	}
}
