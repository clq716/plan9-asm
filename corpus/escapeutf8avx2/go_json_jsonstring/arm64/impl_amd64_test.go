//go:build plan9_record

package jsonstring

import "plan9asm/internal/golden"

// Declared in the original's test files.

type nibbleTables struct {
	Lo [16]byte
	Hi [16]byte
}

type utf8Tables struct {
	Byte1High [16]byte
	Byte1Low  [16]byte
	Byte2High [16]byte
}

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: escapeUTF8AVX2},
}
