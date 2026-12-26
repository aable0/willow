package app

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestFindDisplay(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if got := findDisplay(dir); got != "" {
		t.Errorf("found %q in an empty folder", got)
	}
	os.WriteFile(filepath.Join(dir, "wayland-0"), nil, 0o600) // dead: nobody listens
	os.WriteFile(filepath.Join(dir, "wayland-1.lock"), nil, 0o600)
	l, err := net.Listen("unix", filepath.Join(dir, "wayland-1"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if got := findDisplay(dir); got != "wayland-1" {
		t.Errorf("got %q, want wayland-1", got)
	}
}
