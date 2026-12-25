package chacha20

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: blocksAmd64SSE2},
}

func portOther(b *testing.B, label string, p []byte) {}
