// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Benchmark baseline: simpleBitPack6BitsHighBitsGamma88NEON from mldsa/field_arm64.s of emmansun/gmsm, exported
// and without the other functions. Not used by the port.

#include "textflag.h"

// simpleBitPack6BitsHighBitsGamma88NEON computes HighBits(f, gamma2=(q-1)/88)
// and packs the resulting 6-bit values into 192 bytes.
//
// Per coefficient, HighBitsGamma88 uses:
//   r1 = (((r + 127) >> 7) * 11275 + 2^23) >> 24  &  0x3F
//   if r1 == 44 { r1 = 0 }   (branch-free via sign-mask)
//
// Loop is unrolled 2x: 16 coefficients per iteration with 4 interleaved
// HighBits chains (V0→V4, V1→V5, V2→V6, V3→V7) to expose ILP.
// Packing uses NEON pair-merge (VUZP1 H8+VSHL+VUZP+VADD) then a single
// VMOV.D to bring all four 12-bit pair sums into one GPR for UBFX+MOVH+MOVB.
//
// WORD encodings (×11275, SSHR#24, sign SSHR#31 for chains V4–V7/V13–V16):
//   MUL  V4.4S, V4.4S, V9.4S  = 0x4EA99C84
//   MUL  V5.4S, V5.4S, V9.4S  = 0x4EA99CA5
//   MUL  V6.4S, V6.4S, V9.4S  = 0x4EA99CC6
//   MUL  V7.4S, V7.4S, V9.4S  = 0x4EA99CE7
//   SSHR V4.4S,  V4.4S,  #24  = 0x4F280484
//   SSHR V5.4S,  V5.4S,  #24  = 0x4F2804A5
//   SSHR V6.4S,  V6.4S,  #24  = 0x4F2804C6
//   SSHR V7.4S,  V7.4S,  #24  = 0x4F2804E7
//   SSHR V13.4S, V13.4S, #31  = 0x4F2105AD
//   SSHR V14.4S, V14.4S, #31  = 0x4F2105CE
//   SSHR V15.4S, V15.4S, #31  = 0x4F2105EF
//   SSHR V16.4S, V16.4S, #31  = 0x4F210610
//
// Pinned NEON constants: V8=127, V9=11275, V10=2^23, V11=43, V12=0x3F
//
// func simpleBitPack6BitsHighBitsGamma88NEON(dst *byte, f *fieldElement)
TEXT ·SimpleBitPack6BitsHighBitsGamma88NEON(SB), NOSPLIT, $0-16
	MOVD dst+0(FP), R0
	MOVD f+8(FP), R1
	MOVD $16, R2           // 16 iterations × 16 coefficients = 256 total

	MOVD $127, R5
	VDUP R5, V8.S4
	MOVD $11275, R5
	VDUP R5, V9.S4
	MOVD $8388608, R5
	VDUP R5, V10.S4
	MOVD $43, R5
	VDUP R5, V11.S4
	MOVD $63, R5
	VDUP R5, V12.S4

hbpack6_loop:
	VLD1.P 64(R1), [V0.S4, V1.S4, V2.S4, V3.S4]   // load 16 coefficients

	// HighBitsGamma88 for V0,V1,V2,V3 → V4,V5,V6,V7 (4 interleaved chains).
	// Sign-correction temps: V13(ch0), V14(ch1), V15(ch2), V16(ch3).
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
	WORD $0x4F280484                   // SSHR V4.4S, V4.4S, #24
	WORD $0x4F2804A5                   // SSHR V5.4S, V5.4S, #24
	WORD $0x4F2804C6                   // SSHR V6.4S, V6.4S, #24
	WORD $0x4F2804E7                   // SSHR V7.4S, V7.4S, #24
	VAND V12.B16, V4.B16, V4.B16
	VAND V12.B16, V5.B16, V5.B16
	VAND V12.B16, V6.B16, V6.B16
	VAND V12.B16, V7.B16, V7.B16
	// Branch-free correction: zero r1 where it equals 44.
	VSUB V4.S4, V11.S4, V13.S4        // V13 = 43 - r1_v4
	VSUB V5.S4, V11.S4, V14.S4
	VSUB V6.S4, V11.S4, V15.S4
	VSUB V7.S4, V11.S4, V16.S4
	WORD $0x4F2105AD                   // SSHR V13.4S, V13.4S, #31  (sign mask)
	WORD $0x4F2105CE                   // SSHR V14.4S, V14.4S, #31
	WORD $0x4F2105EF                   // SSHR V15.4S, V15.4S, #31
	WORD $0x4F210610                   // SSHR V16.4S, V16.4S, #31
	VAND V4.B16, V13.B16, V13.B16
	VAND V5.B16, V14.B16, V14.B16
	VAND V6.B16, V15.B16, V15.B16
	VAND V7.B16, V16.B16, V16.B16
	VEOR V13.B16, V4.B16, V4.B16      // V4 = 0 where r1 was 44
	VEOR V14.B16, V5.B16, V5.B16
	VEOR V15.B16, V6.B16, V6.B16
	VEOR V16.B16, V7.B16, V7.B16

	// Pack V4,V5 → 6 bytes at R0:
	// NEON pair-merge: V0,V1,V2,V3 are free (consumed as input by HighBits).
	VUZP1 V5.H8, V4.H8, V0.H8        // V0.H8 = [v0..v7]
	VSHL  $6, V0.H8, V1.H8            // V1.H8 = [v0<<6..v7<<6]
	VUZP1 V0.H8, V0.H8, V2.H8        // V2.H8 = [v0,v2,v4,v6,...] (even)
	VUZP2 V1.H8, V1.H8, V3.H8        // V3.H8 = [v1<<6,v3<<6,...] (odd×64)
	VADD  V2.H8, V3.H8, V2.H8        // V2.H8 = [A,B,C,D,...] (pairwise sums)
	VMOV  V2.D[0], R10                // 1 crossing: A|B<<16|C<<32|D<<48
	UBFX $0,  R10, $12, R11           // A
	UBFX $16, R10, $12, R12           // B
	ORR  R12<<12, R11, R11
	MOVH R11, (R0)
	LSR  $16, R11, R11
	MOVB R11, 2(R0)
	UBFX $32, R10, $12, R11           // C
	UBFX $48, R10, $12, R12           // D
	ORR  R12<<12, R11, R11
	MOVH R11, 3(R0)
	LSR  $16, R11, R11
	MOVB R11, 5(R0)

	// Pack V6,V7 → 6 bytes at R0+6:
	VUZP1 V7.H8, V6.H8, V0.H8
	VSHL  $6, V0.H8, V1.H8
	VUZP1 V0.H8, V0.H8, V2.H8
	VUZP2 V1.H8, V1.H8, V3.H8
	VADD  V2.H8, V3.H8, V2.H8
	VMOV  V2.D[0], R10
	UBFX $0,  R10, $12, R11
	UBFX $16, R10, $12, R12
	ORR  R12<<12, R11, R11
	MOVH R11, 6(R0)
	LSR  $16, R11, R11
	MOVB R11, 8(R0)
	UBFX $32, R10, $12, R11
	UBFX $48, R10, $12, R12
	ORR  R12<<12, R11, R11
	MOVH R11, 9(R0)
	LSR  $16, R11, R11
	MOVB R11, 11(R0)

	ADD  $12, R0
	SUBS $1, R2, R2
	BNE  hbpack6_loop
	RET
