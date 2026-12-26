// Package app runs the tree as a wallpaper.
package app

import (
	"fmt"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/aable0/willow/internal/art"
	"github.com/aable0/willow/internal/gpu"
	"github.com/aable0/willow/internal/music"
	"github.com/aable0/willow/internal/sim"
	"github.com/aable0/willow/internal/ui"
	"github.com/aable0/willow/internal/wl"
)

type app struct {
	world   *sim.World
	rend    *art.Renderer
	gpu     *gpu.Painter // nil when the CPU paints
	panel   *ui.Panel
	music   music.Listener
	vis     *visibility
	tree    string                // the seed of the tree, as it was typed
	kept    []string              // favourites
	wishes  map[string][]sim.Wish // cloths on the trees that are not shown now
	path    string
	scale   int
	front   bool
	quit    bool
	dirty   bool // settings changed since the last save
	touched bool // input since the panel was drawn
	panelAt time.Time
	heard   sim.Music
	mouse   struct {
		x, y float64
		at   time.Time
		on   bool
	}
	frames      int
	cost        [3]time.Duration // simulate, paint, hand to the GPU
	since       time.Time
	note, snare float64 // latest hits, fading, for the lamps in the panel
}

// canvasFor picks the whole-number pixel size that gives about 200 rows.
func canvasFor(w, h int) (cw, ch, scale int) {
	scale = max(1, int(math.Round(float64(h)/200)))
	return (w + scale - 1) / scale, (h + scale - 1) / scale, scale
}

func Run() error {
	runtime.LockOSThread() // Wayland and GL calls stay on this thread

	// A raw pipe: os.File would switch it back to blocking mode, and draining
	// it would then freeze the animation.
	var fds [2]int
	if err := syscall.Pipe2(fds[:], syscall.O_NONBLOCK|syscall.O_CLOEXEC); err != nil {
		return err
	}
	rfd, wfd := fds[0], fds[1]
	wake := func() { syscall.Write(wfd, []byte{1}) }

	reqs := make(chan request, 16)
	l, err := listen(reqs, wake)
	if err != nil {
		return err
	}
	defer l.Close()

	a := &app{panel: ui.New(), since: time.Now()}
	if a.path, err = statePath(); err != nil {
		return err
	}
	st, err := loadState(a.path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "willow:", err)
	}
	a.kept, a.wishes = st.Kept, st.Wishes

	ensureDisplay()
	if err := wl.Open(); err != nil {
		return err
	}
	defer wl.Close()
	w, h := wl.Size()
	cw, ch, scale := canvasFor(w, h)
	a.scale = scale
	now := time.Now()
	seed, name, _ := sim.SeedOf(st.Tree)
	a.tree = name
	a.world = sim.NewWorld(cw, ch, st.Params, seed, now)
	a.world.Tree.SetMature(st.Age, st.Params.Height, a.world.Foliage())
	a.world.SettleSnow()
	a.world.SetWishes(st.Wishes[name])
	a.world.Visits.Due = st.Wonder
	a.world.SetSnowman(st.Snowman)
	a.newCanvas(cw, ch)
	defer a.freeGPU()
	a.vis = watchVisibility(wake)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() { <-sig; reqs <- request{"quit", make(chan string, 1)}; wake() }()

	defer a.music.Stop()
	defer a.save()
	return a.loop(reqs, rfd)
}

func (a *app) loop(reqs <-chan request, wakeFD int) error {
	last := time.Now()
	drawn := time.Time{}
	lastSave := time.Now()
	lastPower := time.Time{}
	interval := frameTime(true)
	always := os.Getenv("WILLOW_ALWAYS_DRAW") != "" // for measuring
	buf := make([]byte, 64)
	for !a.quit {
		for {
			e, ok := wl.NextEvent()
			if !ok {
				break
			}
			a.event(e)
		}
		for more := true; more; {
			select {
			case r := <-reqs:
				r.reply <- a.command(r.line)
			default:
				more = false
			}
		}
		if a.quit {
			break
		}

		now := time.Now()
		// The first frame is always drawn: see-through windows show the wallpaper.
		visible := a.front || !a.vis.Hidden() || drawn.IsZero() || always
		if visible && !drawn.IsZero() && a.world.P.Music {
			a.music.Start()
		} else {
			a.music.Stop()
		}
		timeout := -1
		if visible && wl.CanDraw() {
			if wait := interval - now.Sub(drawn); wait > 0 {
				timeout = int(wait.Milliseconds()) + 1
			} else {
				if now.Sub(lastPower) > 10*time.Second {
					interval, lastPower = frameTime(pluggedIn()), now
				}
				if err := a.frame(now, now.Sub(last).Seconds()); err != nil {
					return err
				}
				last, drawn = now, now
			}
		}
		if a.dirty && now.Sub(lastSave) > 5*time.Second || now.Sub(lastSave) > 2*time.Minute && visible {
			a.save()
			lastSave = now
		}
		if err := wl.Pump(timeout, wakeFD); err != nil {
			return err
		}
		for {
			if n, _ := syscall.Read(wakeFD, buf); n < len(buf) {
				break
			}
		}
	}
	return nil
}

// frameTime leaves a little slack, because drawing also waits for the screen.
func frameTime(plugged bool) time.Duration {
	if plugged {
		return time.Second/60 - 3*time.Millisecond
	}
	return time.Second/30 - 3*time.Millisecond
}

// pluggedIn is true on desktops too: only a mains supply that says "offline" counts.
func pluggedIn() bool {
	dirs, _ := filepath.Glob("/sys/class/power_supply/*")
	seen := false
	for _, d := range dirs {
		t, _ := os.ReadFile(filepath.Join(d, "type"))
		if strings.TrimSpace(string(t)) != "Mains" {
			continue
		}
		seen = true
		if on, _ := os.ReadFile(filepath.Join(d, "online")); strings.TrimSpace(string(on)) == "1" {
			return true
		}
	}
	return !seen
}

func (a *app) frame(now time.Time, dt float64) error {
	t0 := time.Now()
	w, h := wl.Size()
	if cw, ch, scale := canvasFor(w, h); cw != a.rend.C.W || ch != a.rend.C.H || scale != a.scale {
		a.scale = scale
		a.world.Resize(cw, ch)
		a.newCanvas(cw, ch)
	}
	if dt > 0.5 {
		a.world.Skip(dt, now)
		dt = 1.0 / 60
	}
	a.heard = sim.Music{}
	if a.music.Running() {
		a.heard = a.music.Read(now, a.world.P.Delay)
	}
	a.world.Step(dt, now, a.heard)
	fade := math.Exp(-9 * dt)
	a.note, a.snare = math.Max(a.note*fade, a.heard.NoteHit), math.Max(a.snare*fade, a.heard.SnareHit)
	wl.SetScreen(slices.Index(sim.Screens, a.world.P.Effects.Screen))
	t1 := time.Now()
	var err error
	var t2 time.Time
	if a.gpu != nil {
		f := a.rend.Prepare(a.world)
		if a.panel.Open {
			// Nothing in the panel moves fast. Input is answered at once.
			if a.touched || now.Sub(a.panelAt) > 50*time.Millisecond {
				a.panel.Draw(f.Overlay(), &a.world.P, a.status())
				a.touched, a.panelAt = false, now
			} else {
				f.KeepOverlay()
			}
		}
		t2 = time.Now()
		a.gpu.Paint(f)
		err = wl.DrawTexture(a.gpu.Texture(), f.W, f.H, a.scale)
	} else {
		c := a.rend.Draw(a.world)
		a.panel.Draw(c, &a.world.P, a.status())
		t2 = time.Now()
		err = wl.Draw(c.Bytes(), c.W, c.H, a.scale)
	}
	a.frames++
	a.cost[0] += t1.Sub(t0)
	a.cost[1] += t2.Sub(t1)
	a.cost[2] += time.Since(t2)
	return err
}

// newCanvas sets up painting for a canvas size: on the GPU if it can, on the
// CPU if not. Both give the same picture.
func (a *app) newCanvas(w, h int) {
	a.freeGPU()
	a.rend, a.touched = art.NewRenderer(w, h), true
	if os.Getenv("WILLOW_CPU") != "" {
		return
	}
	g, err := gpu.New(w, h)
	if err != nil {
		fmt.Fprintln(os.Stderr, "willow: painting on the CPU instead:", err)
		return
	}
	a.gpu = g
}

func (a *app) freeGPU() {
	if a.gpu != nil {
		a.gpu.Free()
		a.gpu = nil
	}
}

func (a *app) status() ui.Status {
	return ui.Status{Season: a.world.Season, Hour: a.world.Hour, Tree: a.tree, Kept: slices.Contains(a.kept, a.tree),
		KeptCount: len(a.kept), Heard: a.heard.Active, Energy: a.heard.Intensity, Parts: a.heard.Parts, Note: a.note, Snare: a.snare,
		Beat: a.world.BeatPulse() * a.heard.Steady, Period: a.heard.Period, Held: a.heard.NoDrums, WindX: a.world.Wind.At(a.world.RootX()), WindY: a.world.Wind.Up(a.world.RootX()),
		Guests: a.world.Guests(), Welcoming: a.world.Welcoming()}
}

func (a *app) event(e wl.Event) {
	a.touched = true
	x, y := e.X/float64(a.scale), e.Y/float64(a.scale)
	ix, iy := int(x), int(y)
	c, p := a.rend.C, &a.world.P
	switch e.Kind {
	case wl.Leave:
		a.mouse.on = false
		a.panel.Leave()
	case wl.Motion:
		now := time.Now()
		if a.panel.Move(p, ix, iy) {
			a.dirty = true
		} else if p.Mouse && a.mouse.on && !a.panel.Contains(c, ix, iy) {
			if dt := now.Sub(a.mouse.at).Seconds(); dt > 0.002 && dt < 0.2 {
				v := (x - a.mouse.x) / dt
				a.world.Wind.Sweep(x, y, v)
				if math.Abs(v) > 350 {
					a.world.Scare(x, y, 14)
				}
			}
		}
		a.mouse.x, a.mouse.y, a.mouse.at, a.mouse.on = x, y, now, true
	case wl.Button:
		if e.Code != wl.LeftButton {
			return
		}
		if !e.Pressed {
			a.panel.Release()
			return
		}
		switch {
		case a.panel.Contains(c, ix, iy):
			a.dirty = true
			switch a.panel.Press(c, p, a.status(), ix, iy) {
			case ui.Replant:
				a.replant(newTree())
			case ui.Save:
				a.toggleKept()
			case ui.Next:
				a.nextKept()
			case ui.Gust:
				a.gust()
			case ui.Call:
				a.world.Visit(a.panel.Guest) // the panel says why somebody cannot come
			case ui.Dismiss:
				if a.panel.Guest == "" {
					a.world.Visit("none")
				} else {
					a.world.Dismiss(a.panel.Guest)
				}
			case ui.Startle:
				a.world.Scare(x, y, 1e9)
			case ui.Close:
				a.panel.Open = false
			}
		case p.Mouse && a.world.Tree.Hit(x, y):
			a.world.Shake(x, y)
		default:
			a.panel.Open = !a.panel.Open
		}
	case wl.Key:
		if a.front && e.Pressed {
			a.setFront(false)
		}
	}
}

func (a *app) setFront(on bool) {
	a.front = on
	wl.SetFront(on)
}

func (a *app) gust() {
	a.world.Wind.GustAt(a.world.RootX(), math.Copysign(1.35, a.world.P.Wind))
}

// replant grows a new tree from what somebody typed.
func (a *app) replant(text string) error {
	seed, name, err := sim.SeedOf(text)
	if err != nil {
		return err
	}
	a.stow()
	a.tree, a.dirty = name, true
	a.world.Replant(seed)
	a.world.SetWishes(a.wishes[name]) // a kept tree gets its cloths back as it grows
	return nil
}

// stow remembers the cloths on this tree before another one is shown.
func (a *app) stow() {
	if a.wishes == nil {
		a.wishes = map[string][]sim.Wish{}
	}
	delete(a.wishes, a.tree)
	if len(a.world.Visits.Wishes) > 0 {
		a.wishes[a.tree] = a.world.Visits.Wishes
	}
	for name := range a.wishes {
		if name != a.tree && !slices.Contains(a.kept, name) {
			delete(a.wishes, name) // that tree is gone
		}
	}
}

func (a *app) toggleKept() {
	if i := slices.Index(a.kept, a.tree); i >= 0 {
		a.kept = slices.Delete(a.kept, i, i+1)
	} else {
		a.kept = append(a.kept, a.tree)
	}
	a.dirty = true
}

func (a *app) nextKept() bool {
	if len(a.kept) == 0 {
		return false
	}
	a.stow()
	i := slices.Index(a.kept, a.tree)
	a.tree = a.kept[(i+1)%len(a.kept)]
	seed, _, _ := sim.SeedOf(a.tree)
	a.world.UseTree(seed)
	a.world.SetWishes(a.wishes[a.tree])
	a.dirty = true
	return true
}

func (a *app) save() {
	a.stow()
	s := State{Params: a.world.P, Tree: a.tree, Age: a.world.Tree.Age, Kept: a.kept, Wishes: a.wishes, Wonder: a.world.Visits.Due}
	if m := a.world.Visits.Snowman; m != nil {
		s.Snowman = m
	}
	if err := s.store(a.path); err != nil {
		fmt.Fprintln(os.Stderr, "willow: could not save:", err)
	}
	a.dirty = false
}

func (a *app) command(line string) string {
	f := strings.Fields(line)
	if len(f) == 0 {
		return "error: empty command"
	}
	p := &a.world.P
	a.dirty, a.touched = true, true
	switch f[0] {
	case "set", "add":
		if len(f) != 3 {
			return "error: use: willow " + f[0] + " NAME VALUE"
		}
		if err := setParam(p, f[1], f[2], f[0] == "add", a.world.Season, a.world.Hour); err != nil {
			return "error: " + err.Error()
		}
	case "toggle":
		if len(f) != 2 {
			return "error: use: willow toggle music|cycle|mouse|gentle|storm|EXTRA|EFFECT"
		}
		switch f[1] {
		case "music":
			p.Music = !p.Music
		case "cycle":
			p.Cycle = !p.Cycle
		case "mouse":
			p.Mouse = !p.Mouse
		case "gentle":
			p.Gentle = !p.Gentle
		case "storm":
			p.Storm = !p.Storm
		default:
			e := p.Extras.Get(f[1])
			if e == nil {
				e = p.Effects.Get(f[1])
			}
			if e == nil {
				return "error: only music, cycle, mouse, gentle, storm, extras and effects can be toggled"
			}
			*e = !*e
		}
	case "replant":
		text := newTree()
		if len(f) > 1 {
			text = strings.Join(f[1:], " ")
		}
		if err := a.replant(text); err != nil {
			return "error: " + err.Error()
		}
		return "seed " + a.tree
	case "save":
		a.toggleKept()
		if a.status().Kept {
			return "kept " + a.tree
		}
		return a.tree + " is no longer kept"
	case "next":
		if !a.nextKept() {
			return "error: no trees kept yet"
		}
	case "front":
		a.setFront(!a.front)
	case "panel":
		a.panel.Open = !a.panel.Open
	case "gust":
		a.gust()
	case "visit":
		ans, err := a.world.Visit(strings.Join(f[1:], " "))
		if err != nil {
			return "error: " + err.Error()
		}
		return ans
	case "startle":
		a.world.Scare(0, 0, 1e9)
	case "shake":
		a.world.Shake(a.world.Crown())
	case "status":
		a.dirty = false
		return a.describe()
	case "quit":
		a.quit = true
	default:
		return fmt.Sprintf("error: unknown command %q (try: willow help)", f[0])
	}
	return "ok"
}

func (a *app) describe() string {
	p := a.world.P
	b := &strings.Builder{}
	fmt.Fprintf(b, "tree     seed %s, %.0f%% grown, %d kept\n", a.tree, a.world.Tree.Age*100, len(a.kept))
	fmt.Fprintf(b, "wind     %.2f, lift %.2f, shift %.2f, gusts %.2f\nbirds    %.2f, flock %.2f, perch %.2f, %d here now\nleaves   %.2f\nheight   %.2f\ngravity  %.2f\ngrowth   %.2f\ngrass    %.2f, height %.2f, flowers %.2f, motion %.2f, patches %.2f\n", p.Wind, p.Lift, p.Shift, p.Gusts, p.Birds, p.Flock, p.Perch, len(a.world.Birds), p.Leaves, p.Height, p.Gravity, p.Growth,
		p.Turf.Density, p.Turf.Height, p.Turf.Flowers, p.Turf.Motion, p.Turf.Patches)
	fmt.Fprintf(b, "season   %.2f (auto %t)\ntime     %.2f (auto %t)\ncycle    %t\n", a.world.Season, p.SeasonAuto, a.world.Hour, p.TimeAuto, p.Cycle)
	mood := string(p.Mood)
	if mood == "" {
		mood = "none"
	}
	fmt.Fprintf(b, "mood     %s\nmouse    %t\ngentle   %t\nstorm    %t\n", mood, p.Mouse, p.Gentle, p.Storm)
	list := func(title string, names []string, get func(string) *bool, more ...string) {
		var on []string
		for _, n := range names {
			if *get(n) {
				on = append(on, n)
			}
		}
		if on = append(on, more...); len(on) > 0 {
			fmt.Fprintf(b, "%-8s %s\n", title, strings.Join(on, ", "))
		}
	}
	list("extras", sim.ExtraNames, p.Extras.Get)
	var looks []string
	for _, l := range []string{p.Effects.Look, p.Effects.Screen} {
		if l != "" {
			looks = append(looks, l)
		}
	}
	list("effects", sim.EffectNames, p.Effects.Get, looks...)
	bpm := 0.0
	if a.heard.Period > 0 {
		bpm = 60 / a.heard.Period
	}
	fmt.Fprintf(b, "music    %t, heard %t, energy %.2f, %.0f bpm (sure %.2f, hold %t), dance %.2f, sync %.2f\n",
		p.Music, a.heard.Active, a.heard.Intensity, bpm, a.heard.Steady, a.heard.NoDrums, p.Dance, p.Delay)
	h := a.heard
	fmt.Fprintf(b, "parts    kick %.2f, bass %.2f, snare %.2f, hats %.2f, notes %.2f, pads %.2f\n", h.Kick, h.Bass, h.Snare, h.Hats, h.Melody, h.Pads)
	if v := &a.world.Visits; v.Who != "" || len(v.Wishes) > 0 {
		who := v.Who
		if who == "" {
			who = "nobody"
		}
		fmt.Fprintf(b, "visitor  %s, %d wishes on the tree\n", who, len(v.Wishes))
	}
	if err := a.music.Err(); err != nil {
		fmt.Fprintf(b, "music problem: %v\n", err)
	}
	fmt.Fprintf(b, "covered  %t\n", a.vis.Hidden())
	painter := "GPU"
	if a.gpu == nil {
		painter = "CPU"
	}
	fmt.Fprintf(b, "painter  %s\n", painter)
	if a.frames > 0 {
		el := time.Since(a.since).Seconds()
		ms := func(d time.Duration) float64 { return d.Seconds() * 1000 / float64(a.frames) }
		fmt.Fprintf(b, "drawing  %.1f frames/s, per frame: simulate %.2f + prepare %.2f + paint %.2f ms, since last status",
			float64(a.frames)/el, ms(a.cost[0]), ms(a.cost[1]), ms(a.cost[2]))
	} else {
		fmt.Fprint(b, "drawing  paused since last status")
	}
	a.frames, a.cost, a.since = 0, [3]time.Duration{}, time.Now()
	return b.String()
}
