// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Benchmark baseline: decomposeSubToR0Gamma88ARM64 from mldsa/field_arm64.s of emmansun/gmsm, exported
// and without the other functions. Not used by the port.

#include "textflag.h"

// decomposeSubToR0Gamma88ARM64 computes decompose(fieldSub(w, cs2), gamma2QMinus1Div88).r0.
//
// Per lane algorithm (all steps are branchless):
//   1) t  = fieldSub(w, cs2)
//        = reduce_once(w + q - cs2)
//   2) r1 = ((((t + 127) >> 7) * 11275) + 2^23) >> 24
//      r1 = r1 mod 44, implemented as: if r1 == 44 then r1 = 0
//      (the assembly uses mask+xor to keep this branchless)
//      Implemented as SQRDMULH(t', 1443200) where t' = (t+127)>>7.
//      Proof: SQRDMULH(t',C) = floor((2*t'*C+2^31)/2^32) = floor((t'*11275+2^23)/2^24)
//      when C = 11275*2^7 = 1443200.  Replaces MUL+VADD(2^23)+VUSHR(24) with one instruction.
//   3) r0 = t - r1*190464
//   4) if r0 > (q-1)/2 then r0 -= q
//
// Constants used here:
//   q=8380417, (q-1)/2=4190208, gamma2QMinus1Div88=190464.
//   V29=1443200 (SQRDMULH constant for r1, = 11275*2^7).
TEXT ·DecomposeSubToR0Gamma88ARM64(SB), NOSPLIT, $0-24
	MOVD w+0(FP), R0
	MOVD cs2+8(FP), R1
	MOVD out+16(FP), R2
	MOVD $64, R3

	MOVD $8380417, R8
	VDUP R8, V31.S4
	MOVD $127, R8
	VDUP R8, V30.S4
	MOVD $1443200, R8                 // SQRDMULH constant: 11275*2^7
	VDUP R8, V29.S4
	MOVD $190464, R8
	VDUP R8, V27.S4
	MOVD $4190208, R8
	VDUP R8, V26.S4
	MOVD $44, R8
	VDUP R8, V25.S4
	VEOR V23.B16, V23.B16, V23.B16    // constant zero vector for VBIT clear path

decompose_sub_to_r0_gamma88_loop:
	VLD1.P (16)(R0), [V0.S4]
	VLD1.P (16)(R1), [V1.S4]

	// t = fieldSub(w, cs2) = reduce_once(w + q - cs2)
	VADD V31.S4, V0.S4, V2.S4
	VSUB V1.S4, V2.S4, V2.S4
	WORD $0x6ebf3c54			      // CMGT.U V20.S4, V2.S4, V31.S4 (V2 >= q ? 0xFFFFFFFF : 0)
	VAND V31.B16, V20.B16, V20.B16 
	VSUB V20.S4, V2.S4, V2.S4	

	// r1 = SQRDMULH((t+127)>>7, 1443200) = ((((t+127)>>7)*11275)+2^23)>>24
	VADD V30.S4, V2.S4, V3.S4
	VUSHR $7, V3.S4, V3.S4
	WORD $0x6ebdb464                  // SQRDMULH V4.S4, V3.S4, V29.S4 (round(t'*11275/2^24))

	// r1 mod 44 in branchless form: if r1 == 44 then r1 = 0
	VCMEQ V25.S4, V4.S4, V20.S4       // V20 = 0xFFFFFFFF where r1==44, else 0
	VBIT V20.B16, V23.B16, V4.B16     // V4 = (0 & mask) | (V4 & ~mask)

	// r0 = t - r1*gamma2QMinus1Div88; then center to [-(q-1)/2, (q-1)/2]
	WORD $0x4ebb9c85                  // MUL   V5.S4, V4.S4, V27.S4
	VSUB V5.S4, V2.S4, V5.S4
	VSUB V5.S4, V26.S4, V20.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VAND V31.B16, V24.B16, V24.B16
	VSUB V24.S4, V5.S4, V5.S4

	VST1.P [V5.S4], (16)(R2)
	SUBS $1, R3, R3
	BNE decompose_sub_to_r0_gamma88_loop
	RET
