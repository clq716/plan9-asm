// Copyright © 2017 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

#include "textflag.h"

// func AsmSumIntSliceV2(s []int) int
TEXT ·AsmSumIntSliceV2(SB), NOSPLIT, $0-32
	MOVQ s+0(FP), AX     // p := &s[0]
	MOVQ s_len+8(FP), BX
	LEAQ 0(AX)(BX*8), BX // p_end := &s[len(s)]
	MOVQ $0, CX          // sum = 0

loop:
	CMPQ AX, BX   // compare p,p_end
	JGE  end      // if p >= p_end: goto end
	ADDQ (AX), CX // sum += s[i]
	ADDQ $8, AX   // p++
	JMP  loop     // goto loop

end:
	MOVQ CX, ret+24(FP)  // return sum
	RET
