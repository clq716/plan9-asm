// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Benchmark baseline: useHintPolyGamma32ARM64 from mldsa/field_arm64.s of emmansun/gmsm, exported
// and without the other functions. Not used by the port.

#include "textflag.h"

// useHintPolyGamma32ARM64 applies useHint coefficient-wise with gamma2QMinus1Div32.
//
// Security note:
// This routine is used in verification where h is public input from the signature.
// The logic is data-dependent on h and r0 sign to implement UseHint semantics.
// Do not copy this style into secret-dependent signing code paths.
//
// Per lane algorithm:
//   1) Recover r1 from r using gamma32 decomposition constants.
//   2) If hint h == 0: output r1.
//   3) Else compute r0 = decompose(r).r0 and its sign/zero masks.
//   4) Apply UseHint rule:
//        r0 > 0  -> r1 = (r1 + 1) mod 16
//        r0 <= 0 -> r1 = (r1 - 1) mod 16
TEXT ·UseHintPolyGamma32ARM64(SB), NOSPLIT, $0-24
	MOVD h+0(FP), R0
	MOVD r+8(FP), R1
	MOVD out+16(FP), R2
	MOVD $64, R3

	MOVD $8380417, R8
	VDUP R8, V31.S4
	MOVD $127, R8
	VDUP R8, V30.S4
	MOVD $524800, R8                  // SQRDMULH constant: 1025*2^9
	VDUP R8, V29.S4
	MOVD $523776, R8
	VDUP R8, V27.S4
	MOVD $4190208, R8
	VDUP R8, V26.S4
	MOVD $15, R8
	VDUP R8, V25.S4
	MOVD $1, R8
	VDUP R8, V22.S4
	VEOR V23.B16, V23.B16, V23.B16

use_hint_poly_gamma32_loop:
	VLD1.P (16)(R0), [V0.S4]
	VLD1.P (16)(R1), [V1.S4]

	// Recompute r1 from r with gamma32 constants.
	VADD V30.S4, V1.S4, V3.S4
	VUSHR $7, V3.S4, V3.S4
	WORD $0x6ebdb464                  // SQRDMULH V4.S4, V3.S4, V29.S4 (round(t'*1025/2^22))
	VAND V25.B16, V4.B16, V4.B16

	// Fast path: if this 4-lane h block is all zero, output r1 directly.
	// This branch is safe here because h is public in verification.
	VMOV V0.D[0], R12
	VMOV V0.D[1], R13
	ORR R13, R12, R12
	CBNZ R12, use_hint_poly_gamma32_nonzero
	VST1.P [V4.S4], (16)(R2)
	SUBS $1, R3, R3
	BNE use_hint_poly_gamma32_loop
	RET

use_hint_poly_gamma32_nonzero:
	// Non-zero hint path: compute r0 and choose +/-1 adjustment by sign(r0).

	WORD $0x4ebb9c85                  // MUL   V5.S4, V4.S4, V27.S4
	VSUB V5.S4, V1.S4, V5.S4
	VSUB V5.S4, V26.S4, V20.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VAND V31.B16, V24.B16, V24.B16
	VSUB V24.S4, V5.S4, V5.S4

	VCMEQ V23.S4, V5.S4, V6.S4
	VMOV V5.B16, V20.B16
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16

	VADD V22.S4, V4.S4, V7.S4
	VAND V25.B16, V7.B16, V7.B16
	VSUB V22.S4, V4.S4, V8.S4
	VAND V25.B16, V8.B16, V8.B16
	VBIT V6.B16, V8.B16, V7.B16

	VSUB V0.S4, V23.S4, V9.S4
	VBIT V9.B16, V7.B16, V4.B16

	VST1.P [V4.S4], (16)(R2)
	SUBS $1, R3, R3
	BNE use_hint_poly_gamma32_loop
	RET
