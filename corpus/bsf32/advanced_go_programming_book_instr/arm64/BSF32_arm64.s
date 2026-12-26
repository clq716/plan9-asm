#include "textflag.h"

// func BSF32(n int32) int32
TEXT ·BSF32(SB), NOSPLIT, $0-12
	MOVWU  n+0(FP), R0
	RBITW  R0, R1
	CLZW   R1, R1
	CMPW   $0, R0
	CSINVW NE, R1, ZR, R0
	MOVW   R0, ret+8(FP)
	RET
