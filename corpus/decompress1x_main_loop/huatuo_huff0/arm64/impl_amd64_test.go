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

type decompress1xContext struct {
	pbr      *bitReaderShifted
	peekBits uint8
	out      *byte
	outCap   int
	tbl      *dEntrySingle
	decoded  int
}

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: decompress1x_main_loop_amd64},
	{Name: "bmi2", Need: "bmi2", Fn: decompress1x_main_loop_bmi2},
}
