#include "textflag.h"

// func p256MovCond(res, a, b *SM2P256Point, cond int)
//
// res = b if cond is 0, otherwise a. The mask comes from CMTST, so neither a branch nor an
// address depends on cond. LDP of two Q registers reads 32 bytes per load slot, and two
// single stores of a Q register are not slower than one STP and suit all alignments best.
TEXT ·p256MovCond(SB), NOSPLIT|NOFRAME, $0-32
	MOVD	res+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	FMOVD	cond+24(FP), F31
	VCMTST	V31.D2, V31.D2, V31.D2
	VDUP	V31.D[0], V31.D2
	FLDPQ	0(R1), (F0, F1)
	FLDPQ	0(R2), (F16, F17)
	VBIF	V31.B16, V16.B16, V0.B16
	VBIF	V31.B16, V17.B16, V1.B16
	FMOVQ	F0, 0(R0)
	FMOVQ	F1, 16(R0)
	FLDPQ	32(R1), (F2, F3)
	FLDPQ	32(R2), (F18, F19)
	VBIF	V31.B16, V18.B16, V2.B16
	VBIF	V31.B16, V19.B16, V3.B16
	FMOVQ	F2, 32(R0)
	FMOVQ	F3, 48(R0)
	FLDPQ	64(R1), (F4, F5)
	FLDPQ	64(R2), (F20, F21)
	VBIF	V31.B16, V20.B16, V4.B16
	VBIF	V31.B16, V21.B16, V5.B16
	FMOVQ	F4, 64(R0)
	FMOVQ	F5, 80(R0)
	RET
