// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Benchmark baseline: simpleBitPack4BitsHighBitsGamma32NEON from mldsa/field_arm64.s of emmansun/gmsm, exported
// and without the other functions. Not used by the port.

#include "textflag.h"

// simpleBitPack4BitsHighBitsGamma32NEON computes HighBits(f, gamma2=(q-1)/32)
// and packs the resulting 4-bit values into 128 bytes.
//
// Per coefficient, HighBitsGamma32 uses:
//   r1 = (((r + 127) >> 7) * 1025 + 2^21) >> 22  &  0xF
//
// Loop is unrolled 2x: 16 coefficients per iteration with 4 independent
// HighBits chains (V0→V4, V1→V5, V2→V6, V3→V7) to maximise ILP and hide
// multi-cycle MUL/SSHR latency on pipelined ARM cores.
// The NEON packing collapses all NEON→GPR crossings to one VMOV.S + MOVW per
// 8-coefficient group.
//
// WORD encodings for all four chains (MUL ×1025, SSHR #22):
//   MUL  V4.4S, V4.4S, V9.4S  = 0x4EA99C84
//   MUL  V5.4S, V5.4S, V9.4S  = 0x4EA99CA5
//   MUL  V6.4S, V6.4S, V9.4S  = 0x4EA99CC6
//   MUL  V7.4S, V7.4S, V9.4S  = 0x4EA99CE7
//   SSHR V4.4S, V4.4S, #22    = 0x4F2A0484
//   SSHR V5.4S, V5.4S, #22    = 0x4F2A04A5
//   SSHR V6.4S, V6.4S, #22    = 0x4F2A04C6
//   SSHR V7.4S, V7.4S, #22    = 0x4F2A04E7
//
// Pinned NEON constants: V8=127, V9=1025, V10=2^21, V11=0xF
//
// func simpleBitPack4BitsHighBitsGamma32NEON(dst *byte, f *fieldElement)
TEXT ·SimpleBitPack4BitsHighBitsGamma32NEON(SB), NOSPLIT, $0-16
	MOVD dst+0(FP), R0
	MOVD f+8(FP), R1
	MOVD $16, R2           // 16 iterations × 16 coefficients = 256 total

	MOVD $127, R5
	VDUP R5, V8.S4
	MOVD $1025, R5
	VDUP R5, V9.S4
	MOVD $2097152, R5
	VDUP R5, V10.S4
	MOVD $15, R5
	VDUP R5, V11.S4

hbpack4_loop:
	VLD1.P 64(R1), [V0.S4, V1.S4, V2.S4, V3.S4]   // load 16 coefficients

	// HighBitsGamma32 for V0,V1,V2,V3 → V4,V5,V6,V7 (4 interleaved chains).
	// Issuing in this order exposes all four data-independent chains to the
	// processor's out-of-order window, letting MUL/SSHR latency hide behind
	// other instructions.
	VADD V8.S4, V0.S4, V4.S4
	VADD V8.S4, V1.S4, V5.S4
	VADD V8.S4, V2.S4, V6.S4
	VADD V8.S4, V3.S4, V7.S4
	VUSHR $7, V4.S4, V4.S4
	VUSHR $7, V5.S4, V5.S4
	VUSHR $7, V6.S4, V6.S4
	VUSHR $7, V7.S4, V7.S4
	WORD $0x4EA99C84                   // MUL V4.4S, V4.4S, V9.4S
	WORD $0x4EA99CA5                   // MUL V5.4S, V5.4S, V9.4S
	WORD $0x4EA99CC6                   // MUL V6.4S, V6.4S, V9.4S
	WORD $0x4EA99CE7                   // MUL V7.4S, V7.4S, V9.4S
	VADD V10.S4, V4.S4, V4.S4
	VADD V10.S4, V5.S4, V5.S4
	VADD V10.S4, V6.S4, V6.S4
	VADD V10.S4, V7.S4, V7.S4
	WORD $0x4F2A0484                   // SSHR V4.4S, V4.4S, #22
	WORD $0x4F2A04A5                   // SSHR V5.4S, V5.4S, #22
	WORD $0x4F2A04C6                   // SSHR V6.4S, V6.4S, #22
	WORD $0x4F2A04E7                   // SSHR V7.4S, V7.4S, #22
	VAND V11.B16, V4.B16, V4.B16
	VAND V11.B16, V5.B16, V5.B16
	VAND V11.B16, V6.B16, V6.B16
	VAND V11.B16, V7.B16, V7.B16

	// Pack V4,V5 → 4 bytes at R0 (NEON narrow+nibble-merge, 1 VMOV crossing).
	// V0 and V1 are free (consumed by HighBits); V12 used as shift temp.
	VUZP1 V5.H8, V4.H8, V0.H8       // V0.H8 = [v0..v7]
	VUZP1 V0.B16, V0.B16, V1.B16    // V1.B16[0..7] = [v0..v7] consecutive
	VSHL  $4, V1.B16, V12.B16        // V12 = [v0<<4, v1<<4, ...]
	VUZP1 V1.B16, V1.B16, V1.B16    // V1.B16[0..3] = [v0,v2,v4,v6]
	VUZP2 V12.B16, V12.B16, V12.B16 // V12.B16[0..3] = [v1<<4,v3<<4,v5<<4,v7<<4]
	VORR  V1.B16, V12.B16, V1.B16   // packed nibbles
	VMOV  V1.S[0], R10
	MOVW  R10, (R0)

	// Pack V6,V7 → 4 bytes at R0+4.
	// V2 and V3 consumed; reuse V0,V1,V12 (V6,V7 not yet clobbered).
	VUZP1 V7.H8, V6.H8, V0.H8
	VUZP1 V0.B16, V0.B16, V1.B16
	VSHL  $4, V1.B16, V12.B16
	VUZP1 V1.B16, V1.B16, V1.B16
	VUZP2 V12.B16, V12.B16, V12.B16
	VORR  V1.B16, V12.B16, V1.B16
	VMOV  V1.S[0], R10
	MOVW  R10, 4(R0)

	ADD  $8, R0
	SUBS $1, R2, R2
	BNE  hbpack4_loop
	RET
