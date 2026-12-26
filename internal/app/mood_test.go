package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aable0/willow/internal/sim"
)

func TestMoodAndMouseCommands(t *testing.T) {
	p := sim.DefaultParams()
	for _, c := range [][2]string{{"mood", "epic"}, {"mouse", "off"}} {
		if err := setParam(&p, c[0], c[1], false, 0, 0); err != nil {
			t.Fatal(err)
		}
	}
	if p.Mood != sim.Epic || p.Mouse {
		t.Errorf("mood %q mouse %t", p.Mood, p.Mouse)
	}
	if setParam(&p, "mood", "none", false, 0, 0) != nil || p.Mood != "" {
		t.Errorf("mood %q after none", p.Mood)
	}
	if setParam(&p, "gentle", "on", false, 0, 0) != nil || !p.Gentle || setParam(&p, "gentle", "very", false, 0, 0) == nil {
		t.Errorf("gentle %t", p.Gentle)
	}
	if setParam(&p, "mood", "angry", false, 0, 0) == nil || setParam(&p, "mouse", "maybe", false, 0, 0) == nil {
		t.Error("nonsense accepted")
	}
}

// A state file from before these settings existed gets the defaults.
func TestOldStateGetsNewDefaults(t *testing.T) {
	f := filepath.Join(t.TempDir(), "state.json")
	os.WriteFile(f, []byte(`{"params":{"wind":-0.35,"birds":1},"seed":7,"age":1}`), 0o644)
	s, err := loadState(f)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Params.Mouse || !s.Params.Extras.Geese || s.Params.Mood != "" || s.Params.Wind != -0.35 || s.Params.Turf != sim.Meadow {
		t.Errorf("%+v", s.Params)
	}
}
