#include "textflag.h"

// func asmFunTwiceClosureAddr() uintptr
TEXT ·asmFunTwiceClosureAddr(SB), NOSPLIT|NOFRAME, $0-8
	MOVD	$·asmFunTwiceClosureBody(SB), R0
	MOVD	R0, ret+0(FP)
	RET
