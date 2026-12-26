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
#define decomposeMul1025Const fieldConsts<>+0x10(SB)
#define decomposeMask15Const fieldConsts<>+0x14(SB)
#define oneConst fieldConsts<>+0x24(SB)

#define Q Y15

// makeHintPolyGamma32AVX2 computes MakeHint for all 256 coefficients of a polynomial
// using gamma2 = (q-1)/32. For each coefficient:
//   rPlusZ = fieldSub(w, cs2)  [subtract z from r+z to recover r+z, reduce mod q]
//   r      = fieldAdd(rPlusZ, ct0)
//   hint   = (HighBitsGamma32(rPlusZ) != HighBitsGamma32(r)) ? 1 : 0
//
// Register map:
//   AX=ct0, BX=cs2, CX=w, DX=hint
//   Y15(Q)=q, Y9=127, Y10=1025, Y11=2^21, Y12=15, Y7=1, Y8=zero
TEXT ·makeHintPolyGamma32AVX2(SB), NOSPLIT, $0-32
	MOVQ ct0+0(FP), AX
	MOVQ cs2+8(FP), BX
	MOVQ w+16(FP), CX
	MOVQ hint+24(FP), DX
	MOVL $32, SI

	VPBROADCASTD qConst, Q             // Y15 = q
	VPBROADCASTD plus127Const, Y9      // Y9 = 127
	VPBROADCASTD decomposeMul1025Const, Y10  // Y10 = 1025
	VPBROADCASTD oneConst, Y11
	VPSLLD $21, Y11, Y11               // Y11 = 2^21
	VPBROADCASTD decomposeMask15Const, Y12   // Y12 = 15
	VPBROADCASTD oneConst, Y7          // Y7 = 1 (for hint masking)
	VPXOR Y8, Y8, Y8                   // Y8 = zero

makeHintGamma32Loop:
	VMOVDQU (AX), Y1                   // ct0[0..7]
	VMOVDQU (BX), Y2                   // cs2[0..7]
	VMOVDQU (CX), Y3                   // w[0..7]

	// rPlusZ = fieldSub(w, cs2) = (w + q - cs2) mod q
	VPADDD Q, Y3, Y4
	VPSUBD Y2, Y4, Y4
	VPCMPGTD Y4, Q, Y5                 // Y5 = 0xFFFF where Q > Y4 (i.e. Y4 < q, in range)
	VPANDN Q, Y5, Y5                   // Y5 = q where Y4 >= q, else 0
	VPSUBD Y5, Y4, Y4                  // Y4 = rPlusZ in [0, q-1]

	// r = fieldAdd(rPlusZ, ct0) = (rPlusZ + ct0) mod q
	VPADDD Y1, Y4, Y6
	VPCMPGTD Y6, Q, Y5
	VPANDN Q, Y5, Y5
	VPSUBD Y5, Y6, Y6                  // Y6 = r in [0, q-1]

	// HighBitsGamma32(rPlusZ): r1 = ((rPlusZ+127)>>7 * 1025 + 2^21) >> 22 & 15
	VPADDD Y9, Y4, Y13
	VPSRLD $7, Y13, Y13
	VPMULLD Y10, Y13, Y13
	VPADDD Y11, Y13, Y13
	VPSRAD $22, Y13, Y13
	VPAND Y12, Y13, Y13                // Y13 = HighBits(rPlusZ)

	// HighBitsGamma32(r): r1 = ((r+127)>>7 * 1025 + 2^21) >> 22 & 15
	VPADDD Y9, Y6, Y14
	VPSRLD $7, Y14, Y14
	VPMULLD Y10, Y14, Y14
	VPADDD Y11, Y14, Y14
	VPSRAD $22, Y14, Y14
	VPAND Y12, Y14, Y14                // Y14 = HighBits(r)

	// hint = (Y13 != Y14) ? 1 : 0
	// VPCMPEQD → 0xFF where equal, 0x00 where different
	// VPANDN Y7, Ymask, Ydst → (~Ymask) & Y7 = 1 where different, 0 where same
	VPCMPEQD Y14, Y13, Y5             // Y5 = mask: 0xFF where equal
	VPANDN Y7, Y5, Y5                 // Y5 = 1 where different, 0 where same

	VMOVDQU Y5, (DX)

	ADDQ $32, AX
	ADDQ $32, BX
	ADDQ $32, CX
	ADDQ $32, DX
	DECL SI
	JNZ makeHintGamma32Loop

	VZEROUPPER
	RET
