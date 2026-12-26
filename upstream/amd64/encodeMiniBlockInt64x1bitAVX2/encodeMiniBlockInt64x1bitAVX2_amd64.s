//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// func encodeMiniBlockInt64x1bitAVX2(dst *byte, src *[miniBlockSize]int64)
TEXT ·encodeMiniBlockInt64x1bitAVX2(SB), NOSPLIT, $0-16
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

    VPSLLQ $63, Y0, Y0
    VPSLLQ $63, Y1, Y1
    VPSLLQ $63, Y2, Y2
    VPSLLQ $63, Y3, Y3
    VPSLLQ $63, Y4, Y4
    VPSLLQ $63, Y5, Y5
    VPSLLQ $63, Y6, Y6
    VPSLLQ $63, Y7, Y7

    VMOVMSKPD Y0, R8
    VMOVMSKPD Y1, R9
    VMOVMSKPD Y2, R10
    VMOVMSKPD Y3, R11
    VMOVMSKPD Y4, R12
    VMOVMSKPD Y5, R13
    VMOVMSKPD Y6, R14
    VMOVMSKPD Y7, R15

    SHLL $4, R9
    SHLL $8, R10
    SHLL $12, R11
    SHLL $16, R12
    SHLL $20, R13
    SHLL $24, R14
    SHLL $28, R15

    ORL R9, R8
    ORL R11, R10
    ORL R13, R12
    ORL R15, R14
    ORL R10, R8
    ORL R14, R12
    ORL R12, R8

    MOVL R8, (AX)
    VZEROUPPER
    RET
