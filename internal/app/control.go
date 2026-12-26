package app

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aable0/willow/internal/sim"
)

func socketPath() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "willow.sock")
}

type request struct {
	line  string
	reply chan string
}

// Send passes a command to the running tree and returns its answer.
func Send(args []string) (string, error) {
	c, err := net.DialTimeout("unix", socketPath(), time.Second)
	if err != nil {
		return "", fmt.Errorf("the tree is not running (start it with: willow)")
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	fmt.Fprintln(c, strings.Join(args, " "))
	b, err := io.ReadAll(c)
	if err != nil {
		return "", err
	}
	ans := strings.TrimSpace(string(b))
	if msg, bad := strings.CutPrefix(ans, "error: "); bad {
		return "", fmt.Errorf("%s", msg)
	}
	return ans, nil
}

func listen(out chan<- request, wake func()) (net.Listener, error) {
	path := socketPath()
	if c, err := net.DialTimeout("unix", path, time.Second); err == nil {
		c.Close()
		return nil, fmt.Errorf("the tree is already running")
	}
	os.Remove(path) // left over from a crash: nobody answered
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	os.Chmod(path, 0o600)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				c.SetDeadline(time.Now().Add(3 * time.Second))
				line, err := bufio.NewReader(io.LimitReader(c, 1024)).ReadString('\n')
				if err != nil {
					return
				}
				r := request{strings.TrimSpace(line), make(chan string, 1)}
				out <- r
				wake()
				select {
				case ans := <-r.reply:
					fmt.Fprintln(c, ans)
				case <-time.After(3 * time.Second):
				}
			}()
		}
	}()
	return l, nil
}

var seasons = map[string]float64{"spring": 0.45, "summer": 1.5, "autumn": 2.4, "fall": 2.4, "winter": 3.3}

// setParam applies "set NAME VALUE", or with add, "add NAME STEP". Values are
// numbers or, where it makes sense, words.
func setParam(p *sim.Params, name, val string, add bool, season, hour float64) error {
	num := func(cur float64) (float64, error) {
		v, err := strconv.ParseFloat(val, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("%q is not a number", val)
		}
		if add {
			v += cur
		}
		return v, nil
	}
	plain := map[string]*float64{"wind": &p.Wind, "leaves": &p.Leaves, "height": &p.Height, "gravity": &p.Gravity, "growth": &p.Growth, "sync": &p.Delay,
		"lift": &p.Lift, "shift": &p.Shift, "gusts": &p.Gusts, "dance": &p.Dance, "birds": &p.Birds, "flock": &p.Flock, "perch": &p.Perch,
		"grass": &p.Turf.Density, "grass-height": &p.Turf.Height, "flowers": &p.Turf.Flowers, "grass-motion": &p.Turf.Motion, "patches": &p.Turf.Patches}
	if dst, ok := plain[name]; ok {
		v, err := num(*dst)
		if err != nil {
			return err
		}
		*dst = v
		p.Clamp()
		return nil
	}
	for _, g := range []struct {
		all   string
		names []string
		get   func(string) *bool
	}{{"extras", sim.ExtraNames, p.Extras.Get}, {"effects", sim.EffectNames, p.Effects.Get}} {
		dst := g.get(name)
		if dst == nil && name != g.all {
			continue
		}
		on := val == "on"
		if !on && val != "off" {
			return fmt.Errorf("%s is on or off", name)
		}
		if dst != nil {
			*dst = on
			return nil
		}
		for _, n := range g.names {
			*g.get(n) = on
		}
		if name == "effects" && !on {
			p.Effects = sim.Effects{} // looks and screens too: the plain picture
		}
		return nil
	}
	switch name {
	case "season":
		if val == "auto" {
			p.SeasonAuto = true
			return nil
		}
		v, ok := seasons[val]
		if !ok {
			var err error
			if v, err = num(season); err != nil {
				return fmt.Errorf("season is auto, spring, summer, autumn, winter or 0..4")
			}
		}
		p.Season, p.SeasonAuto = wrap(v, 4), false
	case "time":
		if val == "auto" {
			p.TimeAuto = true
			return nil
		}
		var v float64
		if hh, mm, ok := strings.Cut(val, ":"); ok && !add {
			h, e1 := strconv.Atoi(hh)
			m, e2 := strconv.Atoi(mm)
			if e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
				return fmt.Errorf("time looks like 21:30, 21.5 or auto")
			}
			v = float64(h) + float64(m)/60
		} else {
			var err error
			if v, err = num(hour); err != nil {
				return fmt.Errorf("time looks like 21:30, 21.5 or auto")
			}
		}
		p.Time, p.TimeAuto = wrap(v, 24), false
	case "weather":
		w, ok := map[string]sim.Weather{"auto": sim.WeatherAuto, "clear": sim.WeatherClear, "rain": sim.WeatherWet, "snow": sim.WeatherWet, "wet": sim.WeatherWet}[val]
		if !ok {
			return fmt.Errorf("weather is auto, clear, rain or snow")
		}
		p.Weather = w
	case "mood":
		if val == "none" || val == "off" {
			val = ""
		} else if !slices.Contains(sim.Moods[:], sim.Mood(val)) {
			return fmt.Errorf("mood is cozy, melancholic, epic, dreamy or none")
		}
		p.Mood = sim.Mood(val)
	case "look", "screen":
		dst, all := &p.Effects.Look, sim.Looks
		if name == "screen" {
			dst, all = &p.Effects.Screen, sim.Screens
		}
		if val == "none" || val == "off" {
			val = ""
		} else if !slices.Contains(all, val) {
			return fmt.Errorf("%s is %s or none", name, strings.Join(all[1:], ", "))
		}
		*dst = val
	case "mouse", "gentle", "storm":
		if val != "on" && val != "off" {
			return fmt.Errorf("%s is on or off", name)
		}
		*map[string]*bool{"mouse": &p.Mouse, "gentle": &p.Gentle, "storm": &p.Storm}[name] = val == "on"
	case "music", "cycle":
		on, ok := map[string]bool{"on": true, "off": false}[val]
		if !ok {
			return fmt.Errorf("%s is on or off", name)
		}
		if name == "music" {
			p.Music = on
		} else {
			p.Cycle = on
		}
	default:
		return fmt.Errorf("unknown setting %q", name)
	}
	p.Clamp()
	return nil
}

func wrap(v, n float64) float64 {
	v = math.Mod(v, n)
	if v < 0 {
		v += n
	}
	return v
}
