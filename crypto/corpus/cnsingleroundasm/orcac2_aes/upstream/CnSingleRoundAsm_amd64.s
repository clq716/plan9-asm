#include "textflag.h"

// func CnSingleRoundAsm(dst, src *uint64, rkeys *uint64)
TEXT ·CnSingleRoundAsm(SB), NOSPLIT, $0
	MOVQ    dst+0(FP), AX
	MOVQ    src+8(FP), BX
	MOVQ    rkeys+16(FP), CX
	MOVO    0(BX), X0
	MOVO    0(CX), X1
	AESENC  X1, X0
	MOVO    X0, 0(AX)
	RET
