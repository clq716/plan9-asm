//go:build plan9_record

package compress

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type State struct {
	CV [8]uint32 // the current chain value
	S  [4]uint32 // salt (zero by default)
}

var impls = []golden.Impl[portFn]{
	{Name: "avx", Fn: blocksAVX},
	{Name: "sse2", Fn: blocksSSE2},
	{Name: "sse41", Fn: blocksSSE41},
}
