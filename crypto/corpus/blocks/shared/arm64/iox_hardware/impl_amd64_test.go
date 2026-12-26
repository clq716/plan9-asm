//go:build plan9_record

package hardware

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: blocksAVX2},
	{Name: "ssse3", Need: "ssse3", Fn: blocksSSSE3},
}

func portOther(b *testing.B, label string, p []byte) {}
