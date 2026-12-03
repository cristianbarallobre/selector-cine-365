package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Navigate a real Chromium document away from the application and observe its
// authenticated request disconnect through the production HTTP middleware.
func TestBrowserTabNavigationInChromium(t *testing.T) {
	var browser string
	for _, path := range []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")} {
		if _, err := os.Stat(path); err == nil {
			browser = path
			break
		}
	}
	if browser == "" {
		t.Skip("Chromium no instalado")
	}
	page, err := makeHTML("", "test")
	if err != nil {
		t.Fatal(err)
	}
	probe := "<script>async function probeTab(){if((await fetch('/test-tab')).status===200){location.replace('about:blank')}else{setTimeout(probeTab,100)}};window.addEventListener('load',probeTab)</script>"
	a := &runningApp{token: "test", html: []byte(strings.Replace(page, "</body>", probe+"</body>", 1)), stopCh: make(chan struct{})}
	a.tabs.start(a.stop, time.Minute, 300*time.Millisecond)
	defer a.tabs.finish()
	seen := make(chan bool, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/test-tab", func(w http.ResponseWriter, r *http.Request) {
		a.tabs.mu.Lock()
		open := a.tabs.open
		a.tabs.mu.Unlock()
		if open == 0 {
			w.WriteHeader(202)
			return
		}
		select {
		case seen <- true:
		default:
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/browser-tabs.js" || r.URL.Path == "/" || r.URL.Path == "/api/window/tab" {
			a.serveHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(diagnosticHTTP(mux))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--no-first-run", "--disable-extensions", "--user-data-dir="+t.TempDir(), "--remote-debugging-port=0", srv.URL)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); cmd.Wait() }()
	select {
	case <-seen:
	case <-ctx.Done():
		t.Fatal("el navegador no abrió la conexión")
	}
	select {
	case <-a.stopCh:
	case <-ctx.Done():
		t.Fatal("el navegador no liberó el motor al salir de la pestaña")
	}
}
