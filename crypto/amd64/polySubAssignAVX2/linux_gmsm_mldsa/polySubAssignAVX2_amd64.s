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

#define Q Y15

TEXT ·polySubAssignAVX2(SB), NOSPLIT, $0-16
	MOVQ dst+0(FP), AX
	MOVQ src+8(FP), BX
	MOVL $32, CX

	VPBROADCASTD qConst, Q

polySubAssignLoop:
	VMOVDQU (AX), Y0
	VMOVDQU (BX), Y1
	VPADDD Q, Y0, Y2
	VPSUBD Y1, Y2, Y2

	VPCMPGTD Y2, Q, Y3
	VPANDN Q, Y3, Y3
	VPSUBD Y3, Y2, Y2

	VMOVDQU Y2, (AX)

	ADDQ $32, AX
	ADDQ $32, BX
	DECQ CX
	JNZ polySubAssignLoop

	VZEROUPPER
	RET
