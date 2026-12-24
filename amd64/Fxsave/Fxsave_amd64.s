#include "textflag.h"

// Fxsave(addr uint64)
TEXT ·Fxsave(SB), NOSPLIT, $0-8
	MOVQ   addr+0(FP), AX
	FXSAVE (AX)
	RET
