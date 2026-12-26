//go:build plan9_record

package huff0

import "plan9asm/internal/golden"

// Declared in the original's test files.

type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

type dEntrySingle struct {
	entry uint16
}

type decompress4xContext struct {
	pbr      *[4]bitReaderShifted
	peekBits uint8
	out      *byte
	dstEvery int
	tbl      *dEntrySingle
	decoded  int
	limit    *byte
}

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: decompress4x_main_loop_amd64},
}
