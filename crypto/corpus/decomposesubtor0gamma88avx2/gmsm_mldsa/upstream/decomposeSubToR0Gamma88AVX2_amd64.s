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
#define qConst fieldConsts<>+0x04(SB)
#define qMinus1Div2Const fieldConsts<>+0x08(SB)
#define plus127Const fieldConsts<>+0x0c(SB)
#define decomposeMul11275Const fieldConsts<>+0x1c(SB)
#define decomposeConst43Const fieldConsts<>+0x20(SB)
#define oneConst fieldConsts<>+0x24(SB)
#define decompose2Gamma88Const fieldConsts<>+0x28(SB)

#define Q Y15

TEXT ·decomposeSubToR0Gamma88AVX2(SB), NOSPLIT, $0-24
	MOVQ w+0(FP), AX
	MOVQ cs2+8(FP), BX
	MOVQ out+16(FP), CX
	MOVL $32, DX

	VPBROADCASTD qConst, Q
	VPBROADCASTD qMinus1Div2Const, Y8
	VPBROADCASTD plus127Const, Y9
	VPBROADCASTD decomposeMul11275Const, Y10
	VPBROADCASTD oneConst, Y11
	VPSLLD $23, Y11, Y11
	VPBROADCASTD decomposeConst43Const, Y12
	VPBROADCASTD decompose2Gamma88Const, Y13

decompose88Loop:
	// x = fieldSub(w, cs2)
	VMOVDQU (AX), Y0
	VMOVDQU (BX), Y1
	VPADDD Q, Y0, Y2
	VPSUBD Y1, Y2, Y2
	VPCMPGTD Y2, Q, Y3
	VPANDN Q, Y3, Y3
	VPSUBD Y3, Y2, Y2

	// r1 = (((x + 127) >> 7) * 11275 + 2^23) >> 24
	VPADDD Y9, Y2, Y4
	VPSRLD $7, Y4, Y4
	VPMULLD Y10, Y4, Y5
	VPADDD Y11, Y5, Y5
	VPSRAD $24, Y5, Y5

	// r1 ^= ((43 - r1) >> 31) & r1
	VPSUBD Y5, Y12, Y6
	VPSRAD $31, Y6, Y6
	VPAND Y5, Y6, Y6
	VPXOR Y6, Y5, Y5

	// r0 = x - r1*(2*gamma2)
	VPMULLD Y13, Y5, Y7
	VPSUBD Y7, Y2, Y7

	// r0 -= ((qMinus1Div2 - r0) >> 31) & q
	VPSUBD Y7, Y8, Y3
	VPSRAD $31, Y3, Y3
	VPAND Q, Y3, Y3
	VPSUBD Y3, Y7, Y7

	VMOVDQU Y7, (CX)

	ADDQ $32, AX
	ADDQ $32, BX
	ADDQ $32, CX
	DECQ DX
	JNZ decompose88Loop

	VZEROUPPER
	RET
