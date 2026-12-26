package app

import (
	"encoding/json"
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/aable0/willow/internal/sim"
)

type State struct {
	Params sim.Params `json:"params"`
	Tree   string     `json:"tree"` // its seed, as sim.SeedOf reads it
	Age    float64    `json:"age"`
	Kept   []string   `json:"kept"`

	Wishes  map[string][]sim.Wish `json:"wishes,omitempty"` // cloths on the trees, by seed
	Wonder  time.Time             `json:"wonder,omitzero"`  // when the next rare event may come
	Snowman *sim.Snowman          `json:"snowman,omitempty"`

	// What versions before the names wrote, and still read.
	Seed  int64   `json:"seed"`
	Saved []int64 `json:"saved"`
}

func statePath() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "willow", "state.json"), nil
}

// loadState returns a fresh state when there is none. A damaged file is kept
// aside rather than overwritten.
func loadState(path string) (State, error) {
	fresh := State{Params: sim.DefaultParams(), Tree: newTree(), Age: 1}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return fresh, nil
	}
	if err != nil {
		return fresh, err
	}
	s := State{Params: sim.DefaultParams()}
	err = json.Unmarshal(b, &s)
	if err == nil && s.Tree == "" && s.Seed != 0 {
		s.Tree, s.Kept = strconv.FormatInt(s.Seed, 10), nil
		for _, seed := range s.Saved {
			s.Kept = append(s.Kept, strconv.FormatInt(seed, 10))
		}
	}
	unknown := func(name string) bool { _, _, err := sim.SeedOf(name); return err != nil }
	if err != nil || unknown(s.Tree) {
		return fresh, errors.Join(errors.New("state file was damaged, starting fresh"), os.Rename(path, path+".bad"))
	}
	s.Kept = slices.DeleteFunc(s.Kept, unknown)
	s.Params.Clamp()
	s.Age = max(0.02, min(1, s.Age))
	return s, nil
}

func (s State) store(path string) error {
	s.Seed, _, _ = sim.SeedOf(s.Tree)
	s.Saved = nil
	for _, name := range s.Kept {
		seed, _, _ := sim.SeedOf(name)
		s.Saved = append(s.Saved, seed)
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func newTree() string { return sim.NewName(rand.New(rand.NewSource(time.Now().UnixNano()))) }
