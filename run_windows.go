//go:build windows

package main

import "github.com/lumiocraft/beatpet/internal/overlay"

func run(scale float64, selftest bool) error { return overlay.Run(version, scale, selftest) }
