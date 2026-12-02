package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var lastStallTrace atomic.Int64

// Record function names only. Raw stacks can include addresses and arguments.
func traceDetailStall(reason string) {
	if !diagnosticEnabled.Load() {
		return
	}
	now := time.Now().Unix()
	last := lastStallTrace.Load()
	if now-last < 60 || !lastStallTrace.CompareAndSwap(last, now) {
		return
	}
	diagnosticEvent("WARN", "ficha", fmt.Sprintf("%s; goroutines=%d", reason, runtime.NumGoroutine()))
	count, _ := runtime.GoroutineProfile(nil)
	if count > 256 {
		return
	}
	records := make([]runtime.StackRecord, count+8)
	n, ok := runtime.GoroutineProfile(records)
	if !ok {
		return
	}
	seen := make(map[string]bool)
	for _, record := range records[:n] {
		frames := runtime.CallersFrames(record.Stack())
		var names []string
		appFrame := false
		for len(names) < 20 {
			frame, more := frames.Next()
			names = append(names, frame.Function)
			if strings.HasPrefix(frame.Function, "main.") {
				appFrame = true
			}
			if !more {
				break
			}
		}
		path := strings.Join(names, " > ")
		if appFrame && !seen[path] {
			seen[path] = true
			diagnosticEvent("WARN", "pila", path)
		}
		if len(seen) >= 12 {
			break
		}
	}
}

// Track only a visible detail window. A late heartbeat is diagnostic evidence,
// never a reason to close a process or discard pending data.
type detailWatch struct {
	mu     sync.Mutex
	timers map[string]*time.Timer
	closed bool
}

func (d *detailWatch) update(session string, visible bool, limit time.Duration, report func()) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}
	if old := d.timers[session]; old != nil {
		old.Stop()
		delete(d.timers, session)
	}
	if !visible || len(d.timers) >= 16 {
		return
	}
	if d.timers == nil {
		d.timers = make(map[string]*time.Timer)
	}
	var timer *time.Timer
	timer = time.AfterFunc(limit, func() {
		d.mu.Lock()
		current := d.timers[session] == timer
		if current {
			delete(d.timers, session)
		}
		d.mu.Unlock()
		if current {
			report()
		}
	})
	d.timers[session] = timer
}
func (d *detailWatch) finish() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	for _, t := range d.timers {
		t.Stop()
	}
	d.timers = nil
}
