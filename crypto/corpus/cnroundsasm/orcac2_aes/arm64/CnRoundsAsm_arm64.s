#include "textflag.h"

// AESE XORs the key before SubBytes and ShiftRows, AESENC after MixColumns. So the
// first AESE gets a zero key and each round key moves on to the next round.
#define ROUND(k) \
	AESE	k.B16, V0.B16 \
	AESMC	V0.B16, V0.B16

// func CnRoundsAsm(dst, src *uint64, rkeys *uint32)
TEXT ·CnRoundsAsm(SB), NOSPLIT, $0-24
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	rkeys+16(FP), R2
	VEOR	V16.B16, V16.B16, V16.B16
	FMOVQ	(R1), F0
	FLDPQ	(R2), (F1, F2)
	FLDPQ	32(R2), (F3, F4)
	FLDPQ	64(R2), (F5, F6)
	FLDPQ	96(R2), (F7, F8)
	FLDPQ	128(R2), (F9, F10)
	ROUND(V16)
	ROUND(V1)
	ROUND(V2)
	ROUND(V3)
	ROUND(V4)
	ROUND(V5)
	ROUND(V6)
	ROUND(V7)
	ROUND(V8)
	ROUND(V9)
	VEOR	V10.B16, V0.B16, V0.B16
	FMOVQ	F0, (R0)
	RET
