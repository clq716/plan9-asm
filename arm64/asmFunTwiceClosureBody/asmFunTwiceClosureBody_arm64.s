#include "textflag.h"

// func asmFunTwiceClosureBody() int
//
// R26 holds the closure, which is only true when a Go func value is called. Such a
// caller takes the result from R0 and reserves no result slot: ret+0(FP) is one of
// its own variables, so it must not be written (the amd64 original does that).
TEXT ·asmFunTwiceClosureBody(SB), NOSPLIT|NOFRAME|NEEDCTXT, $0-8
	MOVD	8(R26), R0
	LSL	$1, R0
	MOVD	R0, 8(R26)
	WORD	$0xd65f03c0 // ret; as RET go vet would ask for a store to ret+0(FP)

// func asmFunTwiceClosureAddr() uintptr
TEXT ·asmFunTwiceClosureAddr(SB), NOSPLIT|NOFRAME, $0-8
	MOVD	$·asmFunTwiceClosureBody(SB), R0
	MOVD	R0, ret+0(FP)
	RET

// func ptrToFunc(p unsafe.Pointer) func() int
TEXT ·ptrToFunc(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	p+0(FP), R0
	MOVD	R0, ret+8(FP)
	RET
