//go:build !windows && !darwin

package main

import ("errors"; "context")

func chooseBackupFolder(ctx context.Context) (string, error) { return "", errors.New("Introduce la ruta completa en el campo de carpeta") }
