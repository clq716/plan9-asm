//go:build !safe && arm64

#include "textflag.h"


// func GetCallerSkip1() uintptr
TEXT ·GetCallerSkip1(SB),NOSPLIT|NOFRAME,$0-8
	// R29 contains the frame pointer, dereference it to skip a frame.
	MOVD (R29), R20
	MOVD 8(R20), R20
	MOVD R20, ret+0(FP)
	RET
