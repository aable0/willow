package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/aable0/willow/internal/app"
	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/gpu"
	"github.com/aable0/willow/internal/sim"
	"github.com/aable0/willow/internal/ui"
)

const help = `willow - a pixel art tree on your desktop

  willow                        start the wallpaper
  willow set NAME VALUE         wind -1..1 (left, right), lift -1..1 (down, up),
                                shift 0..1 (swings every way), gusts 0..1,
                                leaves 0..1, height 0..1, gravity -1..2, growth 0..1,
                                birds 0..1, flock 0..1, perch 0..1,
                                grass 0..1 (how dense), grass-height, grass-motion, patches
                                and flowers 0..1; 0.5 is the usual meadow,
                                dance 0..1, sync 0..0.6 seconds,
                                season auto|spring|summer|autumn|winter|0..4,
                                time auto|21:30, weather auto|clear|rain|snow,
                                music on|off, cycle on|off
  willow set mood NAME          cozy, melancholic, epic, dreamy or none
  willow set mouse on|off       whether the mouse stirs the air and the tree
  willow set gentle on|off      everything moves less and slower, for tired eyes
  willow set storm on|off       everything goes wild; your settings come back after it
  willow set EXTRA on|off       fireflies, seeds, geese, meteors, mist, splashes,
                                visitors, wonders (rare events), village, animals, swing, or extras for all of them
  willow set EFFECT on|off      beams, halo, edge, haze, corners, or effects for all;
                                effects off brings the plain picture back
  willow set look NAME          paint in few colours: pocket, ink, sepia, amber, frost or none
  willow set screen NAME        imitate an old display: grid, scan or none
  willow add NAME STEP          step from the current value: add wind -0.1
  willow toggle music|cycle|mouse|gentle|storm|EXTRA|EFFECT
  willow replant [SEED]         grow a new tree from a sapling. A seed is any word or number and
                                always gives the same tree; words come in several shapes
  willow save | next            keep this tree, or show the next kept one
  willow visit [NAME]           call somebody: guitarist, photographer, picnic, kite, snowman,
                                otgw, aviator, wish, aliens, newyear, train, meteors,
                                nest, squirrel, owl, fox, hedgehog, swing;
                                none sends them away
  willow gust | shake | startle
  willow panel                  open or close the panel
  willow front                  bring it in front of all windows, or send it back
  willow status | quit
  willow render -o FILE.png     draw a picture without a desktop (render -h);
                                with -o FILE.gif a short animation

Click the hill or sky for the panel. Click the tree to shake it.
Sweep the mouse for a breeze.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "willow:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return app.Run()
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(help)
		return nil
	case "render":
		return render(args[1:])
	}
	ans, err := app.Send(args)
	if err == nil && ans != "ok" {
		fmt.Println(ans)
	}
	return err
}

// switches turns on the named switches out of all.
func switches(list string, all []string, get func(string) *bool) error {
	for _, n := range strings.Split(list, ",") {
		if n == "all" {
			for _, m := range all {
				*get(m) = true
			}
		} else if e := get(n); e != nil {
			*e = true
		} else if n != "" && n != "none" {
			return fmt.Errorf("unknown name %q, use: %s", n, strings.Join(all, ", "))
		}
	}
	return nil
}

func render(args []string) error {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	p := sim.DefaultParams()
	out := fs.String("o", "tree.png", "output file")
	tree := fs.String("seed", "1", "tree seed, a number or a word")
	age := fs.Float64("age", 1, "maturity 0..1")
	run := fs.Float64("run", 3, "seconds to simulate first")
	scale := fs.Int("scale", 3, "pixel size")
	w := fs.Int("w", 320, "canvas width")
	h := fs.Int("h", 200, "canvas height")
	wet := fs.Bool("wet", false, "rain or snow")
	fs.Float64Var(&p.Wind, "wind", p.Wind, "")
	fs.Float64Var(&p.Leaves, "leaves", p.Leaves, "")
	fs.Float64Var(&p.Height, "height", p.Height, "")
	fs.Float64Var(&p.Gravity, "gravity", p.Gravity, "")
	fs.Float64Var(&p.Season, "season", 1.5, "")
	fs.Float64Var(&p.Time, "time", 12, "")
	panel := fs.Int("panel", 0, "show panel page 1..9")
	fs.Float64Var(&p.Lift, "lift", p.Lift, "")
	fs.Float64Var(&p.Shift, "shift", 0, "")
	fs.Float64Var(&p.Turf.Density, "grass", p.Turf.Density, "")
	fs.Float64Var(&p.Turf.Height, "grass-height", p.Turf.Height, "")
	fs.Float64Var(&p.Turf.Motion, "grass-motion", p.Turf.Motion, "")
	fs.Float64Var(&p.Turf.Patches, "patches", p.Turf.Patches, "")
	fs.Float64Var(&p.Turf.Flowers, "flowers", p.Turf.Flowers, "")
	fs.Float64Var(&p.Birds, "birds", p.Birds, "")
	fs.Float64Var(&p.Perch, "perch", p.Perch, "")
	fs.BoolVar(&p.Music, "music", false, "")
	extras := fs.String("extras", "", "comma-separated extras to show, all or none")
	mood := fs.String("mood", "", "cozy, melancholic, epic or dreamy")
	effects := fs.String("fx", "", "comma-separated effects to show, all or none; needs OpenGL ES 3")
	fs.StringVar(&p.Effects.Look, "look", "", "pocket, ink, sepia, amber or frost")
	visit := fs.String("visit", "", "somebody who comes by: "+strings.Join(sim.VisitNames(), ", "))
	length := fs.Float64("len", 6, "seconds of animation for a .gif")
	speed := fs.Int("speed", 1, "how many times faster a .gif runs")
	year := fs.Bool("year", false, "let a whole year pass in a .gif")
	fs.BoolVar(&p.Storm, "storm", false, "storm mode")
	fs.BoolVar(&p.Cycle, "cycle", false, "time-lapse: a year in four minutes")
	fs.Parse(args)
	p.Extras = sim.Extras{}
	p.Mood = sim.Mood(*mood)
	look := p.Effects.Look
	p.Effects = sim.Effects{Look: look}
	if err := errors.Join(switches(*extras, sim.ExtraNames, p.Extras.Get), switches(*effects, sim.EffectNames, p.Effects.Get)); err != nil {
		return err
	}
	p.SeasonAuto, p.TimeAuto = false, false
	p.Weather = sim.WeatherClear
	if *wet {
		p.Weather = sim.WeatherWet
	}
	seed, name, err := sim.SeedOf(*tree)
	if err != nil {
		return err
	}
	now := time.Now()
	wd := sim.NewWorld(*w, *h, p, seed, now)
	wd.Tree.SetMature(*age, p.Height, wd.Foliage())
	wd.SettleSnow()
	wd.Step(0, now, sim.Music{})
	if *visit != "" {
		if _, err := wd.Visit(*visit); err != nil {
			return err
		}
	}
	for t := 0.0; t < *run; t += 1.0 / 60 {
		wd.Step(1.0/60, now, sim.Music{})
	}
	r := art.NewRenderer(*w, *h)
	draw := func() *art.Canvas { return r.Draw(wd) }
	if p.Effects != (sim.Effects{}) {
		runtime.LockOSThread()
		if err := gpu.OpenOffscreen(); err != nil {
			return err
		}
		g, err := gpu.New(*w, *h)
		if err != nil {
			return err
		}
		c := art.NewCanvas(*w, *h)
		draw = func() *art.Canvas {
			g.Paint(r.Prepare(wd))
			g.Read(c.Pix)
			return c
		}
	}
	if strings.HasSuffix(*out, ".gif") {
		frames, start := int(*length*20), p.Season
		next := func() {
			steps := 3 * max(1, *speed)
			for range steps {
				if *year {
					wd.P.Season = math.Mod(wd.P.Season+4/float64(frames*steps), 4)
				}
				wd.Step(1.0/60, now, sim.Music{})
			}
		}
		if *year { // a year ahead, so that the end meets the beginning
			wd.Hurry = 240 / *length // the time-lapse takes four minutes
			for range frames {
				next()
			}
			wd.P.Season = start
		}
		return saveGIF(*out, *scale, frames, func() *art.Canvas {
			next()
			return draw()
		})
	}
	c := draw()
	pn := ui.New()
	pn.Open = *panel > 0
	pn.Page = *panel - 1
	pn.Draw(c, &wd.P, ui.Status{Season: wd.Season, Hour: wd.Hour, Tree: name, KeptCount: 2, Heard: true, Energy: 0.6, Beat: 0.8, Parts: sim.Parts{Kick: 1, Bass: 0.8, Snare: 1, Hats: 0.6, Pads: 0},
		Welcoming: wd.Welcoming(), Guests: wd.Guests(), Period: 0.5, WindX: wd.Wind.At(wd.RootX()), WindY: wd.Wind.Up(wd.RootX())})
	return savePNG(*out, c, *scale)
}
