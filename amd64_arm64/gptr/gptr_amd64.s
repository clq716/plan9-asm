//go:build gc && (linux || darwin)

#include "textflag.h"

// func gptr() uintptr
TEXT ·gptr(SB), NOSPLIT, $0-8
	MOVQ (TLS), AX
	MOVQ AX, ret+0(FP)
	RET
