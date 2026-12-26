package app

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// findDisplay names a running Wayland desktop when the shell did not. Terminals
// inside tmux often lose WAYLAND_DISPLAY. It returns "" if there is none.
func findDisplay(dir string) string {
	socks, _ := filepath.Glob(filepath.Join(dir, "wayland-*"))
	for _, s := range socks {
		name := filepath.Base(s)
		if strings.Contains(name, ".") { // lock files and other programs' sockets
			continue
		}
		if c, err := net.DialTimeout("unix", s, time.Second); err == nil {
			c.Close()
			return name
		}
	}
	return ""
}

func ensureDisplay() {
	if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("WAYLAND_SOCKET") != "" {
		return
	}
	if name := findDisplay(os.Getenv("XDG_RUNTIME_DIR")); name != "" {
		os.Setenv("WAYLAND_DISPLAY", name)
	}
}
