package main

import "os/exec"

// Only used for a browser launched with a dedicated application profile.
func waitForVisualProcess(cmd *exec.Cmd, onClose func()) {
	err := cmd.Wait()
	diagnosticError("ventana", "salida del navegador dedicado", err)
	onClose()
}
