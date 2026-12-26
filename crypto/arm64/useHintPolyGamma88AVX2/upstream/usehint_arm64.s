// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Benchmark baseline: useHintPolyGamma88ARM64 from mldsa/field_arm64.s of emmansun/gmsm, exported
// and without the other functions. Not used by the port.

#include "textflag.h"

// useHintPolyGamma88ARM64 applies useHint coefficient-wise with gamma2QMinus1Div88.
//
// Security note:
// This routine is used in verification where h is public input from the signature.
// The sparse-h fast path below is intentionally data-dependent on h to improve
// throughput for sparse hints. Do not reuse this pattern on secret-dependent paths.
//
// Per lane algorithm:
//   1) Recover r1 from r using gamma88 decomposition constants.
//      Canonicalize r1 so the top bucket maps to 0 (mod 44).
//   2) If hint h == 0: output r1.
//   3) Else compute r0 sign/zero masks and apply UseHint rule:
//        r0 > 0  -> r1 = (r1 + 1) mod 44
//        r0 <= 0 -> r1 = (r1 - 1) mod 44
TEXT ·UseHintPolyGamma88ARM64(SB), NOSPLIT, $0-24
	MOVD h+0(FP), R0
	MOVD r+8(FP), R1
	MOVD out+16(FP), R2
	MOVD $16, R3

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
	MOVD $43, R8
	VDUP R8, V25.S4
	MOVD $44, R8
	VDUP R8, V19.S4
	MOVD $1, R8
	VDUP R8, V22.S4
	VEOR V23.B16, V23.B16, V23.B16

use_hint_poly_gamma88_loop:
	VLD1.P (16)(R0), [V0.S4]
	VLD1.P (16)(R1), [V1.S4]

	// Recompute r1 from r with gamma88 constants.
	VADD V30.S4, V1.S4, V3.S4
	VUSHR $7, V3.S4, V3.S4
	WORD $0x6ebdb464                  // SQRDMULH V4.S4, V3.S4, V29.S4 (round(t'*11275/2^24))

	VCMEQ V19.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V4.B16

	// Fast path: if this 4-lane h block is all zero, output r1 directly.
	// This branch is safe here because h is public in verification.
	VMOV V0.D[0], R12
	VMOV V0.D[1], R13
	ORR R13, R12, R12
	CBNZ R12, use_hint_poly_gamma88_blk0_nonzero
	VST1.P [V4.S4], (16)(R2)
	JMP use_hint_poly_gamma88_blk0_done

use_hint_poly_gamma88_blk0_nonzero:
	// Slow path for non-zero h lanes: apply full UseHint adjustment rules.

	WORD $0x4ebb9c85                  // MUL   V5.S4, V4.S4, V27.S4
	VSUB V5.S4, V1.S4, V20.S4
	VCMEQ V23.S4, V20.S4, V6.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16
	VSUB V20.S4, V26.S4, V20.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16

	VADD V22.S4, V4.S4, V7.S4
	VCMEQ V25.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V7.B16

	VSUB V22.S4, V4.S4, V9.S4
	VCMEQ V23.S4, V4.S4, V10.S4
	VBIT V10.B16, V25.B16, V9.B16

	VBIT V6.B16, V9.B16, V7.B16

	VSUB V0.S4, V23.S4, V11.S4
	VBIT V11.B16, V7.B16, V4.B16

	VST1.P [V4.S4], (16)(R2)

use_hint_poly_gamma88_blk0_done:

	VLD1.P (16)(R0), [V0.S4]
	VLD1.P (16)(R1), [V1.S4]

	VADD V30.S4, V1.S4, V3.S4
	VUSHR $7, V3.S4, V3.S4
	WORD $0x6ebdb464                  // SQRDMULH V4.S4, V3.S4, V29.S4 (round(t'*11275/2^24))

	VCMEQ V19.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V4.B16

	// Fast path: if this 4-lane h block is all zero, output r1 directly.
	VMOV V0.D[0], R12
	VMOV V0.D[1], R13
	ORR R13, R12, R12
	CBNZ R12, use_hint_poly_gamma88_blk1_nonzero
	VST1.P [V4.S4], (16)(R2)
	JMP use_hint_poly_gamma88_blk1_done

use_hint_poly_gamma88_blk1_nonzero:
	// Slow path for non-zero h lanes: apply full UseHint adjustment rules.

	WORD $0x4ebb9c85                  // MUL   V5.S4, V4.S4, V27.S4
	VSUB V5.S4, V1.S4, V20.S4
	VCMEQ V23.S4, V20.S4, V6.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16
	VSUB V20.S4, V26.S4, V20.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16

	VADD V22.S4, V4.S4, V7.S4
	VCMEQ V25.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V7.B16

	VSUB V22.S4, V4.S4, V9.S4
	VCMEQ V23.S4, V4.S4, V10.S4
	VBIT V10.B16, V25.B16, V9.B16

	VBIT V6.B16, V9.B16, V7.B16

	VSUB V0.S4, V23.S4, V11.S4
	VBIT V11.B16, V7.B16, V4.B16

	VST1.P [V4.S4], (16)(R2)

use_hint_poly_gamma88_blk1_done:

	VLD1.P (16)(R0), [V0.S4]
	VLD1.P (16)(R1), [V1.S4]

	VADD V30.S4, V1.S4, V3.S4
	VUSHR $7, V3.S4, V3.S4
	WORD $0x6ebdb464                  // SQRDMULH V4.S4, V3.S4, V29.S4 (round(t'*11275/2^24))

	VCMEQ V19.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V4.B16

	// Fast path: if this 4-lane h block is all zero, output r1 directly.
	VMOV V0.D[0], R12
	VMOV V0.D[1], R13
	ORR R13, R12, R12
	CBNZ R12, use_hint_poly_gamma88_blk2_nonzero
	VST1.P [V4.S4], (16)(R2)
	JMP use_hint_poly_gamma88_blk2_done

use_hint_poly_gamma88_blk2_nonzero:
	// Slow path for non-zero h lanes: apply full UseHint adjustment rules.

	WORD $0x4ebb9c85                  // MUL   V5.S4, V4.S4, V27.S4
	VSUB V5.S4, V1.S4, V20.S4
	VCMEQ V23.S4, V20.S4, V6.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16
	VSUB V20.S4, V26.S4, V20.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16

	VADD V22.S4, V4.S4, V7.S4
	VCMEQ V25.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V7.B16

	VSUB V22.S4, V4.S4, V9.S4
	VCMEQ V23.S4, V4.S4, V10.S4
	VBIT V10.B16, V25.B16, V9.B16

	VBIT V6.B16, V9.B16, V7.B16

	VSUB V0.S4, V23.S4, V11.S4
	VBIT V11.B16, V7.B16, V4.B16

	VST1.P [V4.S4], (16)(R2)

use_hint_poly_gamma88_blk2_done:

	VLD1.P (16)(R0), [V0.S4]
	VLD1.P (16)(R1), [V1.S4]

	VADD V30.S4, V1.S4, V3.S4
	VUSHR $7, V3.S4, V3.S4
	WORD $0x6ebdb464                  // SQRDMULH V4.S4, V3.S4, V29.S4 (round(t'*11275/2^24))

	VCMEQ V19.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V4.B16

	// Fast path: if this 4-lane h block is all zero, output r1 directly.
	VMOV V0.D[0], R12
	VMOV V0.D[1], R13
	ORR R13, R12, R12
	CBNZ R12, use_hint_poly_gamma88_blk3_nonzero
	VST1.P [V4.S4], (16)(R2)
	JMP use_hint_poly_gamma88_blk3_done

use_hint_poly_gamma88_blk3_nonzero:
	// Slow path for non-zero h lanes: apply full UseHint adjustment rules.

	WORD $0x4ebb9c85                  // MUL   V5.S4, V4.S4, V27.S4
	VSUB V5.S4, V1.S4, V20.S4
	VCMEQ V23.S4, V20.S4, V6.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16
	VSUB V20.S4, V26.S4, V20.S4
	WORD $0x4f210698                  // VSSHR V24.S4, V20.S4, #31
	VORR V24.B16, V6.B16, V6.B16

	VADD V22.S4, V4.S4, V7.S4
	VCMEQ V25.S4, V4.S4, V8.S4
	VBIT V8.B16, V23.B16, V7.B16

	VSUB V22.S4, V4.S4, V9.S4
	VCMEQ V23.S4, V4.S4, V10.S4
	VBIT V10.B16, V25.B16, V9.B16

	VBIT V6.B16, V9.B16, V7.B16

	VSUB V0.S4, V23.S4, V11.S4
	VBIT V11.B16, V7.B16, V4.B16

	VST1.P [V4.S4], (16)(R2)

use_hint_poly_gamma88_blk3_done:
	SUBS $1, R3, R3
	BNE use_hint_poly_gamma88_loop
	RET
