package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestUnreadableInitialStateIsPreserved(t *testing.T) {
	dir := t.TempDir()
	for _, data := range [][]byte{nil, {0xff}, []byte("# Sin películas")} {
		path := filepath.Join(dir, "lista.txt")
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := getInitialState(path); err == nil {
			t.Fatal("se aceptó una lista dañada")
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != string(data) {
			t.Fatal("cambió el original", err)
		}
	}
	if _, err := getInitialState(dir); err == nil {
		t.Fatal("se ignoró un fallo de lectura")
	}
}
func TestDamagedOverridesSurviveBothWriteRoutes(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "identificaciones_tmdb.json")
	if err := os.WriteFile(file, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	p := newAvailabilityServer(dir, dir)
	if p.saveOverride("Ejemplo", 2000, 123) == nil || p.importManualOverrides(map[string]int{"ejemplo|2000": 123}) == nil {
		t.Fatal("se aceptó escritura sobre datos dañados")
	}
	data, err := os.ReadFile(file)
	if err != nil || string(data) != "{" {
		t.Fatal("se perdió el original", err)
	}
}
func TestOSProcessOwnsProfile(t *testing.T) {
	if dir := os.Getenv("CINE_TEST_LOCK_OWNER"); dir != "" {
		release, err := lockProfile(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		if err = os.WriteFile(filepath.Join(dir, "ready"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		for {
			if _, err = os.Stat(filepath.Join(dir, "close")); err == nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	dir := t.TempDir()
	for _, crash := range []bool{false, true, false} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOSProcessOwnsProfile$")
		cmd.Env = append(os.Environ(), "CINE_TEST_LOCK_OWNER="+dir)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cmd.Process.Kill() })
		ready := filepath.Join(dir, "ready")
		closeFile := filepath.Join(dir, "close")
		deadline := time.Now().Add(10 * time.Second)
		for {
			if _, err := os.Stat(ready); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("el proceso no adquirió el perfil")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if unlock, err := lockProfile(dir); !errors.Is(err, errProfileInUse) {
			if unlock != nil {
				unlock()
			}
			t.Fatal("instancia duplicada", err)
		}
		if crash {
			if err := cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(closeFile, nil, 0600); err != nil {
			t.Fatal(err)
		}
		closed := make(chan struct{})
		go waitForVisualProcess(cmd, func() { close(closed) })
		select {
		case <-closed:
		case <-time.After(10 * time.Second):
			t.Fatal("el proceso no finalizó")
		}
		if cmd.ProcessState == nil || (!crash && !cmd.ProcessState.Success()) {
			t.Fatal("salida inesperada")
		}
		if err := os.Remove(ready); err != nil {
			t.Fatal(err)
		}
		if !crash {
			if err := os.Remove(closeFile); err != nil {
				t.Fatal(err)
			}
		}
	}
}
