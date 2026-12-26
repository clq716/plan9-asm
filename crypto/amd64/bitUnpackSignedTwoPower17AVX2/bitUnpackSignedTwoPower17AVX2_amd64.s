// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

// Attribution: The AVX2 vectorization approach used by
// internalNTTAVX2/internalInverseNTTAVX2 in this file is inspired by
// the CRYSTALS-Dilithium project: https://github.com/pq-crystals/dilithium

// All scalar constants packed into a single 56-byte table; use VPBROADCASTD to load.
DATA fieldConsts<>+0x00(SB)/4, $4236238847  // qNegInv
DATA fieldConsts<>+0x04(SB)/4, $8380417     // q
DATA fieldConsts<>+0x08(SB)/4, $4190208     // qMinus1Div2
DATA fieldConsts<>+0x0c(SB)/4, $127         // plus127
DATA fieldConsts<>+0x10(SB)/4, $1025        // decomposeMul1025
DATA fieldConsts<>+0x14(SB)/4, $15          // decomposeMask15
DATA fieldConsts<>+0x18(SB)/4, $523776      // decompose2Gamma32
DATA fieldConsts<>+0x1c(SB)/4, $11275       // decomposeMul11275
DATA fieldConsts<>+0x20(SB)/4, $43          // decomposeConst43
DATA fieldConsts<>+0x24(SB)/4, $1           // one
DATA fieldConsts<>+0x28(SB)/4, $190464      // decompose2Gamma88
DATA fieldConsts<>+0x2c(SB)/4, $41978       // invDegreeMontgomery
GLOBL fieldConsts<>(SB), RODATA, $48

DATA bitPackConsts17<>+0x00(SB)/4, $8511489  // r17 + q = 131072 + 8380417
GLOBL bitPackConsts17<>(SB), RODATA, $4

// bitUnpack18ShufMask — VPSHUFB control for 18-bit extraction.
// With overlapping 16-byte loads, lane 0 holds input bytes [0..15] and lane 1
// holds input bytes [2..17]. The shuffle maps each lane to 4 overlapping dwords:
//   lane 0: [0,1,2,3], [2,3,4,5], [4,5,6,7], [6,7,8,0x80]
//   lane 1: [7,8,9,10], [9,10,11,12], [11,12,13,14], [13,14,15,0x80]
DATA bitUnpack18ShufMask<>+0x00(SB)/8, $0x0504030203020100
DATA bitUnpack18ShufMask<>+0x08(SB)/8, $0x8008070607060504
DATA bitUnpack18ShufMask<>+0x10(SB)/8, $0x0C0B0A090A090807
DATA bitUnpack18ShufMask<>+0x18(SB)/8, $0x800F0E0D0E0D0C0B
GLOBL bitUnpack18ShufMask<>(SB), RODATA, $32

// bitUnpack18ShiftVec — VPSRLVD per-dword shift amounts for 18-bit extraction.
// Each group of 4 shifts: dword0>>0, dword1>>2, dword2>>4, dword3>>6.
DATA bitUnpack18ShiftVec<>+0x00(SB)/8, $0x0000000200000000
DATA bitUnpack18ShiftVec<>+0x08(SB)/8, $0x0000000600000004
DATA bitUnpack18ShiftVec<>+0x10(SB)/8, $0x0000000200000000
DATA bitUnpack18ShiftVec<>+0x18(SB)/8, $0x0000000600000004
GLOBL bitUnpack18ShiftVec<>(SB), RODATA, $32

DATA bitUnpack18MaskConst<>+0x00(SB)/4, $0x3FFFF  // 2^18-1
GLOBL bitUnpack18MaskConst<>(SB), RODATA, $4
#define qConst fieldConsts<>+0x04(SB)

#define bitPackConst17 bitPackConsts17<>(SB)

// bitUnpackSignedTwoPower17AVX2 decodes a packed 18-bit byte stream into a polynomial.
//
// For each pair of groups (9 bytes each → 4 coefficients each):
//   1. Two overlapping 16-byte loads provide contiguous bytes [0..15] and
//      [2..17] across the two 128-bit lanes.
//   2. VINSERTI128 merges the two XMM loads into one YMM.
//   3. VPSHUFB rearranges each lane's bytes into 4 overlapping 32-bit dwords so
//      each dword spans the bytes covering one 18-bit coefficient.
//   4. VPSRLVD [0,2,4,6] aligns each coefficient at bits [17:0].
//   5. VPAND 0x3FFFF masks to 18-bit unsigned value.
//   6. fieldSub(2^17, v) = (8511489 - v) mod q converts to signed coefficient.
TEXT ·bitUnpackSignedTwoPower17AVX2(SB), NOSPLIT, $0-16
	MOVQ b+0(FP), SI
	MOVQ f+8(FP), DI
	MOVL $32, CX

	VPBROADCASTD bitPackConst17, Y8              // Y8 = 8511489 (2^17 + q)
	VPBROADCASTD qConst, Y9                      // Y9 = q
	VMOVDQU bitUnpack18ShufMask<>(SB), Y10       // VPSHUFB mask
	VMOVDQU bitUnpack18ShiftVec<>(SB), Y11       // VPSRLVD shifts [0,2,4,6,...]
	VPBROADCASTD bitUnpack18MaskConst<>(SB), Y12 // 0x3FFFF

LUnpack17:
	// Lower lane: input bytes [0..15]. Upper lane: overlapping bytes [2..17].
	VMOVDQU 0(SI), X0
	VMOVDQU 2(SI), X1

	VINSERTI128 $1, X1, Y0, Y0     // Y0[127:0]=X0, Y0[255:128]=X1

	VPSHUFB Y10, Y0, Y0            // per-lane byte rearrangement
	VPSRLVD Y11, Y0, Y0            // shift right [0,2,4,6]
	VPAND Y12, Y0, Y0              // mask to 18 bits

	// fieldSub(2^17, v) = (8511489 - v) mod q
	VPSUBD Y0, Y8, Y1
	VPCMPGTD Y1, Y9, Y2
	VPANDN Y9, Y2, Y2
	VPSUBD Y2, Y1, Y1

	VMOVDQU Y1, (DI)

	ADDQ $18, SI
	ADDQ $32, DI
	DECL CX
	JNZ LUnpack17

	VZEROUPPER
	RET
