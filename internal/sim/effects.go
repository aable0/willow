package sim

import "slices"

// Effects are laid over the finished picture. They only change how it is lit
// or shown, never what happens in it.
type Effects struct {
	Beams   bool `json:"beams"`   // shafts of light, cut by the crown
	Halo    bool `json:"halo"`    // rings around sun, moon and fireflies
	Edge    bool `json:"edge"`    // a lit rim where a low sun touches tree and ridge
	Haze    bool `json:"haze"`    // hot air shimmers over the hills
	Corners bool `json:"corners"` // darker corners

	Look   string `json:"look"`   // one of Looks, empty for the real colours
	Screen string `json:"screen"` // one of Screens, empty for plain pixels
}

// EffectNames are the names of the switches, in display order.
var EffectNames = []string{"beams", "halo", "edge", "haze", "corners"}

// Looks repaint everything in a few colours, Screens imitate an old display.
var (
	Looks   = []string{"", "pocket", "ink", "sepia", "amber", "frost"}
	Screens = []string{"", "grid", "scan"}
)

// Get returns the switch with a name from EffectNames, or nil.
func (e *Effects) Get(name string) *bool {
	switch name {
	case "beams":
		return &e.Beams
	case "halo":
		return &e.Halo
	case "edge":
		return &e.Edge
	case "haze":
		return &e.Haze
	case "corners":
		return &e.Corners
	}
	return nil
}

func (e *Effects) clamp() {
	if !slices.Contains(Looks, e.Look) {
		e.Look = ""
	}
	if !slices.Contains(Screens, e.Screen) {
		e.Screen = ""
	}
}
