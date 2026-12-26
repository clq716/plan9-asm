// Origin: emmansun/gmsm, mldsa/field_arm64.go (MIT).

// Package upstream holds the NEON version of github.com/emmansun/gmsm as the
// baseline for the benchmark of the port in the parent directory.
package upstream

import "unsafe"

//go:noescape
func MakeHintPolyGamma32NEON(ct0, cs2, w, hint unsafe.Pointer)
