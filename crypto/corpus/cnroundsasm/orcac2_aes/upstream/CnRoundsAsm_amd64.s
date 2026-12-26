#include "textflag.h"

// func CnRoundsAsm(dst, src *uint64, rkeys *uint32)
TEXT ·CnRoundsAsm(SB), NOSPLIT, $0
	MOVQ    dst+0(FP), AX
	MOVQ    src+8(FP), BX
	MOVQ    rkeys+16(FP), CX
	MOVO    0(BX), X0
	MOVO    0(CX), X1
	AESENC  X1, X0
	MOVO    16(CX), X1
	AESENC  X1, X0
	MOVO    32(CX), X1
	AESENC  X1, X0
	MOVO    48(CX), X1
	AESENC  X1, X0
	MOVO    64(CX), X1
	AESENC  X1, X0
	MOVO    80(CX), X1
	AESENC  X1, X0
	MOVO    96(CX), X1
	AESENC  X1, X0
	MOVO    112(CX), X1
	AESENC  X1, X0
	MOVO    128(CX), X1
	AESENC  X1, X0
	MOVO    144(CX), X1
	AESENC  X1, X0
	MOVO    X0, 0(AX)
	RET
