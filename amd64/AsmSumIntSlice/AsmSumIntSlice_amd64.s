// Copyright © 2017 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

#include "textflag.h"

// func AsmSumIntSlice(s []int) int
TEXT ·AsmSumIntSlice(SB), NOSPLIT, $0-32
	MOVQ s+0(FP), AX     // &s[0]
	MOVQ s_len+8(FP), BX // len(s)
	MOVQ $0, CX          // sum = 0

loop:
	CMPQ BX, $0   // compare cnt,0
	JLE  end      // if cnt <= 0: goto end
	DECQ BX       // cnt--
	ADDQ (AX), CX // sum += s[i]
	ADDQ $8, AX   // i++
	JMP  loop     // goto loop

end:
	MOVQ CX, ret+24(FP)  // return sum
	RET
