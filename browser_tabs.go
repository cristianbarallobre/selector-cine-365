package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// The default browser launcher returns before its tab closes. Each document
// therefore owns a cancellable loopback request for its entire lifetime.
type browserTabs struct {
	mu         sync.Mutex
	stop       func()
	timer      *time.Timer
	generation uint64
	open       int
	grace      time.Duration
}

func (t *browserTabs) armLocked(delay time.Duration) {
	t.generation++
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
	if t.stop == nil || t.open != 0 {
		return
	}
	generation := t.generation
	t.timer = time.AfterFunc(delay, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if t.generation == generation && t.open == 0 && t.stop != nil {
			t.stop()
		}
	})
}

func (t *browserTabs) start(stop func(), startup, grace time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stop = stop
	t.grace = grace
	t.armLocked(startup)
}

func (t *browserTabs) page() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stop == nil {
		return false
	}
	// A reloaded document may take longer to initialize than the disconnect grace.
	if t.open == 0 {
		t.armLocked(time.Minute)
	}
	return true
}

func (t *browserTabs) finish() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stop = nil
	t.armLocked(0)
}

func (a *runningApp) serveBrowserTab(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !a.auth(r) {
		http.Error(w, "No autorizado", 403)
		return
	}
	t := &a.tabs
	t.mu.Lock()
	if t.stop == nil {
		t.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	t.open++
	t.armLocked(0)
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		t.open--
		if t.open == 0 {
			t.armLocked(t.grace)
		}
		t.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/plain")
	if _, err := fmt.Fprintln(w, "ok"); err != nil {
		return
	}
	if err := http.NewResponseController(w).Flush(); err != nil {
		return
	}
	select {
	case <-r.Context().Done():
	case <-a.stopCh:
	}
}
