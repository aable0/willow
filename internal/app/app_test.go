package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/aable0/willow/internal/sim"
)

func TestCanvasFor(t *testing.T) {
	t.Parallel()
	for _, c := range [][5]int{{1920, 1200, 320, 200, 6}, {1920, 1080, 384, 216, 5}, {2560, 1440, 366, 206, 7}, {300, 90, 300, 90, 1}} {
		w, h, s := canvasFor(c[0], c[1])
		if w != c[2] || h != c[3] || s != c[4] {
			t.Errorf("%dx%d: got %dx%d at %d", c[0], c[1], w, h, s)
		}
		if w*s < c[0] || h*s < c[1] {
			t.Errorf("%dx%d not filled", c[0], c[1])
		}
	}
}

func TestSetParam(t *testing.T) {
	t.Parallel()
	p := sim.DefaultParams()
	ok := func(name, val string, add bool) {
		t.Helper()
		if err := setParam(&p, name, val, add, 3.9, 23); err != nil {
			t.Errorf("%s %s: %v", name, val, err)
		}
	}
	ok("wind", "-0.5", false)
	if p.Wind != -0.5 {
		t.Errorf("wind %v", p.Wind)
	}
	ok("wind", "-9", true)
	if p.Wind != -1 {
		t.Errorf("wind not clamped: %v", p.Wind)
	}
	ok("grass", "0.9", false)
	ok("grass-height", "0.3", true)
	ok("grass-motion", "-7", false)
	ok("patches", "1", false)
	ok("flowers", "0", false)
	if want := (sim.Turf{Density: 0.9, Height: 0.8, Flowers: 0, Motion: 0, Patches: 1}); p.Turf != want {
		t.Errorf("grass %+v, want %+v", p.Turf, want)
	}
	ok("time", "21:30", false)
	if p.Time != 21.5 || p.TimeAuto {
		t.Errorf("time %v auto %v", p.Time, p.TimeAuto)
	}
	ok("time", "2", true) // 23 + 2 wraps past midnight
	if p.Time != 1 {
		t.Errorf("time %v, want 1", p.Time)
	}
	ok("season", "winter", false)
	ok("season", "auto", false)
	if !p.SeasonAuto {
		t.Error("season not automatic")
	}
	ok("music", "on", false)
	ok("effects", "on", false)
	ok("look", "ink", false)
	ok("screen", "scan", false)
	if e := p.Effects; !e.Beams || !e.Corners || e.Look != "ink" || e.Screen != "scan" {
		t.Errorf("effects %+v", e)
	}
	ok("effects", "off", false)
	if p.Effects != (sim.Effects{}) {
		t.Errorf("effects off leaves %+v", p.Effects)
	}
	ok("halo", "on", false)
	for _, bad := range [][2]string{{"look", "blur"}, {"screen", "x"}, {"halo", "1"}, {"wind", "x"}, {"wind", "NaN"}, {"time", "25:00"}, {"season", "inf"}, {"nope", "1"}, {"music", "1"}, {"weather", "hot"}} {
		if setParam(&p, bad[0], bad[1], false, 0, 0) == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestStateRoundTripAndDamage(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "a", "state.json")
	s, err := loadState(path)
	if err != nil || s.Tree == "" {
		t.Fatalf("first run: %v %+v", err, s)
	}
	s.Params.Wind, s.Kept = -0.25, []string{"4", "CINAR"}
	if err := s.store(path); err != nil {
		t.Fatal(err)
	}
	got, err := loadState(path)
	if err != nil || got.Params != s.Params || got.Tree != s.Tree || !slices.Equal(got.Kept, s.Kept) {
		t.Errorf("got %+v, %v", got, err)
	}
	// Written before trees had names.
	os.WriteFile(path, []byte(`{"params":{},"seed":42,"age":1,"saved":[7,42]}`), 0o644)
	if got, err := loadState(path); err != nil || got.Tree != "42" || !slices.Equal(got.Kept, []string{"7", "42"}) {
		t.Errorf("old file: %+v, %v", got, err)
	}
	// The versions before must still find their way in what is written now.
	got.store(path)
	var old struct {
		Seed  int64
		Saved []int64
	}
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &old); err != nil || old.Seed == 0 || len(old.Saved) != 2 || old.Saved[0] != 4 {
		t.Errorf("for old versions: %+v, %v", old, err)
	}
	os.WriteFile(path, []byte(`{"params":{},"tree":"../x","age":1}`), 0o644)
	if got, err := loadState(path); err == nil || got.Tree == "" {
		t.Error("a name that cannot be was taken")
	}
	os.WriteFile(path, []byte("{oops"), 0o644)
	if got, err := loadState(path); err == nil || got.Tree == "" {
		t.Error("damage not reported")
	}
	if _, err := os.Stat(path + ".bad"); err != nil {
		t.Error("damaged file not kept")
	}
}

func TestCovered(t *testing.T) {
	t.Parallel()
	m := hyprMonitor{Width: 1920, Height: 1200, Scale: 1, Reserved: [4]int{0, 46, 0, 0}, DpmsStatus: true}
	m.ActiveWorkspace.Name = "1"
	win := func(ws string, x, y, w, h int) hyprClient {
		c := hyprClient{At: [2]int{x, y}, Size: [2]int{w, h}, Mapped: true}
		c.Workspace.Name = ws
		return c
	}
	full := win("1", 0, 46, 1920, 1154)
	hidden := full
	hidden.Hidden = true
	for _, c := range []struct {
		name string
		cs   []hyprClient
		want bool
	}{
		{"empty", nil, false},
		{"one tiled", []hyprClient{full}, true},
		{"two halves", []hyprClient{win("1", 0, 46, 960, 1154), win("1", 960, 46, 960, 1154)}, true},
		{"half", []hyprClient{win("1", 0, 46, 960, 1154)}, false},
		{"other workspace", []hyprClient{win("2", 0, 46, 1920, 1154)}, false},
		{"special not open", []hyprClient{win("special:x", 0, 46, 1920, 1154)}, false},
		{"hidden window", []hyprClient{hidden}, false},
	} {
		if got := covered(m, c.cs); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	m.DpmsStatus = false
	if !covered(m, nil) {
		t.Error("screen off should count as covered")
	}
}
