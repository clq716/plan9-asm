//go:build plan9_record

package sha256

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type Digest struct {
	h     [8]uint32
	x     [64]byte
	nx    int
	len   uint64
	is224 bool
}

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx avx2 bmi2", Fn: blockAVX2},
	{Name: "shani", Need: "sha_ni ssse3 sse4_1", Fn: blockSHANI},
}
