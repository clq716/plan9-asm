#include "textflag.h"
	
TEXT ·LoadUint16(SB),NOSPLIT,$0-10
	MOVD  ptr+0(FP), R0
	MOVHU (R0), R1
	MOVD  R1, ret+8(FP)
	RET

	
