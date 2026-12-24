//go:build !safe && amd64

#include "textflag.h"

// func GetCallerSkip1() uintptr
TEXT ·GetCallerSkip1(SB),NOSPLIT|NOFRAME,$0-8
	// BP contains the frame pointer, dereference it to skip a frame.
	MOVQ (BP), AX
	MOVQ 8(AX), AX
	MOVQ AX, ret+0(FP)
	RET
