//go:build plan9_record

package decoder

import "plan9asm/internal/golden"

// Declared in the original's test files.

type scanMasks struct {
	quote     uint64 // bytes == 0x22
	backslash uint64 // bytes == 0x5c
	open      uint64 // bytes == 0x5b after folding with 0xdf ('[' and '{')
	close     uint64 // bytes == 0x5d after folding with 0xdf (']' and '}')
}

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: scanBlockAVX2},
}
