package music

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Runs the whole listening path against stand-ins for pactl and parec, so no
// real sound is needed.
func TestListenerDeliversMusic(t *testing.T) {
	dir := t.TempDir()
	x, _ := song(1, part{"verse", 6, verse})
	raw := make([]byte, len(x)*4)
	for i, v := range x {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	pcm := filepath.Join(dir, "pcm")
	os.WriteFile(pcm, raw, 0o644)
	os.WriteFile(filepath.Join(dir, "pactl"), []byte("#!/bin/sh\n[ \"$1\" = get-default-sink ] && echo fake || exec sleep 5\n"), 0o755)
	os.WriteFile(filepath.Join(dir, "parec"), []byte("#!/bin/sh\ncat "+pcm+"\nexec sleep 5\n"), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	var l Listener
	l.Start()
	defer l.Stop()
	kicks, active := 0, false
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end) && !(kicks > 0 && active); time.Sleep(10 * time.Millisecond) {
		m := l.Read(time.Now(), 0)
		active = active || m.Active
		if m.Kick > 0 {
			kicks++
		}
	}
	if !active || kicks == 0 {
		t.Errorf("active %v, kicks %d, err %v", active, kicks, l.Err())
	}
	l.Stop()
	if l.Read(time.Now(), 0).Active {
		t.Error("still active after Stop")
	}
}
