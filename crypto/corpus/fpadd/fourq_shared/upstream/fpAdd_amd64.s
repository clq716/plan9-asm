// +build amd64,!purego

#include "textflag.h"
#include "include/bd7d7a5ec1127ea2_fp_amd64.h"

// func fpAdd(c, a, b *fp)
TEXT ·fpAdd(SB),0,$0-24
    MOVQ c+0(FP), DI
    MOVQ a+8(FP), SI
    MOVQ b+16(FP), BX
    _fpAdd(0(DI), 0(SI), 0(BX))
    RET
