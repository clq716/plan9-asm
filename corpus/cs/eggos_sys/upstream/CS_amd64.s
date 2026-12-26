#include "textflag.h"

// uint64 CS()
TEXT ·CS(SB), NOSPLIT, $0-8
	XORQ AX, AX
	MOVW CS, AX
	MOVQ AX, ret+0(FP)
	RET
