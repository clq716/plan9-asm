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

type bitReader struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

type decodeSyncAsmContext struct {
	llTable     []decSymbol
	mlTable     []decSymbol
	ofTable     []decSymbol
	llState     uint64
	mlState     uint64
	ofState     uint64
	iteration   int
	litRemain   int
	out         []byte
	outPosition int
	literals    []byte
	litPosition int
	history     []byte
	windowSize  int
	ll          int
	ml          int
	mo          int
}

// The assembly uses these offsets; a different layout does not compile.
var (
	_ [unsafe.Offsetof(sequenceDecs{}.prevOffset)]byte          = [144]byte{}
	_ [unsafe.Offsetof(sequenceDecs{}.seqSize)]byte             = [256]byte{}
	_ [unsafe.Offsetof(bitReader{}.value)]byte                  = [24]byte{}
	_ [unsafe.Offsetof(bitReader{}.cursor)]byte                 = [32]byte{}
	_ [unsafe.Offsetof(bitReader{}.bitsRead)]byte               = [40]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.mlTable)]byte     = [24]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.ofTable)]byte     = [48]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.llState)]byte     = [72]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.iteration)]byte   = [96]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.litRemain)]byte   = [104]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.out)]byte         = [112]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.outPosition)]byte = [136]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.literals)]byte    = [144]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.litPosition)]byte = [168]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.history)]byte     = [176]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.windowSize)]byte  = [200]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.ll)]byte          = [208]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.mo)]byte          = [224]byte{}
)

// sequenceDecs_decodeSyncSVE decodes ctx.iteration+1 sequences from the
// backward bit stream br, starting with the states ctx.llState, ctx.mlState and
// ctx.ofState (table entries, not indexes), and executes each of them at once: it
// appends literals and then a match to ctx.out[:cap(ctx.out)], starting at
// ctx.outPosition. Match positions before the start of ctx.out are taken from the end
// of ctx.history. An overlapping match repeats the bytes it has just written.
//
// It returns 0 or the error code of the amd64 original:
//
//	1 match length without offset       (sets ctx.ml)
//	2 match length above 0x20002        (sets ctx.ml)
//	3 offset beyond window or history   (sets ctx.mo and ctx.outPosition; the
//	                                    literals of the sequence are written)
//	4 more literals than ctx.litRemain  (sets ctx.ll)
//	5 more bytes than cap(ctx.out)      (sets ctx.ll, ctx.ml and ctx.outPosition)
//	6 read beyond the start of the stream
//
// An overread by the last sequence is only visible as br.bitsRead > 64, which
// bitReader.close reports. ctx.iteration (-1 after success), ctx.litRemain, s.seqSize
// and s.prevOffset are always updated, ctx.outPosition, ctx.litPosition and br on
// success. The literals are read from the start of ctx.literals; the incoming
// ctx.litPosition is ignored.
//
// Exactly the bytes of the sequences are read and written. No room is needed after the output and
// the literals; the amd64 original needs 16 bytes.
//
// Preconditions: ctx.iteration >= 0; ctx.litRemain <= len(ctx.literals); br comes from
// bitReader.init, so br.value holds the 8 stream bytes at br.cursor unless br.cursor
// is 0, and at least one bit (the end mark) has been read; the tables are valid FSE
// tables (at most 9 state bits, at most 31 offset and 16 length extra bits, no next
// state outside the table); ctx.out does not overlap the literals or the history.
//
// The amd64 original also needs match lengths of at least 3 and previous offsets that
// are not 0: with s.prevOffset[0] = 0 it accepts the offset -1 and reads beyond the
// history. This function has neither limit, an offset of -1 is error 3. It
// needs a CPU with SVE.
//
//go:noescape
func sequenceDecs_decodeSyncSVE(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int
