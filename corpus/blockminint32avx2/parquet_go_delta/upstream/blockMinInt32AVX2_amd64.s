//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// func blockMinInt32AVX2(block *[blockSize]int32) int32
TEXT ·blockMinInt32AVX2(SB), NOSPLIT, $0-12
    MOVQ block+0(FP), AX
    VPBROADCASTD (AX), Y15

    VPMINSD 0(AX), Y15, Y0
    VPMINSD 32(AX), Y15, Y1
    VPMINSD 64(AX), Y15, Y2
    VPMINSD 96(AX), Y15, Y3
    VPMINSD 128(AX), Y15, Y4
    VPMINSD 160(AX), Y15, Y5
    VPMINSD 192(AX), Y15, Y6
    VPMINSD 224(AX), Y15, Y7
    VPMINSD 256(AX), Y15, Y8
    VPMINSD 288(AX), Y15, Y9
    VPMINSD 320(AX), Y15, Y10
    VPMINSD 352(AX), Y15, Y11
    VPMINSD 384(AX), Y15, Y12
    VPMINSD 416(AX), Y15, Y13
    VPMINSD 448(AX), Y15, Y14
    VPMINSD 480(AX), Y15, Y15

    VPMINSD Y1, Y0, Y0
    VPMINSD Y3, Y2, Y2
    VPMINSD Y5, Y4, Y4
    VPMINSD Y7, Y6, Y6
    VPMINSD Y9, Y8, Y8
    VPMINSD Y11, Y10, Y10
    VPMINSD Y13, Y12, Y12
    VPMINSD Y15, Y14, Y14

    VPMINSD Y2, Y0, Y0
    VPMINSD Y6, Y4, Y4
    VPMINSD Y10, Y8, Y8
    VPMINSD Y14, Y12, Y12

    VPMINSD Y4, Y0, Y0
    VPMINSD Y12, Y8, Y8

    VPMINSD Y8, Y0, Y0

    VPERM2I128 $1, Y0, Y0, Y1
    VPMINSD Y1, Y0, Y0

    VPSHUFD $0b00011011, Y0, Y1
    VPMINSD Y1, Y0, Y0
    VZEROUPPER

    MOVQ X0, CX
    MOVL CX, BX
    SHRQ $32, CX
    CMPL CX, BX
    CMOVLLT CX, BX
    MOVL BX, ret+8(FP)
    RET
