#include "textflag.h"

// func CnSingleRoundAsm(dst, src *uint64, rkeys *uint64)
//
// AESE XORs the key before SubBytes and ShiftRows, AESENC after MixColumns, so
// AESE gets a zero key and the round key is added at the end.
TEXT ·CnSingleRoundAsm(SB), NOSPLIT, $0-24
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	rkeys+16(FP), R2
	VEOR	V2.B16, V2.B16, V2.B16
	FMOVQ	(R1), F0
	FMOVQ	(R2), F1
	AESE	V2.B16, V0.B16
	AESMC	V0.B16, V0.B16
	VEOR	V1.B16, V0.B16, V0.B16
	FMOVQ	F0, (R0)
	RET
