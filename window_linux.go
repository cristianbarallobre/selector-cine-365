//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func launchVisualWindow(url, profile string, onClose func(), heartbeat func() bool, onDefaultBrowser func()) error {
	if os.Getenv("ATLAS_TEST_NO_BROWSER") == "1" {
		fmt.Println("ATLAS_URL", url)
		return nil
	}
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
		browser, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		cmd := exec.Command(browser, "--app="+url, "--user-data-dir="+profile, "--disable-background-mode", "--no-first-run", "--no-default-browser-check")
		if err := cmd.Start(); err != nil {
			return err
		}
		nativeDesktopWindowActive.Store(true)
		go waitForVisualProcess(cmd, onClose)
		return nil
	}
	return fmt.Errorf("Se necesita Chromium o Google Chrome para abrir la ventana")
}
func notifyError(title, body string) { fmt.Fprintln(os.Stderr, title, body) }

func maybeNativeChild() bool { return false }

func traceHTTP(path, userAgent string) {}
