#include "textflag.h"

// func AsmMax(a, b int) int
TEXT ·AsmMax(SB), NOSPLIT, $0-24
	MOVD a+0(FP), R0
	MOVD b+8(FP), R1
	CMP  R1, R0
	CSEL GT, R0, R1, R0
	MOVD R0, ret+16(FP)
	RET
