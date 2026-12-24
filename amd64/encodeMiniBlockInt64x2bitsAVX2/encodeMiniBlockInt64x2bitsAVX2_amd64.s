//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// func encodeMiniBlockInt64x2bitsAVX2(dst *byte, src *[miniBlockSize]int64)
TEXT ·encodeMiniBlockInt64x2bitsAVX2(SB), NOSPLIT, $0-16
    MOVQ dst+0(FP), AX
    MOVQ src+8(FP), BX

    VMOVDQU 0(BX), Y8
    VMOVDQU 32(BX), Y9
    VMOVDQU 64(BX), Y10
    VMOVDQU 96(BX), Y11
    VMOVDQU 128(BX), Y12
    VMOVDQU 160(BX), Y13
    VMOVDQU 192(BX), Y14
    VMOVDQU 224(BX), Y15

    VPSLLQ $63, Y8, Y0
    VPSLLQ $63, Y9, Y1
    VPSLLQ $63, Y10, Y2
    VPSLLQ $63, Y11, Y3
    VPSLLQ $63, Y12, Y4
    VPSLLQ $63, Y13, Y5
    VPSLLQ $63, Y14, Y6
    VPSLLQ $63, Y15, Y7

    VMOVMSKPD Y0, R8
    VMOVMSKPD Y1, R9
    VMOVMSKPD Y2, R10
    VMOVMSKPD Y3, R11
    VMOVMSKPD Y4, R12
    VMOVMSKPD Y5, R13
    VMOVMSKPD Y6, R14
    VMOVMSKPD Y7, R15

    SHLQ $4, R9
    SHLQ $8, R10
    SHLQ $12, R11
    SHLQ $16, R12
    SHLQ $20, R13
    SHLQ $24, R14
    SHLQ $28, R15

    ORQ R9, R8
    ORQ R11, R10
    ORQ R13, R12
    ORQ R15, R14
    ORQ R10, R8
    ORQ R14, R12
    ORQ R12, R8

    MOVQ $0x5555555555555555, CX // 0b010101...
    PDEPQ CX, R8, CX

    VPSLLQ $62, Y8, Y8
    VPSLLQ $62, Y9, Y9
    VPSLLQ $62, Y10, Y10
    VPSLLQ $62, Y11, Y11
    VPSLLQ $62, Y12, Y12
    VPSLLQ $62, Y13, Y13
    VPSLLQ $62, Y14, Y14
    VPSLLQ $62, Y15, Y15

    VMOVMSKPD Y8, R8
    VMOVMSKPD Y9, R9
    VMOVMSKPD Y10, R10
    VMOVMSKPD Y11, R11
    VMOVMSKPD Y12, R12
    VMOVMSKPD Y13, R13
    VMOVMSKPD Y14, R14
    VMOVMSKPD Y15, R15

    SHLQ $4, R9
    SHLQ $8, R10
    SHLQ $12, R11
    SHLQ $16, R12
    SHLQ $20, R13
    SHLQ $24, R14
    SHLQ $28, R15

    ORQ R9, R8
    ORQ R11, R10
    ORQ R13, R12
    ORQ R15, R14
    ORQ R10, R8
    ORQ R14, R12
    ORQ R12, R8

    MOVQ $0xAAAAAAAAAAAAAAAA, DX // 0b101010...
    PDEPQ DX, R8, DX
    ORQ DX, CX
    MOVQ CX, (AX)
    VZEROUPPER
    RET
