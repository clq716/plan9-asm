//go:build amd64 && !purego
// +build amd64,!purego

#include "textflag.h"
#include "include/df1a1dc1904d5615_fp_amd64.h"

// func addsubAmd64(x, y *Elt)
TEXT ·addsubAmd64(SB),NOSPLIT,$0-16
    MOVQ x+0(FP), DI
    MOVQ y+8(FP), SI
    addSub(0(DI),0(SI))
    RET
