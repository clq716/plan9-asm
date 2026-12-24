// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

// Attribution: The AVX2 vectorization approach used by
// samplePolyCBD2AVX2/samplePolyCBD3AVX2/decodeAndDecompressU11AVX2/decodeAndDecompressU10AVX2
// in this file is inspired by the CRYSTALS-Kyber project: https://github.com/pq-crystals/kyber

DATA nttConsts<>+0x00(SB)/2, $3329 // q
DATA nttConsts<>+0x02(SB)/2, $3327 // qNegInv
DATA nttConsts<>+0x04(SB)/2, $1    // one
DATA nttConsts<>+0x06(SB)/2, $1353 // rr = r^2 mod q (fromMont: MontMul(x, rr) = x*r)
DATA nttConsts<>+0x08(SB)/2, $1441 // inverse NTT final scale for Montgomery acc path: 128⁻¹*r² mod q
GLOBL nttConsts<>(SB), RODATA, $10

#define qConst nttConsts<>+0x00(SB)

// ── CBD sampling constants ────────────────────────────────────────────────────

// cbd2 broadcast masks (32-bit)
DATA cbd2Mask55<>+0x00(SB)/4, $0x55555555
GLOBL cbd2Mask55<>(SB), RODATA, $4

DATA cbd2Mask33<>+0x00(SB)/4, $0x33333333
GLOBL cbd2Mask33<>(SB), RODATA, $4

DATA cbd2Mask0F<>+0x00(SB)/4, $0x0F0F0F0F
GLOBL cbd2Mask0F<>(SB), RODATA, $4

// samplePolyCBD2AVX2 computes 256 coefficients of the Dη=2 distribution from
// 128 pre-computed PRF bytes. It processes N/64=4 iterations, each consuming
// one 32-byte AVX2 register and producing 64 int16 coefficients.
//
// Per 32-byte chunk → 64 int16 coefficients:
//   f1 = f0>>1; f0 &= mask55; f1 &= mask55; f0 = f0+f1
//   f1 = f0>>2; f0 &= mask33; f1 &= mask33; f0 = f0+mask33-f1
//   f1 = f0>>4; f0 &= mask0F; f1 &= mask0F; f0 = f0-mask03; f1 = f1-mask03
//   // each byte now holds a signed coeff in [-2,2]
//   f2 = unpacklo_epi8(f0,f1); f3 = unpackhi_epi8(f0,f1)
//   // sign-extend int8→int16 for all 4 output quadrants
//   store VPMOVSXBW(lo128 of f2), VPMOVSXBW(lo128 of f3)
//   store VPMOVSXBW(hi128 of f2), VPMOVSXBW(hi128 of f3)
//   // coefficients are in [q-2 .. 2] after fieldSub semantics; VPMOVSXBW gives
//   // negative values as 2's-complement int16, which fieldReduceOnce corrects.
//   // However: Go fieldElement is uint16 and uses fieldSub(a,b)=a-b+q; the
//   // values here are stored directly as uint16 in [q-2, q-1, 0, 1, 2].
//   // To match: after sign-extend, add q to negative values.
//
// func samplePolyCBD2AVX2(f *ringElement, buf *[128]byte)
TEXT ·samplePolyCBD2AVX2(SB), NOSPLIT, $0-16
	MOVQ f+0(FP), AX
	MOVQ buf+8(FP), BX

	VPBROADCASTD cbd2Mask55<>(SB), Y8    // Y8  = 0x55555555
	VPBROADCASTD cbd2Mask33<>(SB), Y9    // Y9  = 0x33333333
	VPBROADCASTD cbd2Mask0F<>(SB), Y11   // Y11 = 0x0F0F0F0F
	VPBROADCASTW qConst, Y12             // Y12 = q
	VPAND Y9, Y11, Y10	                 // Y10 = 0x03030303

	MOVQ $4, CX
	XORQ DI, DI

cbd2_loop:
	VMOVDQU (BX), Y0

	// Step 1: bit-pair popcounts
	VPSRLW  $1, Y0, Y1
	VPAND   Y8, Y0, Y0
	VPAND   Y8, Y1, Y1
	VPADDUSB Y1, Y0, Y0

	// Step 2: sum adjacent pairs, biased by mask33
	VPSRLW  $2, Y0, Y1
	VPAND   Y9, Y0, Y0
	VPAND   Y9, Y1, Y1
	VPADDUSB Y9, Y0, Y0
	VPSUBB  Y1, Y0, Y0

	// Step 3: isolate nibble pairs as signed bytes
	VPSRLW  $4, Y0, Y1
	VPAND   Y11, Y0, Y0
	VPAND   Y11, Y1, Y1
	VPSUBB  Y10, Y0, Y0
	VPSUBB  Y10, Y1, Y1

	// Interleave even/odd coefficient bytes
	VPUNPCKLBW Y1, Y0, Y2
	VPUNPCKHBW Y1, Y0, Y3

	// Sign-extend int8â†’int16 and map negative to [0,q): add q where val<0
	VPMOVSXBW X2, Y4
	VPSRAW    $15, Y4, Y5
	VPAND     Y12, Y5, Y5
	VPADDW    Y5, Y4, Y4
	VMOVDQU   Y4, 0(AX)(DI*1)

	VPMOVSXBW X3, Y4
	VPSRAW    $15, Y4, Y5
	VPAND     Y12, Y5, Y5
	VPADDW    Y5, Y4, Y4
	VMOVDQU   Y4, 32(AX)(DI*1)

	VEXTRACTI128 $1, Y2, X2
	VPMOVSXBW X2, Y4
	VPSRAW    $15, Y4, Y5
	VPAND     Y12, Y5, Y5
	VPADDW    Y5, Y4, Y4
	VMOVDQU   Y4, 64(AX)(DI*1)

	VEXTRACTI128 $1, Y3, X3
	VPMOVSXBW X3, Y4
	VPSRAW    $15, Y4, Y5
	VPAND     Y12, Y5, Y5
	VPADDW    Y5, Y4, Y4
	VMOVDQU   Y4, 96(AX)(DI*1)

	ADDQ $32, BX
	ADDQ $128, DI
	DECQ CX
	JNZ  cbd2_loop

	VZEROUPPER
	RET
