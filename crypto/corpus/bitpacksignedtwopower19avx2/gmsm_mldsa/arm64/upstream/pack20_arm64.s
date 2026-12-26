// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Benchmark baseline: bitPackSignedTwoPower19NEON from mldsa/field_arm64.s of emmansun/gmsm, exported
// and without the other functions. Not used by the port.

#include "textflag.h"

// bitPackSignedTwoPower19NEON encodes 256 coefficients into 640 bytes using
// 20 bits per coefficient (FIPS 204 BitPack with gamma1 = 2^19).
//
// v = fieldSub(2^19, c) = (2^19 + q - c) mod q  ∈ [0, 2^20-1]
// 4 values → 10 bytes:  x = v0 | v1<<20 | v2<<40 | v3<<60
//   bytes 0..7 = x[63:0],  bytes 8..9 = v3 >> 4
//
// WORD encodings:
//   SSHR V4.4S, V3.4S, #31 = 0x4F210464   (group 0)
//   SSHR V7.4S, V6.4S, #31 = 0x4F2104C7   (group 1)
//
// Pinned: V8.S4 = 8904705 (2^19+q),  V9.S4 = 8380417 (q)
//
// func bitPackSignedTwoPower19NEON(dst *byte, f *fieldElement)
TEXT ·BitPackSignedTwoPower19NEON(SB), NOSPLIT, $0-16
	MOVD dst+0(FP), R0
	MOVD f+8(FP), R1
	MOVD $32, R2

	MOVD $8904705, R5
	VDUP R5, V8.S4
	MOVD $8380417, R5
	VDUP R5, V9.S4

bpack19_loop:
	VLD1.P (32)(R1), [V0.S4, V1.S4]

	// Group 0: fieldSub(2^19, V0) → V2.S4
	VSUB V0.S4, V8.S4, V2.S4
	VSUB V9.S4, V2.S4, V3.S4
	WORD $0x4F210464                   // SSHR V4.4S, V3.4S, #31
	VAND V9.B16, V4.B16, V4.B16
	VADD V3.S4, V4.S4, V2.S4

	// Group 1: fieldSub(2^19, V1) → V5.S4
	VSUB V1.S4, V8.S4, V5.S4
	VSUB V9.S4, V5.S4, V6.S4
	WORD $0x4F2104C7                   // SSHR V7.4S, V6.4S, #31
	VAND V9.B16, V7.B16, V7.B16
	VADD V6.S4, V7.S4, V5.S4

	// Pack V2[0..3] → 10 bytes
	VMOV V2.S[0], R10
	VMOV V2.S[1], R11
	VMOV V2.S[2], R12
	VMOV V2.S[3], R13
	ORR  R11<<20, R10, R10
	ORR  R12<<40, R10, R10
	ORR  R13<<60, R10, R10
	MOVD R10, (R0)
	LSR  $4, R13, R22
	MOVH R22, 8(R0)

	// Pack V5[0..3] → 10 bytes at offset 10
	VMOV V5.S[0], R10
	VMOV V5.S[1], R11
	VMOV V5.S[2], R12
	VMOV V5.S[3], R13
	ORR  R11<<20, R10, R10
	ORR  R12<<40, R10, R10
	ORR  R13<<60, R10, R10
	MOVD R10, 10(R0)
	LSR  $4, R13, R22
	MOVH R22, 18(R0)

	ADD  $20, R0
	SUBS $1, R2, R2
	BNE  bpack19_loop
	RET
