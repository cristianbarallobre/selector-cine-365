//go:build !windows && !darwin && !linux

package main

// En otras plataformas la interfaz estable permanece sin cambios.
func injectLabReactions(page string) string{return page}
