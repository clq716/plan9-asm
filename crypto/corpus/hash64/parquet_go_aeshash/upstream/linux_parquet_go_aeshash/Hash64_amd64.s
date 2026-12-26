//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// func Hash64(value uint64, seed uintptr) uintptr
TEXT ·Hash64(SB), NOSPLIT, $0-24
    MOVQ value+0(FP), AX
    MOVQ seed+8(FP), BX

    MOVOU ·aeskeysched+0(SB), X1
    MOVOU ·aeskeysched+16(SB), X2
    MOVOU ·aeskeysched+32(SB), X3

    MOVQ BX, X0
    PINSRQ $1, AX, X0

    AESENC X1, X0
    AESENC X2, X0
    AESENC X3, X0

    MOVQ X0, ret+16(FP)
    RET
