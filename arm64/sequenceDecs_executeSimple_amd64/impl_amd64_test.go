package zstd

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.

type seqVals struct {
	ll, ml, mo int
}

type executeAsmContext struct {
	seqs        []seqVals
	seqIndex    int
	out         []byte
	history     []byte
	literals    []byte
	outPosition int
	litPosition int
	windowSize  int
}

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: sequenceDecs_executeSimple_amd64},
}
