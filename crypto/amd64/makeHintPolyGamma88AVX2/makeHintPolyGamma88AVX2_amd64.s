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
#define plus127Const fieldConsts<>+0x0c(SB)
#define decomposeMul11275Const fieldConsts<>+0x1c(SB)
#define decomposeConst43Const fieldConsts<>+0x20(SB)
#define oneConst fieldConsts<>+0x24(SB)

#define Q Y15

// makeHintPolyGamma88AVX2 computes MakeHint for all 256 coefficients of a polynomial
// using gamma2 = (q-1)/88. For each coefficient:
//   rPlusZ = fieldSub(w, cs2)
//   r      = fieldAdd(rPlusZ, ct0)
//   hint   = (HighBitsGamma88(rPlusZ) != HighBitsGamma88(r)) ? 1 : 0
//
// Register map:
//   AX=ct0, BX=cs2, CX=w, DX=hint
//   Y15(Q)=q, Y9=127, Y10=11275, Y11=2^23, Y12=43, Y7=1, Y0=scratch
TEXT ·makeHintPolyGamma88AVX2(SB), NOSPLIT, $0-32
	MOVQ ct0+0(FP), AX
	MOVQ cs2+8(FP), BX
	MOVQ w+16(FP), CX
	MOVQ hint+24(FP), DX
	MOVL $32, SI

	VPBROADCASTD qConst, Q                  // Y15 = q
	VPBROADCASTD plus127Const, Y9           // Y9 = 127
	VPBROADCASTD decomposeMul11275Const, Y10 // Y10 = 11275
	VPBROADCASTD oneConst, Y11
	VPSLLD $23, Y11, Y11                    // Y11 = 2^23
	VPBROADCASTD decomposeConst43Const, Y12  // Y12 = 43
	VPBROADCASTD oneConst, Y7               // Y7 = 1 (for hint masking)

makeHintGamma88Loop:
	VMOVDQU (AX), Y1                        // ct0[0..7]
	VMOVDQU (BX), Y2                        // cs2[0..7]
	VMOVDQU (CX), Y3                        // w[0..7]

	// rPlusZ = fieldSub(w, cs2)
	VPADDD Q, Y3, Y4
	VPSUBD Y2, Y4, Y4
	VPCMPGTD Y4, Q, Y5
	VPANDN Q, Y5, Y5
	VPSUBD Y5, Y4, Y4                       // Y4 = rPlusZ in [0, q-1]

	// r = fieldAdd(rPlusZ, ct0)
	VPADDD Y1, Y4, Y6
	VPCMPGTD Y6, Q, Y5
	VPANDN Q, Y5, Y5
	VPSUBD Y5, Y6, Y6                       // Y6 = r in [0, q-1]

	// HighBitsGamma88(rPlusZ): r1 = ((rPlusZ+127)>>7 * 11275 + 2^23) >> 24
	//   then clamp: r1 ^= ((43-r1)>>31) & r1
	VPADDD Y9, Y4, Y13
	VPSRLD $7, Y13, Y13
	VPMULLD Y10, Y13, Y13
	VPADDD Y11, Y13, Y13
	VPSRAD $24, Y13, Y13                    // Y13 = raw r1
	VPSUBD Y13, Y12, Y0                     // Y0 = 43 - r1
	VPSRAD $31, Y0, Y0                      // Y0 = sign mask (0xFF if r1==44, else 0)
	VPAND Y13, Y0, Y0
	VPXOR Y0, Y13, Y13                      // Y13 = HighBits(rPlusZ) clamped

	// HighBitsGamma88(r): same computation
	VPADDD Y9, Y6, Y14
	VPSRLD $7, Y14, Y14
	VPMULLD Y10, Y14, Y14
	VPADDD Y11, Y14, Y14
	VPSRAD $24, Y14, Y14                    // Y14 = raw r1
	VPSUBD Y14, Y12, Y0                     // Y0 = 43 - r1
	VPSRAD $31, Y0, Y0
	VPAND Y14, Y0, Y0
	VPXOR Y0, Y14, Y14                      // Y14 = HighBits(r) clamped

	// hint = (Y13 != Y14) ? 1 : 0
	VPCMPEQD Y14, Y13, Y5
	VPANDN Y7, Y5, Y5                       // Y5 = 1 where different, 0 where same

	VMOVDQU Y5, (DX)

	ADDQ $32, AX
	ADDQ $32, BX
	ADDQ $32, CX
	ADDQ $32, DX
	DECL SI
	JNZ makeHintGamma88Loop

	VZEROUPPER
	RET
