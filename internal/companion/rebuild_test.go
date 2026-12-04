package companion

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// A save during a rebuild does not cancel it: it finishes and writes Plan.lua, then exactly one more
// rebuild runs, however many saves came meanwhile.
func TestSaveDuringRebuildRunsOneMore(t *testing.T) {
	s, fs, digestOut := digestEnv(t, true, true)
	var logs []string
	var mu sync.Mutex
	s.cfg.Log = func(l string) { mu.Lock(); logs = append(logs, l); mu.Unlock() }
	started, release := make(chan struct{}, 4), make(chan struct{})
	var runs int
	s.rebuildFn = func() {
		mu.Lock()
		runs++
		first := runs == 1
		mu.Unlock()
		started <- struct{}{}
		if first {
			<-release
		}
		s.writeDigest()
	}
	s.requestDigest()
	<-started
	write(t, fs, strings.Replace(capture, "capturedAt = 200", "capturedAt = 300", 1))
	s.requestDigest() // two saves while the first rebuild runs: one more rebuild, not two
	s.requestDigest()
	close(release)
	<-started
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		idle := !s.rebuilding
		s.mu.Unlock()
		if idle {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if runs != 2 {
		t.Errorf("rebuilds = %d, want 2", runs)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(digestOut), "Plan.lua")); err != nil {
		t.Errorf("no Plan.lua: %v", err)
	}
	if b, _ := os.ReadFile(digestOut); !regexp.MustCompile(`capturedAt = 300`).Match(b) && !strings.Contains(string(b), "New") {
		t.Errorf("digest lacks the newest save:\n%s", b)
	}
	if len(logs) != 2 || !strings.Contains(logs[1], "rebuild used capture") || !strings.Contains(logs[1], "took") || !strings.Contains(logs[1], "Plan.lua after") {
		t.Errorf("logs = %q", logs)
	}
}

// Changes that keep coming do not push the rebuild back: it falls due once, counted from the first.
func TestDueDigestIsNotPushedBack(t *testing.T) {
	s := New(Config{Debounce: time.Hour})
	s.dueDigest()
	first := s.digestDue
	time.Sleep(2 * time.Millisecond)
	s.dueDigest()
	if !s.digestDue.Equal(first) {
		t.Errorf("due moved from %v to %v", first, s.digestDue)
	}
}
