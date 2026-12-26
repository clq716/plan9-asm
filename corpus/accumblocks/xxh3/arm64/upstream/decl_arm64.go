// Origin: zeebo/xxh3, accum_vector_neon_arm64.s (BSD-2-Clause).

// Package upstream holds the NEON kernel of github.com/zeebo/xxh3 as the
// baseline for the benchmark of the port in the parent directory.
package upstream

import "unsafe"

//go:noescape
func AccumBlocksNEON(acc *[8]uint64, data, key unsafe.Pointer, blocks uint64)
