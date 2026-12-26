// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Written for this port (Kunpeng 920B); the representation of the GHASH accumulator
// and the table layout are those of Go's gcm_arm64.s. One multiplication by H with
// four independent PMULL and a reduction with a shorter dependency chain; the final
// byte reversal of the last product is folded into one TBL.

//go:build !purego

#include "textflag.h"

// TBL indices of a full byte reversal, then the reduction constant
DATA gcmFinConst<>+0x00(SB)/8, $0x08090a0b0c0d0e0f
DATA gcmFinConst<>+0x08(SB)/8, $0x0001020304050607
DATA gcmFinConst<>+0x10(SB)/8, $0xC200000000000000
GLOBL gcmFinConst<>(SB), (NOPTR+RODATA), $24

// func gcmAesFinish(productTable *[256]byte, tagMask, T *[16]byte, pLen, dLen uint64)
TEXT ·gcmAesFinish(SB), NOSPLIT, $0-40
	MOVD  productTable+0(FP), R0
	MOVD  tagMask+8(FP), R1
	MOVD  T+16(FP), R2
	MOVD  pLen+24(FP), R3
	MOVD  dLen+32(FP), R4
	MOVD  $gcmFinConst<>(SB), R5
	FMOVQ (R2), F0                         // the accumulator
	FMOVQ 224(R0), F3                      // H
	LSL   $3, R3, R3
	LSL   $3, R4, R4
	FMOVD R4, F1
	FMOVD R3, F2
	FMOVQ (R1), F5                         // tagMask
	FMOVQ (R5), F6
	FMOVD 16(R5), F7
	VTRN1 V2.D2, V1.D2, V1.D2              // bit lengths: data, plaintext
	VEXT  $8, V3.B16, V3.B16, V4.B16       // H with the halves swapped
	VEOR  V1.B16, V0.B16, V0.B16

	VPMULL  V0.D1, V3.D1, V16.Q1           // lo*lo
	VPMULL2 V0.D2, V3.D2, V17.Q1           // hi*hi
	VPMULL  V0.D1, V4.D1, V18.Q1           // lo*hi
	VPMULL2 V0.D2, V4.D2, V19.Q1           // hi*lo

	VPMULL V17.D1, V7.D1, V20.Q1
	VEXT   $8, V16.B16, V17.B16, V21.B16   // (hi*hi).hi, (lo*lo).lo
	VEXT   $8, V17.B16, V16.B16, V22.B16   // (lo*lo).hi, (hi*hi).lo
	VEOR3  V18.B16, V19.B16, V21.B16, V21.B16
	VEOR   V20.B16, V21.B16, V21.B16
	VPMULL V21.D1, V7.D1, V23.Q1
	VEOR   V21.B16, V22.B16, V22.B16
	VREV64 V22.B16, V22.B16
	VEOR   V5.B16, V22.B16, V22.B16
	VTBL   V6.B16, [V23.B16], V23.B16      // byte reversal = REV64 of the swapped halves
	VEOR   V23.B16, V22.B16, V22.B16
	FMOVQ  F22, (R2)
	RET
