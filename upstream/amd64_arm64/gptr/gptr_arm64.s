//go:build gc && (linux || darwin)

#include "textflag.h"

// func gptr() uintptr
TEXT ·gptr(SB), NOSPLIT, $0-8
	MOVD g, R0
	MOVD R0, ret+0(FP)
	RET
