#include "textflag.h"

// func mul128(x, y uint64) (lo, hi uint64)
TEXT ·mul128(SB), NOSPLIT, $0-32
	MOVD	x+0(FP), R0
	MOVD	y+8(FP), R1
	MUL	R1, R0, R2
	UMULH	R1, R0, R3
	MOVD	R2, lo+16(FP)
	MOVD	R3, hi+24(FP)
	RET
