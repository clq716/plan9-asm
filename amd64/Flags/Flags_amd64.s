#include "textflag.h"

// uint64 Flags()
TEXT ·Flags(SB), NOSPLIT, $0-8
	PUSHFQ
	POPQ AX
	MOVQ AX, ret+0(FP)
	RET
