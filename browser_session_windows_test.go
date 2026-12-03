package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// The CDP driver opens two top-level tabs in a disposable browser profile.
func TestDesktopSessionAcrossReadTimeout(t *testing.T) {
	if os.Getenv("CINE_SESSION_AUDIT") != "1" {
		t.Skip("prueba prolongada opcional")
	}
	browser := filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe")
	if _, err := os.Stat(browser); err != nil {
		browser = filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	}
	page, err := makeHTML("", "test")
	if err != nil {
		t.Fatal(err)
	}
	a := &runningApp{token: "test", html: []byte(page), stopCh: make(chan struct{})}
	a.tabs.start(a.stop, time.Minute, 5*time.Second)
	defer a.tabs.finish()
	var connections atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/window/tab":
			connections.Add(1)
			a.serveHTTP(w, r)
		case "/test-connected":
			a.tabs.mu.Lock()
			open := a.tabs.open
			a.tabs.mu.Unlock()
			if open == 0 {
				w.WriteHeader(202)
			} else {
				w.WriteHeader(204)
			}
		case "/api/ping":
			select {
			case <-a.stopCh:
				http.Error(w, "motor cerrado", 503)
				return
			default:
			}
			a.serveHTTP(w, r)
		case "/", "/browser-tabs.js":
			a.serveHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	srv := httptest.NewUnstartedServer(mux)
	srv.Config.Handler = localHTTPGuard(srv.Listener.Addr().String(), mux)
	srv.Config.ReadTimeout = 90 * time.Second
	srv.Start()
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dir := t.TempDir()
	cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--no-first-run", "--user-data-dir="+dir, "--remote-debugging-port=0", "about:blank")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); cmd.Wait() }()
	drive := exec.CommandContext(ctx, "node", "scripts/auditoria-pestanas.cjs", dir, srv.URL)
	if output, err := drive.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	if connections.Load() != 1 {
		t.Fatalf("se esperaba una conexión compartida, hubo %d", connections.Load())
	}
	select {
	case <-a.stopCh:
	case <-time.After(12 * time.Second):
		t.Fatal("el motor no recibió el cierre de la última pestaña")
	}
}
