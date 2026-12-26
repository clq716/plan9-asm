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

TEXT ·useHintPolyGamma88AVX2(SB), NOSPLIT, $0-24
	MOVQ h+0(FP), AX
	MOVQ r+8(FP), BX
	MOVQ out+16(FP), CX
	MOVL $32, DX

	VPBROADCASTD qConst, Q
	VPBROADCASTD plus127Const, Y8
	VPBROADCASTD decomposeMul11275Const, Y9
	VPBROADCASTD decomposeConst43Const, Y11
	VPBROADCASTD decompose2Gamma88Const, Y12
	VPBROADCASTD qMinus1Div2Const, Y13
	VPBROADCASTD oneConst, Y14
	VPSLLD $23, Y14, Y10

	VPXOR Y0, Y0, Y0

useHint88Loop:
	VMOVDQU (BX), Y1 // r
	VMOVDQU (AX), Y2 // h

	// r1 = (((r + 127) >> 7) * 11275 + 2^23) >> 24
	VPADDD Y8, Y1, Y3
	VPSRLD $7, Y3, Y3
	VPMULLD Y9, Y3, Y4
	VPADDD Y10, Y4, Y4
	VPSRAD $24, Y4, Y4 // r1

	// Clamp r1 from 44 to 0: r1 ^= ((43 - r1) >> 31) & r1
	VPSUBD Y4, Y11, Y3  // 43 - r1; negative iff r1 > 43
	VPSRAD $31, Y3, Y3  // sign mask: 0xffffffff if r1==44, else 0
	VPAND Y4, Y3, Y3    // mask & r1
	VPXOR Y3, Y4, Y4    // r1 ^= mask&r1  (sets r1=0 when r1==44)

	// r0 = r - r1*(2*gamma2); r0 -= ((qMinus1Div2-r0)>>31)&q
	VPMULLD Y12, Y4, Y5
	VPSUBD Y5, Y1, Y6
	VPSUBD Y6, Y13, Y7
	VPSRAD $31, Y7, Y7
	VPAND Q, Y7, Y7
	VPSUBD Y7, Y6, Y6 // r0

	// posMask = (r0 > 0)
	VPCMPGTD Y0, Y6, Y7

	// deltaBase = (r0 > 0) ? 1 : 43
	VPAND Y7, Y14, Y1
	VPANDN Y11, Y7, Y3
	VPOR Y3, Y1, Y1

	// hMask = -h for h in {0,1}; delta = h ? deltaBase : 0
	VPSUBD Y2, Y0, Y3
	VPAND Y3, Y1, Y1

	// out = r1 + delta; if out > 43, subtract 44
	VPADDD Y1, Y4, Y1
	VPCMPGTD Y11, Y1, Y3
	VPADDD Y14, Y11, Y5
	VPAND Y3, Y5, Y5
	VPSUBD Y5, Y1, Y1

	VMOVDQU Y1, (CX)

	ADDQ $32, AX
	ADDQ $32, BX
	ADDQ $32, CX
	DECQ DX
	JNZ useHint88Loop

	VZEROUPPER
	RET
