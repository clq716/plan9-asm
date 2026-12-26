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

DATA bitPackConsts19<>+0x00(SB)/4, $8904705  // r19 + q = 524288 + 8380417
GLOBL bitPackConsts19<>(SB), RODATA, $4

// bitUnpack20ShufMask — VPSHUFB control for 20-bit extraction.
// With overlapping 16-byte loads, lane 0 holds input bytes [0..15] and lane 1
// holds input bytes [4..19]. The shuffle maps each lane to 4 overlapping dwords:
//   lane 0: [0,1,2,3], [2,3,4,5], [5,6,7,8], [7,8,9,0x80]
//   lane 1: [6,7,8,9], [8,9,10,11], [11,12,13,14], [13,14,15,0x80]
DATA bitUnpack20ShufMask<>+0x00(SB)/8, $0x0504030203020100
DATA bitUnpack20ShufMask<>+0x08(SB)/8, $0x8009080708070605
DATA bitUnpack20ShufMask<>+0x10(SB)/8, $0x0B0A090809080706
DATA bitUnpack20ShufMask<>+0x18(SB)/8, $0x800F0E0D0E0D0C0B
GLOBL bitUnpack20ShufMask<>(SB), RODATA, $32

// bitUnpack20ShiftVec — VPSRLVD per-dword shift amounts for 20-bit extraction.
// Alternating [0,4,0,4]: dword0>>0, dword1>>4, dword2>>0, dword3>>4.
DATA bitUnpack20ShiftVec<>+0x00(SB)/8, $0x0000000400000000
DATA bitUnpack20ShiftVec<>+0x08(SB)/8, $0x0000000400000000
DATA bitUnpack20ShiftVec<>+0x10(SB)/8, $0x0000000400000000
DATA bitUnpack20ShiftVec<>+0x18(SB)/8, $0x0000000400000000
GLOBL bitUnpack20ShiftVec<>(SB), RODATA, $32

DATA bitUnpack20MaskConst<>+0x00(SB)/4, $0xFFFFF   // 2^20-1
GLOBL bitUnpack20MaskConst<>(SB), RODATA, $4
#define qConst fieldConsts<>+0x04(SB)
#define bitPackConst19 bitPackConsts19<>(SB)

// bitUnpackSignedTwoPower19AVX2 decodes a packed 20-bit byte stream into a polynomial.
//
// Same strategy as bitUnpackSignedTwoPower17AVX2 but for 10 bytes per group.
//   Two overlapping 16-byte loads provide contiguous bytes [0..15] and [4..19]
//   across the two 128-bit lanes, avoiding the scalar byte stitching used before.
//   VPSHUFB then selects the overlapping byte windows needed for the 4 decoded
//   coefficients in each lane.
//   VPSRLVD shifts [0,4,0,4] align each 20-bit coefficient to bits [19:0].
TEXT ·bitUnpackSignedTwoPower19AVX2(SB), NOSPLIT, $0-16
	MOVQ b+0(FP), SI
	MOVQ f+8(FP), DI
	MOVL $32, CX

	VPBROADCASTD bitPackConst19, Y8              // Y8 = 8904705 (2^19 + q)
	VPBROADCASTD qConst, Y9                      // Y9 = q
	VMOVDQU bitUnpack20ShufMask<>(SB), Y10       // VPSHUFB mask
	VMOVDQU bitUnpack20ShiftVec<>(SB), Y11       // VPSRLVD shifts [0,4,0,4,...]
	VPBROADCASTD bitUnpack20MaskConst<>(SB), Y12 // 0xFFFFF

LUnpack19:
	// Lower lane: input bytes [0..15]. Upper lane: overlapping bytes [4..19].
	VMOVDQU 0(SI), X0
	VMOVDQU 4(SI), X1

	VINSERTI128 $1, X1, Y0, Y0     // Y0[127:0]=X0, Y0[255:128]=X1

	VPSHUFB Y10, Y0, Y0            // per-lane byte rearrangement
	VPSRLVD Y11, Y0, Y0            // shift right [0,4,0,4]
	VPAND Y12, Y0, Y0              // mask to 20 bits

	// fieldSub(2^19, v) = (8904705 - v) mod q
	VPSUBD Y0, Y8, Y1
	VPCMPGTD Y1, Y9, Y2
	VPANDN Y9, Y2, Y2
	VPSUBD Y2, Y1, Y1

	VMOVDQU Y1, (DI)

	ADDQ $20, SI
	ADDQ $32, DI
	DECL CX
	JNZ LUnpack19

	VZEROUPPER
	RET
