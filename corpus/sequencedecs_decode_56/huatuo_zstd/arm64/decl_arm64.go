// Origin: the types and constants from klauspost/compress, zstd/seqdec_asm.go (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

package zstd

import "unsafe"

const maxTablesize = 1 << 9

// decSymbol is an FSE table entry: state bits (0-7), extra bits (8-15), next
// state (16-31), baseline (32-63).
type decSymbol uint64

type fseDecoder struct {
	dt             [maxTablesize]decSymbol
	symbolLen      uint16
	actualTableLog uint8
	maxBits        uint8
	stateTable     [256]uint16
	norm           [256]int16
	preDefined     bool
}

type fseState struct {
	dt    []decSymbol
	state decSymbol
}

type sequenceDec struct {
	fse    *fseDecoder
	state  fseState
	repeat bool
}

type sequenceDecs struct {
	litLengths   sequenceDec
	offsets      sequenceDec
	matchLengths sequenceDec
	prevOffset   [3]int
	dict         []byte
	literals     []byte
	out          []byte
	nSeqs        int
	br           *bitReader
	seqSize      int
	windowSize   int
	maxBits      uint8
	maxSyncLen   uint64
}

type seqVals struct {
	ll, ml, mo int
}

type bitReader struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

type decodeAsmContext struct {
	llTable   []decSymbol
	mlTable   []decSymbol
	ofTable   []decSymbol
	llState   uint64
	mlState   uint64
	ofState   uint64
	iteration int
	seqs      []seqVals
	litRemain int
}

// The assembly uses these offsets; a different layout does not compile.
var (
	_ [unsafe.Offsetof(sequenceDecs{}.prevOffset)]byte    = [144]byte{}
	_ [unsafe.Offsetof(sequenceDecs{}.seqSize)]byte       = [256]byte{}
	_ [unsafe.Offsetof(bitReader{}.value)]byte            = [24]byte{}
	_ [unsafe.Offsetof(bitReader{}.cursor)]byte           = [32]byte{}
	_ [unsafe.Offsetof(bitReader{}.bitsRead)]byte         = [40]byte{}
	_ [unsafe.Offsetof(decodeAsmContext{}.mlTable)]byte   = [24]byte{}
	_ [unsafe.Offsetof(decodeAsmContext{}.ofTable)]byte   = [48]byte{}
	_ [unsafe.Offsetof(decodeAsmContext{}.llState)]byte   = [72]byte{}
	_ [unsafe.Offsetof(decodeAsmContext{}.iteration)]byte = [96]byte{}
	_ [unsafe.Offsetof(decodeAsmContext{}.seqs)]byte      = [104]byte{}
	_ [unsafe.Offsetof(decodeAsmContext{}.litRemain)]byte = [128]byte{}
)

// sequenceDecs_decode_56 decodes ctx.iteration+1 sequences from the backward bit
// stream br into ctx.seqs, starting with the states ctx.llState, ctx.mlState and
// ctx.ofState (table entries, not indexes), and resolves repeat offsets. No sequence
// may need more than 56 bits; sequenceDecs_decode has no such limit.
//
// It returns 0 or the error code of the amd64 original: 1 match length without
// offset, 2 match length above 0x20002, 4 more literals than ctx.litRemain,
// 6 read beyond the start of the stream. An overread by the last sequence is only
// visible as br.bitsRead > 64, which bitReader.close reports.
//
// ctx.iteration (-1 after success), ctx.litRemain and s.seqSize are always
// updated, s.prevOffset and br only on success.
//
// Preconditions: the largest numbers of extra bits in the three tables plus the
// three table logs are at most 56; ctx.iteration >= 0 and len(ctx.seqs) >
// ctx.iteration; br comes from bitReader.init, so br.value holds the 8 stream bytes
// at br.cursor unless br.cursor is 0, and at least one bit (the end mark) has been
// read; the tables are valid FSE tables (no next state outside the table).
//
//go:noescape
func sequenceDecs_decode_56(s *sequenceDecs, br *bitReader, ctx *decodeAsmContext) int
