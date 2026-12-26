// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.
//
// mlkem/field_arm64.s of github.com/emmansun/gmsm, decodeAndDecompressU10NEON

#include "textflag.h"

TEXT ·DecodeAndDecompressU10NEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD c_base+24(FP), R2

	CBZ R1, decode_u10_neon_done

	MOVD $3329, R3
	VDUP R3, V1.H8
	MOVD $1, R3
	VDUP R3, V26.S4

decode_u10_neon_ring_loop:
	// One ring has 256 coefficients -> 16 iterations of 2 x 8 coefficients.
	MOVD $16, R5

decode_u10_neon_block_loop:
	// First 10-byte block: load packed 80 bits as low 64 bits in R6 and high 16 bits in R7.
	MOVD (R2), R6
	MOVHU 8(R2), R7

	// Extract c0..c5 from R6.
	AND $0x3FF, R6, R10

	UBFX $10, R6, $10, R11
	UBFX $20, R6, $10, R12
	UBFX $30, R6, $10, R13
	UBFX $40, R6, $10, R14
	UBFX $50, R6, $10, R15

	// c6 crosses the 64-bit boundary:
	//   low 4 bits from R6[63:60], high 6 bits from R7[5:0].
	EXTR $60, R6, R7, R16
	AND $0x3FF, R16, R16

	// c7 comes from R7[15:6].
	UBFX $6, R7, $10, R17

	// Pack c0..c3 and c4..c7 into two 64-bit words.
	ORR R11<<16, R10, R10
	ORR R12<<32, R10, R10
	ORR R13<<48, R10, R10
	VMOV R10, V0.D[0]

	ORR R15<<16, R14, R14
	ORR R16<<32, R14, R14
	ORR R17<<48, R14, R14
	VMOV R14, V0.D[1]

	// Vectorized Decompress_10 on 8 lanes.
	WORD $0x2E61C016 // UMULL  V22.S4, V0.H4, V1.H4
	WORD $0x6E61C017 // UMULL2 V23.S4, V0.H8, V1.H8

	VUSHR $9, V22.S4, V24.S4
	VUSHR $9, V23.S4, V25.S4
	VAND V26.B16, V24.B16, V24.B16
	VAND V26.B16, V25.B16, V25.B16
	VUSHR $10, V22.S4, V22.S4
	VUSHR $10, V23.S4, V23.S4
	VADD V24.S4, V22.S4, V22.S4
	VADD V25.S4, V23.S4, V23.S4
	VSHL $16, V22.S4, V22.S4
	VSHL $16, V23.S4, V23.S4
	WORD $0x0F1086D4 // SHRN  V20.H4, V22.S4, #16
	WORD $0x4F1086F4 // SHRN2 V20.H8, V23.S4, #16

	// Second 10-byte block.
	MOVD 10(R2), R6
	MOVHU 18(R2), R7

	AND $0x3FF, R6, R10
	UBFX $10, R6, $10, R11
	UBFX $20, R6, $10, R12
	UBFX $30, R6, $10, R13
	UBFX $40, R6, $10, R14
	UBFX $50, R6, $10, R15
	EXTR $60, R6, R7, R16
	AND $0x3FF, R16, R16
	UBFX $6, R7, $10, R17

	ORR R11<<16, R10, R10
	ORR R12<<32, R10, R10
	ORR R13<<48, R10, R10
	VMOV R10, V0.D[0]

	ORR R15<<16, R14, R14
	ORR R16<<32, R14, R14
	ORR R17<<48, R14, R14
	VMOV R14, V0.D[1]

	WORD $0x2E61C016 // UMULL  V22.S4, V0.H4, V1.H4
	WORD $0x6E61C017 // UMULL2 V23.S4, V0.H8, V1.H8

	VUSHR $9, V22.S4, V24.S4
	VUSHR $9, V23.S4, V25.S4
	VAND V26.B16, V24.B16, V24.B16
	VAND V26.B16, V25.B16, V25.B16
	VUSHR $10, V22.S4, V22.S4
	VUSHR $10, V23.S4, V23.S4
	VADD V24.S4, V22.S4, V22.S4
	VADD V25.S4, V23.S4, V23.S4
	VSHL $16, V22.S4, V22.S4
	VSHL $16, V23.S4, V23.S4
	WORD $0x0F1086D5 // SHRN  V21.H4, V22.S4, #16
	WORD $0x4F1086F5 // SHRN2 V21.H8, V23.S4, #16

	VST1.P [V20.H8, V21.H8], 32(R0)
	ADD $20, R2, R2
	SUB $1, R5, R5
	CBNZ R5, decode_u10_neon_block_loop

	SUB $1, R1, R1
	CBNZ R1, decode_u10_neon_ring_loop

decode_u10_neon_done:
	RET
