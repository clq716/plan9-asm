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

DATA simpleBitPack6ShuffleIdx<>+0x00(SB)/8, $0x0908060504020100
DATA simpleBitPack6ShuffleIdx<>+0x08(SB)/8, $0x808080800E0D0C0A
DATA simpleBitPack6ShuffleIdx<>+0x10(SB)/8, $0x0908060504020100
DATA simpleBitPack6ShuffleIdx<>+0x18(SB)/8, $0x808080800E0D0C0A
GLOBL simpleBitPack6ShuffleIdx<>(SB), RODATA, $32

DATA simpleBitPack6MaddubswWord<>+0x00(SB)/2, $0x4001
GLOBL simpleBitPack6MaddubswWord<>(SB), RODATA, $2

DATA simpleBitPack6MaddwdDword<>+0x00(SB)/4, $0x10000001
GLOBL simpleBitPack6MaddwdDword<>(SB), RODATA, $4
#define plus127Const fieldConsts<>+0x0c(SB)
#define decomposeMul11275Const fieldConsts<>+0x1c(SB)
#define decomposeConst43Const fieldConsts<>+0x20(SB)
#define oneConst fieldConsts<>+0x24(SB)

// simpleBitPack6BitsHighBitsGamma88AVX2 computes HighBits(., gamma2=(q-1)/88)
// and immediately packs the resulting 6-bit values.
//
// Per coefficient, this is the vector form of compressHighBits for gamma88:
//   r1 = (((r + 127) >> 7) * 11275 + 2^23) >> 24
//   if r1 == 44 { r1 = 0 }
// which is implemented as the branch-free correction used by compressHighBits.
// The final 6-bit packing reuses the same vectorized 24-bit grouping pipeline as
// simpleBitPack6BitsAVX2.
TEXT ·simpleBitPack6BitsHighBitsGamma88AVX2(SB), NOSPLIT, $32-16
	MOVQ dst+0(FP), AX
	MOVQ f+8(FP), BX
	MOVL $8, DX

	VPBROADCASTD plus127Const, Y8
	VPBROADCASTD decomposeMul11275Const, Y9
	VPBROADCASTD oneConst, Y10
	VPSLLD $23, Y10, Y10
	VPBROADCASTD decomposeConst43Const, Y11
	VMOVDQU simpleBitPack4WordsPermdIdx<>(SB), Y12
	VPBROADCASTW simpleBitPack6MaddubswWord<>(SB), Y5
	VPBROADCASTD simpleBitPack6MaddwdDword<>(SB), Y6
	VMOVDQU simpleBitPack6ShuffleIdx<>(SB), Y7

simpleBitPack6HighBitsLoop:
	VMOVDQU (BX), Y0
	VMOVDQU 32(BX), Y1
	VMOVDQU 64(BX), Y2
	VMOVDQU 96(BX), Y3

	VPADDD Y8, Y0, Y0
	VPADDD Y8, Y1, Y1
	VPADDD Y8, Y2, Y2
	VPADDD Y8, Y3, Y3
	VPSRLD $7, Y0, Y0
	VPSRLD $7, Y1, Y1
	VPSRLD $7, Y2, Y2
	VPSRLD $7, Y3, Y3
	VPMULLD Y9, Y0, Y0
	VPMULLD Y9, Y1, Y1
	VPMULLD Y9, Y2, Y2
	VPMULLD Y9, Y3, Y3
	VPADDD Y10, Y0, Y0
	VPADDD Y10, Y1, Y1
	VPADDD Y10, Y2, Y2
	VPADDD Y10, Y3, Y3
	VPSRAD $24, Y0, Y0
	VPSRAD $24, Y1, Y1
	VPSRAD $24, Y2, Y2
	VPSRAD $24, Y3, Y3

	VPSUBD Y0, Y11, Y14
	VPSUBD Y1, Y11, Y15
	VPSRAD $31, Y14, Y14
	VPSRAD $31, Y15, Y15
	VPAND Y0, Y14, Y14
	VPAND Y1, Y15, Y15
	VPXOR Y14, Y0, Y0
	VPXOR Y15, Y1, Y1

	VPSUBD Y2, Y11, Y14
	VPSUBD Y3, Y11, Y15
	VPSRAD $31, Y14, Y14
	VPSRAD $31, Y15, Y15
	VPAND Y2, Y14, Y14
	VPAND Y3, Y15, Y15
	VPXOR Y14, Y2, Y2
	VPXOR Y15, Y3, Y3

	VPACKUSDW Y1, Y0, Y0
	VPACKUSDW Y3, Y2, Y2
	VPERMD Y0, Y12, Y0
	VPERMD Y2, Y12, Y2
	VPACKUSWB Y2, Y0, Y0
	VPERMD Y0, Y12, Y0

	VPMADDUBSW Y5, Y0, Y1
	VPMADDWD Y6, Y1, Y1
	VPSHUFB Y7, Y1, Y1
	VMOVDQU Y1, 0(SP)
	MOVQ 0(SP), R8
	MOVQ R8, 0(AX)
	MOVL 8(SP), R8
	MOVL R8, 8(AX)
	MOVQ 16(SP), R8
	MOVQ R8, 12(AX)
	MOVL 24(SP), R8
	MOVL R8, 20(AX)
	ADDQ $24, AX

	ADDQ $128, BX
	DECQ DX
	JNZ simpleBitPack6HighBitsLoop

	VZEROUPPER
	RET
