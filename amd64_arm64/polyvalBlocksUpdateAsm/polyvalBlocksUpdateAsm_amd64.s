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

// Register aliases matching gcm_amd64.s conventions.
#define B0 X0

#define ACC0 X8
#define ACC1 X9
#define ACCM X10

#define T0   X11
#define T1   X12
#define T2   X13
#define POLY X14

// reduceRound performs one step of the two-round Montgomery-like reduction
// used by the standard GCM/POLYVAL fast-reduction algorithm.
//
//   PCLMULQDQ $0x01, a, T0  →  T0 = a_high64 × POLY_low64
//   PSHUFD $78, a, a        →  swap high/low 64-bit halves of a
//   PXOR T0, a              →  a ^= T0
//
// After two applications the 256-bit product in [ACC1, ACC0] is reduced to a
// 128-bit result in ACC0.
#define reduceRound(a) \
	MOVOU POLY, T0        \
	PCLMULQDQ $0x01, a, T0 \
	PSHUFD $78, a, a      \
	PXOR T0, a

// ── polyvalBlocksUpdateAsm ───────────────────────────────────────────────────────
//
// func polyvalBlocksUpdateAsm(table *polyvalAsmTable, y *[16]byte, blocks []byte)
//
// Processes each 16-byte block of blocks, updating the accumulator y in-place.
// blocks must have length that is a multiple of 16.
//
// The loop is a direct copy of the dataSinglesLoop in gcmSm4Data, with the
// single change that ACC0 is initialised from y (not zeroed) so the function
// can be called incrementally for AAD, plaintext, and length-block.
//
// Requires: PCLMULQDQ, SSE2, SSSE3
TEXT ·polyvalBlocksUpdateAsm(SB), NOSPLIT, $0-40
#define pTbl   DI
#define yPtr   SI
#define aut    CX
#define autLen DX

#define mulRoundAAD(X ,i) \
	MOVOU (16*(i*2))(pTbl), T1;\
	MOVOU T1, T2;\
	PCLMULQDQ $0x00, X, T1;\
	PXOR T1, ACC0;\
	PCLMULQDQ $0x11, X, T2;\
	PXOR T2, ACC1;\
	PSHUFD $78, X, T1;\
	PXOR T1, X;\
	MOVOU (16*(i*2+1))(pTbl), T1;\
	PCLMULQDQ $0x00, X, T1;\
	PXOR T1, ACCM

	MOVQ table+0(FP), pTbl
	MOVQ y+8(FP), yPtr
	MOVQ blocks_base+16(FP), aut
	MOVQ blocks_len+24(FP), autLen

	MOVOU gcmSIVPoly<>(SB), POLY
	MOVOU (yPtr), ACC0        // load current accumulator (differs from gcmSm4Data)

	TESTQ autLen, autLen
	JEQ   polyvalUpdateDone

dataOctaLoop:
		CMPQ autLen, $128
		JB startSinglesLoop
		SUBQ $128, autLen

		MOVOU (16*0)(aut), X0
		MOVOU (16*1)(aut), X1
		MOVOU (16*2)(aut), X2
		MOVOU (16*3)(aut), X3
		MOVOU (16*4)(aut), X4
		MOVOU (16*5)(aut), X5
		MOVOU (16*6)(aut), X6
		MOVOU (16*7)(aut), X7
		LEAQ (16*8)(aut), aut
		PXOR ACC0, X0

		MOVOU (16*0)(pTbl), ACC0
		MOVOU (16*1)(pTbl), ACCM
		MOVOU ACC0, ACC1
		PSHUFD $78, X0, T1
		PXOR X0, T1
		PCLMULQDQ $0x00, X0, ACC0
		PCLMULQDQ $0x11, X0, ACC1
		PCLMULQDQ $0x00, T1, ACCM

		mulRoundAAD(X1, 1)
		mulRoundAAD(X2, 2)
		mulRoundAAD(X3, 3)
		mulRoundAAD(X4, 4)
		mulRoundAAD(X5, 5)
		mulRoundAAD(X6, 6)
		mulRoundAAD(X7, 7)

		PXOR ACC0, ACCM
		PXOR ACC1, ACCM
		MOVOU ACCM, T0
		PSRLDQ $8, ACCM
		PSLLDQ $8, T0
		PXOR ACCM, ACC1
		PXOR T0, ACC0
		reduceRound(ACC0)
		reduceRound(ACC0)
		PXOR ACC1, ACC0
	JMP dataOctaLoop

startSinglesLoop:    
	// Preload H and its Karatsuba precomp — same as startSinglesLoop.
	MOVOU (16*14)(pTbl), T1
	MOVOU (16*15)(pTbl), T2

polyvalUpdateLoop:
	    CMPQ  autLen, $16
	    JB    polyvalUpdateDone
	    SUBQ  $16, autLen

	    MOVOU (aut), B0
dataMul:    
	    // Block is pre-reversed by the Go caller (byteReverse16), so PSHUFB BSWAP
	    // applies a second reversal, making the XMM representation match exactly what
	    // gcmSm4Data expects: XMM[63:0]=field.high, XMM[127:64]=field.low in LE.
	    // PSHUFB BSWAP, B0
	    PXOR   ACC0, B0           // XOR with running accumulator

	    // Reload H into ACC0/ACC1/ACCM (same as dataSinglesLoop dataMul label).
	    MOVOU T1, ACC0
	    MOVOU T2, ACCM
	    MOVOU T1, ACC1

	    // Karatsuba multiply: B0 × H
	    PSHUFD    $78, B0, T0
	    PXOR      B0, T0
	    PCLMULQDQ $0x00, B0, ACC0
	    PCLMULQDQ $0x11, B0, ACC1
	    PCLMULQDQ $0x00, T0, ACCM

	    // Combine: compute cross product and split into halves.
	    PXOR   ACC0, ACCM
	    PXOR   ACC1, ACCM
	    MOVOU  ACCM, T0
	    PSRLDQ $8, ACCM
	    PSLLDQ $8, T0
	    PXOR   ACCM, ACC1
	    PXOR   T0, ACC0

	    // Two-round reduction.
	    reduceRound(ACC0)
	    reduceRound(ACC0)
	    PXOR ACC1, ACC0           // ACC0 = updated hash state

	    LEAQ 16(aut), aut
	JMP  polyvalUpdateLoop

polyvalUpdateDone:
	MOVOU ACC0, (yPtr)        // store accumulator back to y
	RET

#undef pTbl
#undef yPtr
#undef aut
#undef autLen
