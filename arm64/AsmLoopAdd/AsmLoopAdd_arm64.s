#include "textflag.h"

// func AsmLoopAdd(cnt, v0, step int) int
TEXT ·AsmLoopAdd(SB), NOSPLIT, $0-32
	MOVD cnt+0(FP), R0
	MOVD v0+8(FP), R1
	MOVD step+16(FP), R2
	BIC  R0->63, R0, R0   // max(cnt, 0)
	MADD R2, R1, R0, R0
	MOVD R0, ret+24(FP)
	RET
