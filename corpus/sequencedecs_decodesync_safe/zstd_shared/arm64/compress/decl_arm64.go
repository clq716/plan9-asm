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
	ll          int // set on error
	ml          int // set on error
	mo          int // set on error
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
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.ml)]byte          = [216]byte{}
	_ [unsafe.Offsetof(decodeSyncAsmContext{}.mo)]byte          = [224]byte{}
)

//go:noescape
func sequenceDecs_decodeSync_safe_arm64(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int
