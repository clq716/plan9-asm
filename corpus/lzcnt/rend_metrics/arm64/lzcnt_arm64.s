#include "textflag.h"

// func lzcnt(x uint64) uint64
TEXT ·lzcnt(SB), NOSPLIT, $0-16
	MOVD x+0(FP), R0
	CLZ  R0, R0
	MOVD R0, ret+8(FP)
	RET
