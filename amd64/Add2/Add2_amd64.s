// Copyright © 2017 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

#include "textflag.h"

// func Add2(n, m int64) int32
TEXT ·Add2(SB), NOSPLIT, $0-24
	MOVQ n+0(FP), AX
	MOVQ m+8(FP), BX
	ADDQ AX, BX
	MOVQ BX, ret+16(FP)
	RET
