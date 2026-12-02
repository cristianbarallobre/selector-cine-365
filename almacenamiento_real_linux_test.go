//go:build linux

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestAuditPhysicalStorageFailures(t *testing.T) {
	root := os.Getenv("CINE_TINY_VOLUME")
	if root == "" {
		t.Skip("requiere tmpfs de prueba de 2 MiB")
	}
	dir, err := os.MkdirTemp(root, "cine-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "colecciones.json")
	txt := filepath.Join(dir, "lista.txt")
	if err = saveLibrary(path, txt, initialLibrary("Antes")); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	checkOriginal := func() {
		t.Helper()
		got, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(got, original) {
			t.Fatal("cambió el JSON válido", e)
		}
		got, e = os.ReadFile(txt)
		if e != nil || string(got) != "Antes" {
			t.Fatal("cambió el espejo TXT", e)
		}
	}
	filler := filepath.Join(dir, "relleno")
	if err = os.WriteFile(filler, make([]byte, 4<<20), 0600); !errors.Is(err, syscall.ENOSPC) {
		t.Fatal("se esperaba ENOSPC del sistema", err)
	}
	if err = saveLibrary(path, txt, initialLibrary("Después")); !errors.Is(err, syscall.ENOSPC) {
		t.Fatal("guardado con disco lleno", err)
	}
	checkOriginal()
	if err = os.Remove(filler); err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	if err = saveLibrary(path, txt, initialLibrary("Después")); !errors.Is(err, os.ErrPermission) {
		t.Fatal("guardado sin permiso", err)
	}
	checkOriginal()
	if err = os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err = saveLibrary(path, txt, initialLibrary("Después")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(txt)
	if err != nil || string(got) != "Después" {
		t.Fatal("falló el reintento", err)
	}
}
