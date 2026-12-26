// +build amd64,!purego

#include "textflag.h"
#include "include/bd7d7a5ec1127ea2_fp_amd64.h"

// func fpHlf(c, a *fp)
TEXT ·fpHlf(SB),0,$0-16
	MOVQ a+8(FP), DI
    MOVQ 0(DI), AX
    MOVQ 8(DI), BX

	SHLQ $1, BX
	SHRQ $1, AX, BX
	SHRQ $1, BX, AX
	SHRQ $1, BX

	MOVQ c+0(FP), DI
    MOVQ AX, 0(DI)
    MOVQ BX, 8(DI)
	RET
