//go:build !purego

#include "textflag.h"

// T = REV64(reduce((T ^ [dLen*8, pLen*8]) * H)) ^ tagMask, the same value as
// gmsm. Shorter: the lengths are loaded straight into the vector and scaled
// there, POLY needs two instructions, and the reduction starts its first fold
// by POLY before the middle term is ready (no zero register).

// func gcmSm4Finish(productTable *[256]byte, tagMask, T *[16]byte, pLen, dLen uint64)
TEXT ·gcmSm4Finish(SB), NOSPLIT, $0-40
	MOVD productTable+0(FP), R0
	MOVD tagMask+8(FP), R1
	MOVD T+16(FP), R2
	FMOVD dLen+32(FP), F0
	FMOVD pLen+24(FP), F3
	FMOVQ (R2), F17			// T
	FMOVQ 224(R0), F12		// H
	FMOVQ 240(R0), F13		// its Karatsuba half
	MOVD $0xc200000000000000, R4
	FMOVD R4, F15			// POLY (PMULL only uses the low half)
	VMOV V3.D[0], V0.D[1]
	VSHL $3, V0.D2, V0.D2		// [dLen*8, pLen*8]
	FMOVQ (R1), F1			// tagMask
	VEOR V17.B16, V0.B16, V0.B16
	VEXT $8, V0.B16, V0.B16, V11.B16
	VEOR V0.B16, V11.B16, V11.B16
	VPMULL V0.D1, V12.D1, V9.Q1	// hi
	VPMULL2 V0.D2, V12.D2, V8.Q1	// lo
	VPMULL V11.D1, V13.D1, V10.Q1	// middle
	VEOR V8.B16, V9.B16, V12.B16
	VEXT $8, V9.B16, V8.B16, V17.B16
	VPMULL V15.D1, V8.D1, V13.Q1
	VEOR V12.B16, V17.B16, V17.B16
	VEOR V10.B16, V17.B16, V17.B16
	VZIP1 V8.D2, V17.D2, V8.D2
	VEOR V13.B16, V8.B16, V8.B16
	VZIP2 V17.D2, V9.D2, V9.D2
	VPMULL V15.D1, V8.D1, V13.Q1
	VEOR V9.B16, V8.B16, V8.B16
	VEXT $8, V13.B16, V13.B16, V13.B16
	VEOR V13.B16, V8.B16, V17.B16
	VREV64 V17.B16, V17.B16
	VEOR V1.B16, V17.B16, V17.B16
	FMOVQ F17, (R2)
	RET
