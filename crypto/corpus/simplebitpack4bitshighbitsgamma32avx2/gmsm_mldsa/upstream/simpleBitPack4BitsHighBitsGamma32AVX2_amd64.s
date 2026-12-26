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

DATA simpleBitPack4WordsPermdIdx<>+0x00(SB)/8, $0x0000000100000000
DATA simpleBitPack4WordsPermdIdx<>+0x08(SB)/8, $0x0000000500000004
DATA simpleBitPack4WordsPermdIdx<>+0x10(SB)/8, $0x0000000300000002
DATA simpleBitPack4WordsPermdIdx<>+0x18(SB)/8, $0x0000000700000006
GLOBL simpleBitPack4WordsPermdIdx<>(SB), RODATA, $32

DATA simpleBitPack4BytesPermdIdx<>+0x00(SB)/8, $0x0000000400000000
DATA simpleBitPack4BytesPermdIdx<>+0x08(SB)/8, $0x0000000500000001
DATA simpleBitPack4BytesPermdIdx<>+0x10(SB)/8, $0x0000000600000002
DATA simpleBitPack4BytesPermdIdx<>+0x18(SB)/8, $0x0000000700000003
GLOBL simpleBitPack4BytesPermdIdx<>(SB), RODATA, $32
#define plus127Const fieldConsts<>+0x0c(SB)
#define decomposeMul1025Const fieldConsts<>+0x10(SB)
#define decomposeMask15Const fieldConsts<>+0x14(SB)
#define oneConst fieldConsts<>+0x24(SB)

// simpleBitPack4BitsHighBitsGamma32AVX2 computes HighBits(., gamma2=(q-1)/32)
// and immediately packs the resulting 4-bit values.
//
// Per coefficient, this is the vector form of compressHighBits for gamma32:
//   r1 = (((r + 127) >> 7) * 1025 + 2^21) >> 22
//   r1 &= 15
// followed by the same nibble packing as simpleBitPack4BitsAVX2.
TEXT ·simpleBitPack4BitsHighBitsGamma32AVX2(SB), NOSPLIT, $0-16
	MOVQ dst+0(FP), AX
	MOVQ f+8(FP), BX
	MOVL $4, DX

	VPBROADCASTD plus127Const, Y8
	VPBROADCASTD decomposeMul1025Const, Y9
	VPBROADCASTD oneConst, Y10
	VPSLLD $21, Y10, Y10
	VPBROADCASTD decomposeMask15Const, Y11
	VMOVDQU simpleBitPack4WordsPermdIdx<>(SB), Y12
	VPBROADCASTW oneConst, Y13
	VPSLLW $12, Y13, Y15
	VPADDW Y13, Y15, Y13
	VMOVDQU simpleBitPack4BytesPermdIdx<>(SB), Y14

simpleBitPack4HighBitsLoop:
	VMOVDQU (BX), Y0
	VMOVDQU 32(BX), Y1
	VMOVDQU 64(BX), Y2
	VMOVDQU 96(BX), Y3
	VMOVDQU 128(BX), Y4
	VMOVDQU 160(BX), Y5
	VMOVDQU 192(BX), Y6
	VMOVDQU 224(BX), Y7

	VPADDD Y8, Y0, Y0
	VPADDD Y8, Y1, Y1
	VPADDD Y8, Y2, Y2
	VPADDD Y8, Y3, Y3
	VPADDD Y8, Y4, Y4
	VPADDD Y8, Y5, Y5
	VPADDD Y8, Y6, Y6
	VPADDD Y8, Y7, Y7

	VPSRLD $7, Y0, Y0
	VPSRLD $7, Y1, Y1
	VPSRLD $7, Y2, Y2
	VPSRLD $7, Y3, Y3
	VPSRLD $7, Y4, Y4
	VPSRLD $7, Y5, Y5
	VPSRLD $7, Y6, Y6
	VPSRLD $7, Y7, Y7

	VPMULLD Y9, Y0, Y0
	VPMULLD Y9, Y1, Y1
	VPMULLD Y9, Y2, Y2
	VPMULLD Y9, Y3, Y3
	VPMULLD Y9, Y4, Y4
	VPMULLD Y9, Y5, Y5
	VPMULLD Y9, Y6, Y6
	VPMULLD Y9, Y7, Y7

	VPADDD Y10, Y0, Y0
	VPADDD Y10, Y1, Y1
	VPADDD Y10, Y2, Y2
	VPADDD Y10, Y3, Y3
	VPADDD Y10, Y4, Y4
	VPADDD Y10, Y5, Y5
	VPADDD Y10, Y6, Y6
	VPADDD Y10, Y7, Y7

	VPSRAD $22, Y0, Y0
	VPSRAD $22, Y1, Y1
	VPSRAD $22, Y2, Y2
	VPSRAD $22, Y3, Y3
	VPSRAD $22, Y4, Y4
	VPSRAD $22, Y5, Y5
	VPSRAD $22, Y6, Y6
	VPSRAD $22, Y7, Y7

	VPAND Y11, Y0, Y0
	VPAND Y11, Y1, Y1
	VPAND Y11, Y2, Y2
	VPAND Y11, Y3, Y3
	VPAND Y11, Y4, Y4
	VPAND Y11, Y5, Y5
	VPAND Y11, Y6, Y6
	VPAND Y11, Y7, Y7

	VPACKUSDW Y1, Y0, Y0
	VPACKUSDW Y3, Y2, Y2
	VPACKUSDW Y5, Y4, Y4
	VPACKUSDW Y7, Y6, Y6

	VPERMD Y0, Y12, Y0
	VPERMD Y2, Y12, Y2
	VPERMD Y4, Y12, Y4
	VPERMD Y6, Y12, Y6

	VPACKUSWB Y2, Y0, Y0
	VPACKUSWB Y6, Y4, Y4
	VPMADDUBSW Y13, Y0, Y0
	VPMADDUBSW Y13, Y4, Y4
	VPACKUSWB Y4, Y0, Y0
	VPERMD Y0, Y14, Y0

	VMOVDQU Y0, (AX)

	ADDQ $256, BX
	ADDQ $32, AX
	DECQ DX
	JNZ simpleBitPack4HighBitsLoop

	VZEROUPPER
	RET
