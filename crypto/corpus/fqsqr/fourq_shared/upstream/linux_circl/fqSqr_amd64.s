// +build amd64,!purego

#include "include/fb354aa8d8724324_fq_amd64.h"

#define fqSqrLegacy \
    _fqSqrLeg(0(DI),0(SI))
#define fqSqrBmi2 \
    _fqSqrBmi2(0(DI),0(SI))

// func fqSqr(c, a *fq)
TEXT ·fqSqr(SB),0,$0-16
    MOVQ c+0(FP), DI
    MOVQ a+8(FP), SI
    CHECK_BMI2(LFQSQR, fqSqrLegacy, fqSqrBmi2)
    RET
