#include "textflag.h"

// func LoopAdd(cnt, v0, step int) int
TEXT ·LoopAdd(SB), NOSPLIT, $0-32
	MOVD cnt+0(FP), R0
	MOVD v0+8(FP), R1
	MOVD step+16(FP), R2
	BIC  R0->63, R0, R0   // c = max(cnt, 0)
	// c*(c-1)/2 = (c>>1) * ((c-1)|1): halves the even factor before the product wraps
	SUB  $1, R0, R3
	LSR  $1, R0, R4
	ORR  $1, R3, R3
	MUL  R0, R1, R1
	MUL  R4, R3, R3
	MADD R2, R1, R3, R0
	MOVD R0, ret+24(FP)
	RET
