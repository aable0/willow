package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aable0/willow/internal/sim"
	"github.com/aable0/willow/internal/ui"
)

func TestTreeCommands(t *testing.T) {
	t.Parallel()
	seed, name, _ := sim.SeedOf("295160835")
	a := &app{path: filepath.Join(t.TempDir(), "state.json"), panel: ui.New(), tree: name,
		world: sim.NewWorld(320, 200, sim.DefaultParams(), seed, time.Now())}
	say := func(line, want string) {
		t.Helper()
		if got := a.command(line); !strings.HasPrefix(got, want) {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
	grows := func(text string) {
		t.Helper()
		if want, _, _ := sim.SeedOf(text); a.world.Tree.Seed != want {
			t.Errorf("tree %d grows, want %d (%s)", a.world.Tree.Seed, want, text)
		}
	}
	say("save", "kept 295160835")
	say("replant my   Çınar", "seed MY CINAR")
	grows("my cinar")
	say("save", "kept MY CINAR")
	for _, bad := range []string{"replant 🌳", "replant seventeen letters"} {
		say(bad, "error: ")
	}
	grows("my cinar") // nothing was planted
	say("replant", "seed ")
	if a.tree == "MY CINAR" || a.tree == "" {
		t.Errorf("a new tree is called %q", a.tree)
	}
	say("next", "ok")
	grows("295160835")
	say("next", "ok")
	grows("MY CINAR")
	if a.world.Tree.Age != 1 {
		t.Errorf("a kept tree comes back %.0f%% grown", 100*a.world.Tree.Age)
	}
	a.save()
	s, err := loadState(a.path)
	if err != nil || s.Tree != "MY CINAR" || len(s.Kept) != 2 {
		t.Errorf("saved %+v, %v", s, err)
	}
	say("save", "MY CINAR is no longer kept")
	say("next", "ok")
	say("save", "295160835 is no longer kept")
	say("next", "error: ")
}

// Cloths belong to their tree: they come back with it, also after a restart,
// and are forgotten with a tree that was not kept.
func TestWishesStayWithTheirTree(t *testing.T) {
	t.Parallel()
	seed, name, _ := sim.SeedOf("oak")
	a := &app{path: filepath.Join(t.TempDir(), "state.json"), panel: ui.New(), tree: name,
		world: sim.NewWorld(320, 200, sim.DefaultParams(), seed, time.Now())}
	hung := func(want int) {
		t.Helper()
		if n := len(a.world.Visits.Wishes); n != want {
			t.Errorf("%s has %d cloths, want %d", a.tree, n, want)
		}
	}
	a.command("save")
	a.world.SetWishes([]sim.Wish{{Node: 40, Dye: 2}, {Node: 50, Dye: 3}})
	a.command("replant elm")
	hung(0)
	a.world.SetWishes([]sim.Wish{{Node: 30}})
	a.command("next")
	hung(2)
	due := time.Date(2027, 1, 4, 10, 0, 0, 0, time.UTC)
	a.world.Visits.Due = due
	a.world.Visits.Snowman = &sim.Snowman{At: 0.7, Whole: 0.5, Stage: 3}
	a.save()
	s, err := loadState(a.path)
	if err != nil || len(s.Wishes["OAK"]) != 2 || s.Wishes["OAK"][1].Dye != 3 || !s.Wonder.Equal(due) || s.Snowman == nil || *s.Snowman != (sim.Snowman{At: 0.7, Whole: 0.5}) {
		t.Errorf("saved %+v, %v", s, err)
	}
	if _, ok := s.Wishes["ELM"]; ok {
		t.Error("remembers the cloth of a tree that is gone")
	}
	if ans := a.command("visit nobody"); !strings.HasPrefix(ans, "error: ") {
		t.Errorf("visit nobody: %q", ans)
	}
}
