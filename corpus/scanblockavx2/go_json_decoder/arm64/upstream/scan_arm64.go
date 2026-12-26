// Origin: goccy/go-json, internal/decoder/scan_arm64.go (MIT).

// Package upstream holds the arm64 version of github.com/goccy/go-json (MIT
// License) for comparison in the benchmarks.
package upstream

import "unsafe"

// ScanBlockNEON is scanBlockNEON of the original project.
//
//go:noescape
func ScanBlockNEON(p unsafe.Pointer, m unsafe.Pointer)
