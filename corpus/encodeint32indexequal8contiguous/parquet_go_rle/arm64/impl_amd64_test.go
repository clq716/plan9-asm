//go:build plan9_record

package rle

import (
	"testing"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "sse", Fn: encodeInt32IndexEqual8ContiguousSSE},
	{Name: "avx2", Need: "avx2", Fn: encodeInt32IndexEqual8ContiguousAVX2},
}

// TestPortHalves shows where the AVX2 version differs from the SSE version.
func TestPortHalves(t *testing.T) {
	if !golden.Has("avx2") {
		t.Skip("CPU lacks avx2")
	}
	x := [][8]int32{{1, 1, 1, 1, 2, 2, 2, 2}}
	if sse, avx2 := encodeInt32IndexEqual8ContiguousSSE(x), encodeInt32IndexEqual8ContiguousAVX2(x); sse != 1 || avx2 != 0 {
		t.Fatalf("SSE returned %d and AVX2 %d, expected 1 and 0", sse, avx2)
	}
}
