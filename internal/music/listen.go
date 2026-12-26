package music

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"math"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/aable0/willow/internal/sim"
)

type stamped struct {
	at time.Time
	f  Frame
}

// Listener captures the current output (never a microphone) while running.
// Samples are analysed in memory and thrown away.
type Listener struct {
	mu     sync.Mutex
	queue  []stamped
	last   sim.Music
	heard  time.Time
	read   time.Time
	err    error
	cancel context.CancelFunc
}

func (l *Listener) Running() bool { return l.cancel != nil }

func (l *Listener) Start() {
	if l.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	go l.run(ctx)
}

func (l *Listener) Stop() {
	if l.cancel == nil {
		return
	}
	l.cancel()
	l.cancel = nil
	l.mu.Lock()
	l.queue, l.last, l.err, l.heard = nil, sim.Music{}, nil, time.Time{}
	l.mu.Unlock()
}

// Err is the latest capture problem, if any.
func (l *Listener) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Read returns the music as heard delay seconds ago. Kicks and drops are
// reported once.
func (l *Listener) Read(now time.Time, delay float64) sim.Music {
	l.mu.Lock()
	defer l.mu.Unlock()
	due := now.Add(-time.Duration(delay * float64(time.Second)))
	m := l.last
	m.KickHit, m.SnareHit, m.HatHit, m.NoteHit, m.Drop = 0, 0, 0, 0, 0
	n := 0
	if m.Period > 0 && !l.read.IsZero() {
		m.Beat += now.Sub(l.read).Seconds() / m.Period
	}
	l.read = now
	for n < len(l.queue) && !l.queue[n].at.After(due) {
		f := l.queue[n].f
		if f.Heard {
			l.heard = now
			was := m.Parts
			m.Parts, m.Intensity, m.Pull = f.Parts, f.Intensity, f.Pull
			m.KickHit, m.SnareHit = math.Max(was.KickHit, f.KickHit), math.Max(was.SnareHit, f.SnareHit)
			m.HatHit, m.NoteHit = math.Max(was.HatHit, f.HatHit), math.Max(was.NoteHit, f.NoteHit)
			m.Drop = math.Max(m.Drop, f.Drop)
			m.Beat, m.Period, m.Steady, m.NoDrums = f.Beat, f.Period, f.Steady, f.NoDrums
			if f.Period > 0 { // the frame is slightly older than the moment we want
				m.Beat += due.Sub(l.queue[n].at).Seconds() / f.Period
			}
		}
		n++
	}
	l.queue = append(l.queue[:0], l.queue[n:]...)
	m.Active = !l.heard.IsZero() && now.Sub(l.heard) < 3*time.Second
	if !m.Active {
		m = sim.Music{}
	}
	l.last = m
	return m
}

func (l *Listener) run(ctx context.Context) {
	changed := make(chan struct{}, 1)
	go watchOutput(ctx, changed)
	for ctx.Err() == nil {
		err := l.capture(ctx, changed)
		if ctx.Err() != nil {
			return
		}
		l.mu.Lock()
		l.err = err
		l.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
}

func (l *Listener) capture(ctx context.Context, changed <-chan struct{}) error {
	sink, err := defaultSink(ctx)
	if err != nil {
		return err
	}
	sub, stop := context.WithCancel(ctx)
	defer stop()
	cmd := exec.CommandContext(sub, "parec", "--device="+sink+".monitor", "--format=float32le",
		"--rate=24000", "--channels=1", "--latency-msec=25", "--client-name=willow")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer cmd.Wait()
	go func() { // follow the user to another speaker or headset
		for {
			select {
			case <-sub.Done():
				return
			case <-changed:
				if s, err := defaultSink(sub); err == nil && s != sink {
					stop()
					return
				}
			}
		}
	}()
	an := NewAnalyzer()
	titles := make(chan struct{}, 1)
	go watchTitle(sub, titles)
	r := bufio.NewReaderSize(out, 1<<15)
	raw := make([]byte, 256*4)
	x := make([]float32, 256)
	for {
		if _, err := io.ReadFull(r, raw); err != nil {
			stop()
			return err
		}
		for i := range x {
			x[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
		}
		select {
		case <-titles:
			an.NewSong()
		default:
		}
		fs := an.Push(x)
		if len(fs) == 0 {
			continue
		}
		now := time.Now()
		l.mu.Lock()
		if ctx.Err() != nil { // stopped meanwhile: leave nothing behind
			l.mu.Unlock()
			return nil
		}
		l.err = nil
		for _, f := range fs {
			l.queue = append(l.queue, stamped{now, f})
		}
		if len(l.queue) > 400 { // nobody is reading
			l.queue = append(l.queue[:0], l.queue[len(l.queue)-100:]...)
		}
		l.mu.Unlock()
	}
}

func defaultSink(ctx context.Context) (string, error) {
	b, err := exec.CommandContext(ctx, "pactl", "get-default-sink").Output()
	return strings.TrimSpace(string(b)), err
}

// watchTitle tells when the player moves on to another song. The title is only
// compared with the one before. Without playerctl a pause between songs has to
// do.
func watchTitle(ctx context.Context, changed chan<- struct{}) {
	cmd := exec.CommandContext(ctx, "playerctl", "--follow", "metadata", "--format", "{{title}}")
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	defer cmd.Wait()
	last := ""
	for sc := bufio.NewScanner(out); sc.Scan(); {
		title := strings.TrimSpace(sc.Text())
		if title == "" || title == last {
			continue
		}
		if last != "" {
			select {
			case changed <- struct{}{}:
			default:
			}
		}
		last = title
	}
}

func watchOutput(ctx context.Context, changed chan<- struct{}) {
	cmd := exec.CommandContext(ctx, "pactl", "subscribe")
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	defer cmd.Wait()
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		if strings.Contains(sc.Text(), "on server") {
			select {
			case changed <- struct{}{}:
			default:
			}
		}
	}
}
