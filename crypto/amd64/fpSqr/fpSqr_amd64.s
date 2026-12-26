// +build amd64,!purego

#include "textflag.h"
#include "include/bd7d7a5ec1127ea2_fp_amd64.h"

// func fpSqr(c, a *fp)
TEXT ·fpSqr(SB),0,$0-16
    MOVQ a+8(FP), DI
    MOVQ $0, CX

    MOVQ 0(DI), AX
    MULQ 0(DI)
    MOVQ AX, R8
    MOVQ DX, R9

    MOVQ 0(DI), AX
    MULQ 8(DI)
    SHLQ $1, DX
    ADDQ DX, R8
    ADCQ AX, R9
    ADCQ $0, CX
    ADDQ DX, R8
    ADCQ AX, R9
    ADCQ $0, CX

    MOVQ 8(DI), AX
    MULQ 8(DI)
    SHLQ $1, DX
    SHLQ $1, AX
    ADCQ $0, DX
    ADDQ AX, R8
    ADCQ DX, R9
    ADCQ $0, CX

    SHLQ $1, CX
    BTRQ $63, R9
    ADCQ CX, R8
    ADCQ $0, R9
    _fpReduce(R8, R9)

    MOVQ c+0(FP), DI
    MOVQ R8, 0(DI)
    MOVQ R9, 8(DI)
    RET
