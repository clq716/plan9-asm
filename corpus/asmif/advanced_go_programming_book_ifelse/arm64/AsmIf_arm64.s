#include "textflag.h"

// func AsmIf(ok bool, a, b int) int
TEXT ·AsmIf(SB), NOSPLIT, $0-32
	MOVBU ok+0(FP), R0
	MOVD  a+8(FP), R1
	MOVD  b+16(FP), R2
	CMP   $0, R0
	CSEL  NE, R1, R2, R0
	MOVD  R0, ret+24(FP)
	RET
