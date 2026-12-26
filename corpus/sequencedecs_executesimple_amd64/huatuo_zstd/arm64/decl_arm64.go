// Origin: the types and constants from klauspost/compress, zstd/seqdec_asm.go (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

package zstd

import "unsafe"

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

// The assembly uses these offsets; a different layout does not compile.
var (
	_ [unsafe.Sizeof(seqVals{})]byte                         = [24]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.seqIndex)]byte    = [24]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.out)]byte         = [32]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.history)]byte     = [56]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.literals)]byte    = [80]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.outPosition)]byte = [104]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.litPosition)]byte = [112]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.windowSize)]byte  = [120]byte{}
)

// sequenceDecs_executeSimpleSVE applies ctx.seqs[ctx.seqIndex:] to ctx.out,
// starting at ctx.outPosition: each sequence appends ll bytes from ctx.literals
// and then ml bytes that begin mo bytes before the current position; positions
// before the start of ctx.out are taken from the end of ctx.history. An overlapping
// match repeats the bytes it has just written.
//
// The literals are read from the start of ctx.literals; the incoming
// ctx.litPosition is ignored. The function returns false if an offset is negative or
// larger than ctx.windowSize or than the bytes available in ctx.out and ctx.history. Then
// ctx.seqIndex is the index of that sequence and its literals have been appended.
// ctx.seqIndex, ctx.outPosition and ctx.litPosition are updated in both cases, except
// if ctx.seqs is empty.
//
// Exactly the bytes of the sequences are read and written. No room is needed
// after the output and the literals; the amd64 original needs 16 bytes.
//
// Preconditions, not checked: ctx.seqIndex < len(ctx.seqs) unless ctx.seqs is empty; no
// negative lengths; ctx.literals and ctx.out are long enough for all sequences;
// ctx.out does not overlap the literals or the history. An offset of 0 is only
// meaningful with ml = 0; with a longer match the skipped bytes keep their old value.
// The amd64 original also needs ml >= 3, this function does not. It needs a
// CPU with SVE.
//
//go:noescape
func sequenceDecs_executeSimpleSVE(ctx *executeAsmContext) bool
