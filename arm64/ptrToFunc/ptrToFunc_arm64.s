#include "textflag.h"

// func ptrToFunc(p unsafe.Pointer) func() int
TEXT ·ptrToFunc(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	p+0(FP), R0
	MOVD	R0, ret+8(FP)
	RET
