//go:build amd64 && !purego
// +build amd64,!purego

#include "textflag.h"
#include "include/df1a1dc1904d5615_fp_amd64.h"

// func cswapAmd64(x, y *Elt, n uint)
TEXT ·cswapAmd64(SB),NOSPLIT,$0-24
    MOVQ x+0(FP), DI
    MOVQ y+8(FP), SI
    MOVQ n+16(FP), BX
    cswap(0(DI),0(SI),BX)
    RET
