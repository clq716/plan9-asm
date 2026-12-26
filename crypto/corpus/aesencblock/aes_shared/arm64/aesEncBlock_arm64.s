#include "textflag.h"

#define ROUND(k) \
	AESE	k.B16, V0.B16 \
	AESMC	V0.B16, V0.B16

// func aesEncBlock(dst, src *[16]byte, ks []uint32)
//
// The last two round keys follow the 9, 11 or 13 full rounds. Longer keys start
// with 2 or 4 more rounds, then all sizes share the same 10 rounds.
TEXT ·aesEncBlock(SB), NOSPLIT, $0-40
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	ks_base+16(FP), R2
	MOVD	ks_len+24(FP), R3
	FMOVQ	(R1), F0
	CMP	$52, R3
	BLO	rounds10
	BEQ	rounds12
	FLDPQ.P	32(R2), (F1, F2)
	ROUND(V1)
	ROUND(V2)
rounds12:
	FLDPQ.P	32(R2), (F1, F2)
	ROUND(V1)
	ROUND(V2)
rounds10:
	FLDPQ	(R2), (F1, F2)
	FLDPQ	32(R2), (F3, F4)
	FLDPQ	64(R2), (F5, F6)
	FLDPQ	96(R2), (F7, F8)
	FLDPQ	128(R2), (F9, F10)
	FMOVQ	160(R2), F11
	ROUND(V1)
	ROUND(V2)
	ROUND(V3)
	ROUND(V4)
	ROUND(V5)
	ROUND(V6)
	ROUND(V7)
	ROUND(V8)
	ROUND(V9)
	AESE	V10.B16, V0.B16
	VEOR	V11.B16, V0.B16, V0.B16
	FMOVQ	F0, (R0)
	RET
