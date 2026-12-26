package app

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// Hyprland keeps asking for frames even when windows cover the wallpaper, so
// the tree asks where the windows are and pauses itself.

type hyprMonitor struct {
	ID               int
	X, Y             int
	Width, Height    int
	Scale            float64
	Transform        int
	Reserved         [4]int
	DpmsStatus       bool
	ActiveWorkspace  struct{ Name string }
	SpecialWorkspace struct{ Name string }
}

type hyprClient struct {
	At, Size   [2]int
	Mapped     bool
	Hidden     bool
	Pinned     bool
	Fullscreen int
	Monitor    int
	Workspace  struct{ Name string }
}

// covered reports whether windows hide practically all of a monitor.
func covered(m hyprMonitor, clients []hyprClient) bool {
	if !m.DpmsStatus {
		return true
	}
	s := m.Scale
	if s <= 0 {
		s = 1
	}
	w, h := float64(m.Width)/s, float64(m.Height)/s
	if m.Transform%2 == 1 {
		w, h = h, w
	}
	x0, y0 := float64(m.X+m.Reserved[0]), float64(m.Y+m.Reserved[1])
	x1, y1 := float64(m.X)+w-float64(m.Reserved[2]), float64(m.Y)+h-float64(m.Reserved[3])
	var on []hyprClient
	for _, c := range clients {
		ws := c.Workspace.Name
		if !c.Mapped || c.Hidden || !(c.Pinned || ws == m.ActiveWorkspace.Name || ws != "" && ws == m.SpecialWorkspace.Name) {
			continue
		}
		if c.Fullscreen >= 2 && c.Monitor == m.ID {
			return true
		}
		on = append(on, c)
	}
	const nx, ny = 48, 30
	open := 0
	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			x := x0 + (x1-x0)*(float64(i)+0.5)/nx
			y := y0 + (y1-y0)*(float64(j)+0.5)/ny
			hit := false
			for _, c := range on {
				if x >= float64(c.At[0]) && y >= float64(c.At[1]) && x < float64(c.At[0]+c.Size[0]) && y < float64(c.At[1]+c.Size[1]) {
					hit = true
					break
				}
			}
			if !hit {
				open++
			}
		}
	}
	return open < nx*ny*3/100
}

type visibility struct {
	hidden atomic.Bool
	wake   func()
	locked bool // only used by the goroutine that checks
	dir    string
}

// watchVisibility returns nil when this is not Hyprland; the tree then relies
// on the compositor to withhold frames.
func watchVisibility(wake func()) *visibility {
	sig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if sig == "" {
		return nil
	}
	v := &visibility{wake: wake, dir: filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "hypr", sig)}
	if _, err := os.Stat(filepath.Join(v.dir, ".socket.sock")); err != nil {
		return nil
	}
	v.check()
	go v.loop()
	return v
}

func (v *visibility) Hidden() bool { return v != nil && v.hidden.Load() }

func (v *visibility) ask(cmd string, out any) error {
	c, err := net.DialTimeout("unix", filepath.Join(v.dir, ".socket.sock"), time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	if _, err := io.WriteString(c, cmd); err != nil {
		return err
	}
	return json.NewDecoder(c).Decode(out)
}

func (v *visibility) isLocked() bool {
	var lock struct{ Locked bool }
	return v.ask("j/locked", &lock) == nil && lock.Locked
}

func (v *visibility) check() {
	if v.locked && v.isLocked() {
		return // still locked, nothing else matters
	}
	var ms []hyprMonitor
	var cs []hyprClient
	hidden := false // when in doubt, draw
	if v.ask("j/monitors", &ms) == nil && len(ms) > 0 && v.ask("j/clients", &cs) == nil {
		hidden = true
		for _, m := range ms {
			hidden = hidden && covered(m, cs)
		}
	}
	v.locked = v.isLocked()
	hidden = hidden || v.locked
	if v.hidden.Swap(hidden) != hidden {
		v.wake()
	}
}

func (v *visibility) loop() {
	events := make(chan struct{}, 1)
	go func() {
		for {
			if c, err := net.Dial("unix", filepath.Join(v.dir, ".socket2.sock")); err == nil {
				sc := bufio.NewScanner(c)
				sc.Buffer(make([]byte, 4096), 1<<20)
				for sc.Scan() {
					name, _, _ := strings.Cut(sc.Text(), ">>")
					switch strings.TrimSuffix(name, "v2") {
					case "workspace", "focusedmon", "openwindow", "closewindow", "movewindow", "fullscreen",
						"changefloatingmode", "activespecial", "monitoradded", "monitorremoved", "pin", "minimized":
						select {
						case events <- struct{}{}:
						default:
						}
					}
				}
				c.Close()
			}
			time.Sleep(3 * time.Second)
		}
	}()
	// Dragging a floating window sends no event, hence the slow timer.
	// Unlocking sends none either, and must not leave the tree frozen for long.
	tick := time.NewTimer(4 * time.Second)
	for {
		if v.locked {
			tick.Reset(300 * time.Millisecond)
		} else {
			tick.Reset(4 * time.Second)
		}
		select {
		case <-events:
			v.check()
			time.Sleep(80 * time.Millisecond) // let window moves settle
			v.check()
		case <-tick.C:
			v.check()
		}
	}
}
