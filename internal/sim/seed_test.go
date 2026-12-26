package sim

import (
	"math/rand"
	"testing"
)

func TestSeedOf(t *testing.T) {
	for _, c := range []struct{ text, name string }{
		{"7", "7"}, {" 007 ", "7"}, {"-5", "-5"}, {"295160835", "295160835"},
		{"cinar", "CINAR"}, {"çınar", "CINAR"}, {"ÇINAR", "CINAR"}, {"my   tree", "MY TREE"}, {"0", "0"}, {"IĞDIR-2", "IGDIR-2"},
	} {
		seed, name, err := SeedOf(c.text)
		if err != nil || name != c.name {
			t.Errorf("%q: name %q, error %v", c.text, name, err)
		}
		if again, _, _ := SeedOf(name); again != seed {
			t.Errorf("%q: %d, but its name gives %d", c.text, seed, again)
		}
	}
	if n, _, _ := SeedOf("7"); n != 7 {
		t.Errorf("a number must stay itself, got %d", n)
	}
	if n, _, _ := SeedOf("cinar"); n&shaped == 0 || n < 0 {
		t.Errorf("a word has no mark: %#x", n)
	}
	for _, bad := range []string{"", "  ", "seventeen letters", "🌳", "a\x00b", "../x"} {
		if _, name, err := SeedOf(bad); err == nil {
			t.Errorf("%q was taken as %q", bad, name)
		}
	}
	r, seen := rand.New(rand.NewSource(1)), map[string]bool{}
	for range 200 {
		n := NewName(r)
		seed, name, err := SeedOf(n)
		if err != nil || name != n || len(n) > 8 || seed&shaped == 0 {
			t.Fatalf("bad name %q: %v", n, err)
		}
		seen[n] = true
	}
	if len(seen) < 195 {
		t.Errorf("only %d different names in 200", len(seen))
	}
}
