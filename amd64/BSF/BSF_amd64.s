// Copyright © 2017 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

#include "textflag.h"

// func BSF(n int64) int
TEXT ·BSF(SB), NOSPLIT, $0
	BSFQ n+0(FP), AX
	JEQ  allZero
	MOVQ AX, ret+8(FP)
	RET

allZero:
	MOVQ $-1, ret+8(FP)
	RET
