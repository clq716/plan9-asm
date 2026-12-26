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

TEXT ·polyInfinityNormAVX2(SB), NOSPLIT, $0-12
	MOVQ a+0(FP), AX
	MOVL $32, CX

	VPXOR Y7, Y7, Y7
	VPBROADCASTD qConst, Y8
	VPBROADCASTD qMinus1Div2Const, Y9

polyInfinityNormLoop:
	VMOVDQU (AX), Y0
	VPSUBD Y0, Y8, Y1  // Q - a[i]
	VPSUBD Y0, Y9, Y2  // (q-1)/2 - a[i]
	VPSRAD $31, Y2, Y2 // sign mask: 0xffffffff if a[i] > (q-1)/2, else 0
	VPXOR Y1, Y0, Y3
	VPAND Y2, Y3, Y3
	VPXOR Y3, Y0, Y3
	VPMAXSD Y3, Y7, Y7

	ADDQ $32, AX
	DECQ CX
	JNZ polyInfinityNormLoop

	VEXTRACTI128 $1, Y7, X0
	VPMAXSD X0, X7, X7
	VPSHUFD $0x4E, X7, X0
	VPMAXSD X0, X7, X7
	VPSHUFD $0xB1, X7, X0
	VPMAXSD X0, X7, X7
	VMOVD X7, AX        // 32-bit lane; store width must match the uint32 result
	MOVL AX, ret+8(FP)

	VZEROUPPER
	RET
