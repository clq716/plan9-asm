// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// POLYVAL authentication for GCM-SIV using PCLMULQDQ (Carry-less Multiply).
//
// The implementation follows the same Karatsuba strategy as gcmSm4Data in
// internal/sm4/gcm_amd64.s; the only structural differences are:
//
//   polyvalTableInitAsm   – H is provided directly (no block-cipher key schedule);
//                        a PSHUFB converts from little-endian POLYVAL form to
//                        the GHASH-internal representation used for multiply.
//
//   polyvalBlocksUpdateAsm – identical Karatsuba single-block loop; PSHUFB on
//                         each input block converts it from POLYVAL LE byte
//                         order to GHASH-internal form.  The accumulator y is
//                         loaded at entry and stored back at exit so the
//                         function can be called repeatedly for AAD, plaintext,
//                         and the length block.
//
//go:build !purego

#include "textflag.h"

// GCM/POLYVAL reduction polynomial constant:
//   low  qword = 0x0000000000000001
//   high qword = 0xc200000000000000
DATA gcmSIVPoly<>+0x00(SB)/8, $0x0000000000000001
DATA gcmSIVPoly<>+0x08(SB)/8, $0xc200000000000000
GLOBL gcmSIVPoly<>(SB), (NOPTR|RODATA), $16

DATA gcmPoly<>+0x00(SB)/8, $0x0000000000000000
DATA gcmPoly<>+0x08(SB)/8, $0xe100000000000000
GLOBL gcmPoly<>(SB), (NOPTR|RODATA), $16

// Register aliases matching gcm_amd64.s conventions.
#define B0 X0
#define B1 X1
#define B2 X2
#define B3 X3
#define B4 X4

#define T0   X11
#define T1   X12
#define T2   X13
#define POLY X14

// ── polyvalTableInitAsm ──────────────────────────────────────────────────────────
//
// func polyvalTableInitAsm(h *[16]byte, table *polyvalAsmTable)
//
// Builds the 256-byte Karatsuba product table for POLYVAL.
// h is the 16-byte authentication key in POLYVAL little-endian byte order.
//
// The table layout is identical to gcmSm4Data's productTable:
//   table[14*16 .. 15*16+15]: H^1 and Karatsuba precomp H[0]^H[1]
//   table[12*16 .. 13*16+15]: H^2 and Karatsuba precomp
//   ...
//   table[ 0*16 ..  1*16+15]: H^8 and Karatsuba precomp
//
// Requires: PCLMULQDQ, SSE2, SSSE3
TEXT ·polyvalTableInitAsm(SB), NOSPLIT, $0-16
#define hPtr DI
#define dst  SI

	MOVQ h+0(FP), hPtr
	MOVQ table+8(FP), dst

	MOVOU gcmPoly<>(SB), POLY

	MOVOU (hPtr), B0

    // POLYVAL special handling
    MOVOU B0, T0
 	PSHUFD $0, B0, T1
	PSRLQ $1, B0
	PSLLQ $63, T0
	PSRLDQ $8, T0
	POR T0, B0
	PSLLL $31, T1
	PSRAL $31, T1
	PAND POLY, T1
	PXOR T1, B0

    // change to a reversed poly for below calculations
    MOVOU gcmSIVPoly<>(SB), POLY

	// H * 2
	PSHUFD $0xff, B0, T0
	MOVOU B0, T1
	PSRAL $31, T0
	PAND POLY, T0
	PSRLL $31, T1
	PSLLDQ $4, T1
	PSLLL $1, B0
	PXOR T0, B0
	PXOR T1, B0
	// Karatsuba pre-computations
	MOVOU B0, (16*14)(dst)
	PSHUFD $78, B0, B1
	PXOR B0, B1
	MOVOU B1, (16*15)(dst)

	MOVOU B0, B2
	MOVOU B1, B3
	// Now prepare powers of H and pre-computations for them
	MOVQ $7, AX

initLoop:
		// B0 * B2, Karatsuba Approach
		MOVOU B2, T0
		MOVOU B2, T1
		MOVOU B3, T2
		PCLMULQDQ $0x00, B0, T0 // B0[0] * B2[0]
		PCLMULQDQ $0x11, B0, T1 // B0[1] * B2[1]
		PCLMULQDQ $0x00, B1, T2 // (B0[0] + B0[1]) * (B2[0] + B2[1])

		PXOR T0, T2             // (B0[0] + B0[1]) * (B2[0] + B2[1]) - B0[0] * B2[0]
		PXOR T1, T2             // B0[0] * B2[1] + B0[1] * B2[0]
		MOVOU T2, B4
		PSLLDQ $8, B4
		PSRLDQ $8, T2
		PXOR B4, T0
		PXOR T2, T1             // [T1, T0] = B0 * B2

		// Fast reduction
		// 1st reduction
		MOVOU POLY, B2
		PCLMULQDQ $0x01, T0, B2 // B2 = T0[0] * POLY[1]
		PSHUFD $78, T0, T0
		PXOR B2, T0
		// 2nd reduction
		MOVOU POLY, B2
		PCLMULQDQ $0x01, T0, B2
		PSHUFD $78, T0, T0
		PXOR T0, B2
		PXOR T1, B2

		MOVOU B2, (16*12)(dst)
		PSHUFD $78, B2, B3
		PXOR B2, B3
		MOVOU B3, (16*13)(dst)

		DECQ AX
		LEAQ (-16*2)(dst), dst
	JNE initLoop

	RET
#undef hPtr
#undef dst
