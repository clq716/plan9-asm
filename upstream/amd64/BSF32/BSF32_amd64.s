// Copyright © 2017 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

#include "textflag.h"

// func BSF32(n int32) int32
TEXT ·BSF32(SB), NOSPLIT, $0
	BSFL n+0(FP), AX
	JEQ  allZero32
	MOVL AX, ret+8(FP)
	RET

allZero32:
	MOVL $-1, ret+8(FP)
	RET
