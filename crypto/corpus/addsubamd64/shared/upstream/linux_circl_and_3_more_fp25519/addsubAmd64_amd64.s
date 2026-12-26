//go:build amd64 && !purego
// +build amd64,!purego

#include "textflag.h"
#include "include/7c6f87a9147b1583_fp_amd64.h"

// func addsubAmd64(x, y *Elt)
TEXT ·addsubAmd64(SB),NOSPLIT,$0-16
    MOVQ x+0(FP), DI
    MOVQ y+8(FP), SI
    addSub(0(DI),0(SI))
    RET
