//go:build plan9_record

package delta

import "plan9asm/internal/golden"

// The original assembly takes these from its package.
const blockSize = 128

var rotateLeft32 = [8]uint32{7, 0, 1, 2, 3, 4, 5, 6}

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: blockDeltaInt32AVX2},
}
