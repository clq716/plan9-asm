// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.
//
// mlkem/field_arm64.s of github.com/emmansun/gmsm, ringCompressAndEncode4NEON

#include "textflag.h"

TEXT ·RingCompressAndEncode4NEON(SB), NOSPLIT, $0-32
	MOVD out_base+0(FP), R0
	MOVD f+24(FP), R1

	// Setup constants for compress core.
	MOVD $20159, R2
	VDUP R2, V1.H8
	MOVD $32, R2
	VDUP R2, V23.S4
	MOVD $0x0f, R2
	VDUP R2, V24.S4

	MOVD $32, R2

compress_encode4_neon_vec_loop:
	VLD1.P 16(R1), [V0.H8]

	WORD $0x2E61C015 // UMULL V21.S4, V0.H4, V1.H4
	WORD $0x6E61C016 // UMULL2 V22.S4, V0.H8, V1.H8

	VUSHR $16, V21.S4, V21.S4
	VUSHR $16, V22.S4, V22.S4
	VADD V23.S4, V21.S4, V21.S4
	VADD V23.S4, V22.S4, V22.S4
	VUSHR $6, V21.S4, V21.S4
	VUSHR $6, V22.S4, V22.S4
	VAND V24.B16, V21.B16, V21.B16
	VAND V24.B16, V22.B16, V22.B16

	VSHL $16, V21.S4, V21.S4
	VSHL $16, V22.S4, V22.S4
	WORD $0x0F1086B5 // SHRN  V21.H4, V21.S4, #16
	WORD $0x4F1086D5 // SHRN2 V21.H8, V22.S4, #16

	// Pair odd/even lanes into packed bytes in H lanes.
	VUZP1 V21.H8, V21.H8, V25.H8
	VUZP2 V21.H8, V21.H8, V26.H8
	VSHL $4, V26.H8, V26.H8
	VORR V26.B16, V25.B16, V25.B16

	// Extract packed bytes from low bytes of H lanes and store 4-byte word.
	VMOV V25.D[0], R11
	UBFX $0, R11, $8, R12
	UBFX $16, R11, $8, R13
	UBFX $32, R11, $8, R14
	UBFX $48, R11, $8, R15
	ORR R13<<8, R12, R12
	ORR R15<<8, R14, R14
	ORR R14<<16, R12, R12
	MOVW R12, (R0)
	ADD $4, R0

	SUB $1, R2, R2
	CBNZ R2, compress_encode4_neon_vec_loop

	RET
