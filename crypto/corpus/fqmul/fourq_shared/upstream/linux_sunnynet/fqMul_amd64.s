// +build amd64,!purego

#include "include/a3b7713d8a03c732_fq_amd64.h"

#define fqMulLegacy \
    _fqMulLeg(0(DI),0(SI),0(BX))
#define fqMulBmi2 \
    _fqMulBmi2(0(DI),0(SI),0(BX))

// func fqMul(c, a, b *fq)
TEXT ·fqMul(SB),0,$0-24
    MOVQ c+0(FP), DI
    MOVQ a+8(FP), SI
    MOVQ b+16(FP), BX
    CHECK_BMI2(LFQMUL, fqMulLegacy, fqMulBmi2)
    RET
