//go:build !windows && !darwin && !linux

package main

func injectLabSearchPerformance(page string) string{return page}
