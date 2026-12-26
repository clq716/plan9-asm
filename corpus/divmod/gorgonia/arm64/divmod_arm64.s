#include "textflag.h"

// func divmod(a, b int) (q, r int)
TEXT ·divmod(SB), NOSPLIT, $0-32
	MOVD	a+0(FP), R0
	MOVD	b+8(FP), R1
	CBZ	R1, zero // SDIV would return 0
	SDIV	R1, R0, R2
	MSUB	R1, R0, R2, R3 // r = a - q*b
	MOVD	R2, q+16(FP)
	MOVD	R3, r+24(FP)
	RET

zero:
	B	·divideByZero(SB)
