#include "textflag.h"

// func BSF(n int64) int
TEXT ·BSF(SB), NOSPLIT, $0-16
	MOVD  n+0(FP), R0
	RBIT  R0, R1
	CLZ   R1, R1
	CMP   $0, R0
	CSINV NE, R1, ZR, R0
	MOVD  R0, ret+8(FP)
	RET
