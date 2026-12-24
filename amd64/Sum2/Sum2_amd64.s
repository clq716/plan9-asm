// Copyright © 2017 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

#include "textflag.h"

// func Sum2(s []int64) int64
TEXT ·Sum2(SB), NOSPLIT, $0
	MOVQ $0, DX
	MOVQ s_base+0(FP), AX
	MOVQ s_len+8(FP), DI
	MOVQ $0, CX
	CMPQ CX, DI
	JGE  Sum2End

Sum2Loop:
	MOVQ (AX), BP
	ADDQ BP, DX
	ADDQ $8, AX
	INCQ CX
	CMPQ CX, DI
	JL   Sum2Loop

Sum2End:
	MOVQ DX, ret+24(FP)
	RET

// vim: set ft=txt:
