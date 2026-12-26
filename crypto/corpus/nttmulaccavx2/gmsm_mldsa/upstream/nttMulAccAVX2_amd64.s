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

#define qNegInvConst fieldConsts<>+0x00(SB)
#define qConst fieldConsts<>+0x04(SB)

#define Q Y15
#define QNegInv Y14

TEXT ·nttMulAccAVX2(SB), NOSPLIT, $0-24
	MOVQ lhs+0(FP), AX
	MOVQ rhs+8(FP), BX
	MOVQ acc+16(FP), CX
	MOVL $32, DX

	VPBROADCASTD qNegInvConst, QNegInv
	VPBROADCASTD qConst, Q

loopAcc:
	VMOVDQU (AX), Y0
	VMOVDQU (BX), Y1

	VPMULUDQ Y1, Y0, Y2 // multiply even indexes of a and b
	VPSRLQ $32, Y0, Y3
	VPSRLQ $32, Y1, Y4
	VPMULUDQ Y4, Y3, Y3 // multiply odd indexes of a and b

	// Montgomery reduction: t1 = a * b * qNegInv mod r
	VPMULUDQ QNegInv, Y2, Y5
	VPMULUDQ QNegInv, Y3, Y6

	VPMULUDQ Q, Y5, Y5
	VPMULUDQ Q, Y6, Y6

	VPADDQ Y2, Y5, Y5
	VPADDQ Y3, Y6, Y6

	VPSRLQ $32, Y5, Y5
	VPBLENDD $0xAA, Y6, Y5, Y7

	// Reduce the Montgomery product before accumulating: the raw high32
	// of (lhs*rhs + q*lm) can reach q + q^2/2^32, so adding the accumulator
	// first would need two conditional subtracts (found by FuzzDiffNTTMulAcc).
	VPCMPGTD Y7, Q, Y2
	VPANDN Q, Y2, Y2
	VPSUBD Y2, Y7, Y7

	// acc += reduced(lhs*rhs)
	VMOVDQU (CX), Y8
	VPADDD Y7, Y8, Y7

	// Final reduction: if out >= q, subtract q
	VPCMPGTD Y7, Q, Y2
	VPANDN Q, Y2, Y2
	VPSUBD Y2, Y7, Y7

	VMOVDQU Y7, (CX)

	ADDQ $32, AX
	ADDQ $32, BX
	ADDQ $32, CX
	DECQ DX
	JNZ loopAcc

	VZEROUPPER
	RET
