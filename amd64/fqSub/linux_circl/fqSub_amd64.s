// +build amd64,!purego

#include "include/fb354aa8d8724324_fq_amd64.h"

// func fqSub(c, a, b *fq)
TEXT ·fqSub(SB),0,$0-24
    MOVQ c+0(FP), DI
    MOVQ a+8(FP), SI
    MOVQ b+16(FP), BX
    _fqSub(0(DI), 0(SI), 0(BX))
    RET
