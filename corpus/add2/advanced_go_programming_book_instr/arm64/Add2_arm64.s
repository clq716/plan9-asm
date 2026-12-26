#include "textflag.h"

// func Add2(n, m int64) int64
TEXT ·Add2(SB), NOSPLIT, $0-24
	MOVD n+0(FP), R0
	MOVD m+8(FP), R1
	ADD  R1, R0, R0
	MOVD R0, ret+16(FP)
	RET
