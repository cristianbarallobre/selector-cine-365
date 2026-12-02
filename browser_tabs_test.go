package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTabReloadCloseAndMultipleDocuments(t *testing.T) {
	a := &runningApp{token: "test", html: []byte("<html lang=\"es\">"), stopCh: make(chan struct{})}
	a.tabs.start(a.stop, time.Second, 80*time.Millisecond)
	defer a.tabs.finish()
	srv := httptest.NewServer(http.HandlerFunc(a.serveHTTP))
	defer srv.Close()
	page, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	html, err := io.ReadAll(page.Body)
	page.Body.Close()
	if err != nil || !strings.Contains(string(html), "data-cine-browser-tab") {
		t.Fatal("missing browser marker", err)
	}
	connect := func() func() {
		ctx, cancel := context.WithCancel(context.Background())
		req, err := http.NewRequestWithContext(ctx, "POST", srv.URL+"/api/window/tab", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Atlas-Token", "test")
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		if r.StatusCode != 200 {
			cancel()
			r.Body.Close()
			t.Fatal(r.StatusCode)
		}
		return func() { cancel(); r.Body.Close() }
	}
	first, second := connect(), connect()
	first()
	select {
	case <-a.stopCh:
		t.Fatal("closed with a second tab")
	case <-time.After(140 * time.Millisecond):
	}
	second()
	reload := connect()
	select {
	case <-a.stopCh:
		t.Fatal("closed while reloading")
	case <-time.After(140 * time.Millisecond):
	}
	reload()
	select {
	case <-a.stopCh:
	case <-time.After(time.Second):
		t.Fatal("last tab did not release server")
	}
}
func TestTabDoesNotTrustForeignRequestOrOwnNativeLifetime(t *testing.T) {
	a := &runningApp{token: "test", stopCh: make(chan struct{})}
	for _, tc := range []struct {
		key    string
		status int
	}{{"", 403}, {"test", 204}} {
		r := httptest.NewRequest("POST", "/api/window/tab", nil)
		r.Header.Set("X-Atlas-Token", tc.key)
		w := httptest.NewRecorder()
		a.serveBrowserTab(w, r)
		if w.Code != tc.status {
			t.Fatal(w.Code)
		}
	}
}
func TestDetailWatchClearsClosedWindowAndReportsStall(t *testing.T) {
	var d detailWatch
	defer d.finish()
	report := make(chan bool, 2)
	notify := func() { report <- true }
	d.update("x", true, 30*time.Millisecond, notify)
	d.update("x", false, 30*time.Millisecond, notify)
	select {
	case <-report:
		t.Fatal("closed detail reported")
	case <-time.After(70 * time.Millisecond):
	}
	d.update("x", true, 15*time.Millisecond, notify)
	select {
	case <-report:
	case <-time.After(time.Second):
		t.Fatal("missing diagnostic")
	}
}
