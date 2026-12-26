// +build amd64,!purego

#include "textflag.h"
#include "include/bd7d7a5ec1127ea2_fp_amd64.h"

// func fpMul(c, a, b *fp)
TEXT ·fpMul(SB),0,$0-24
    MOVQ a+8(FP), DI
    MOVQ b+16(FP), SI
    _fpMulLeg(R10, R9, R8, 0(DI), 0(SI))
    SHLQ $1, R10
    BTRQ $63, R9
    ADCQ R10, R8
    ADCQ  $0, R9
    _fpReduce(R8, R9)

    MOVQ c+0(FP), DI
    MOVQ R8, 0(DI)
    MOVQ R9, 8(DI)
    RET
