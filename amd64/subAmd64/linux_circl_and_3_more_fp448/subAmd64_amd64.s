//go:build amd64 && !purego
// +build amd64,!purego

#include "textflag.h"
#include "include/df1a1dc1904d5615_fp_amd64.h"

// func subAmd64(z, x, y *Elt)
TEXT ·subAmd64(SB),NOSPLIT,$0-24
    MOVQ z+0(FP), DI
    MOVQ x+8(FP), SI
    MOVQ y+16(FP), BX
    subtraction(0(DI),0(SI),0(BX))
    RET
