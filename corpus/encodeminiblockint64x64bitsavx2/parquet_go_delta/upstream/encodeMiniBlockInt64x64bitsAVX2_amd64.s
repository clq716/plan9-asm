//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// func encodeMiniBlockInt64x64bitsAVX2(dst *byte, src *[miniBlockSize]int64)
TEXT ·encodeMiniBlockInt64x64bitsAVX2(SB), NOSPLIT, $0-16
    MOVQ dst+0(FP), AX
    MOVQ src+8(FP), BX
    VMOVDQU 0(BX), Y0
    VMOVDQU 32(BX), Y1
    VMOVDQU 64(BX), Y2
    VMOVDQU 96(BX), Y3
    VMOVDQU 128(BX), Y4
    VMOVDQU 160(BX), Y5
    VMOVDQU 192(BX), Y6
    VMOVDQU 224(BX), Y7
    VMOVDQU Y0, 0(AX)
    VMOVDQU Y1, 32(AX)
    VMOVDQU Y2, 64(AX)
    VMOVDQU Y3, 96(AX)
    VMOVDQU Y4, 128(AX)
    VMOVDQU Y5, 160(AX)
    VMOVDQU Y6, 192(AX)
    VMOVDQU Y7, 224(AX)
    VZEROUPPER
    RET
