// Origin: the types from klauspost/compress, zstd/seqdec_asm.go (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

package zstd

import "unsafe"

type seqVals struct{ ll, ml, mo int }

type executeAsmContext struct {
	seqs        []seqVals
	seqIndex    int
	out         []byte
	history     []byte
	literals    []byte
	outPosition int
	litPosition int
	windowSize  int
	prefetch    bool
}

// The assembly uses these offsets; a different layout does not compile.
var (
	_ [unsafe.Offsetof(executeAsmContext{}.seqIndex)]byte    = [24]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.out)]byte         = [32]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.history)]byte     = [56]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.literals)]byte    = [80]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.outPosition)]byte = [104]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.litPosition)]byte = [112]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.windowSize)]byte  = [120]byte{}
	_ [unsafe.Offsetof(executeAsmContext{}.prefetch)]byte    = [128]byte{}
)

//go:noescape
func sequenceDecs_executeSimple_safe_arm64(ctx *executeAsmContext) bool
