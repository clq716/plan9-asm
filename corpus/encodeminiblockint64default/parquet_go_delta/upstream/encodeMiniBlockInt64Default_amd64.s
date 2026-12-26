//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"
#define miniBlockSize 32

// encodeMiniBlockInt64Default is the generic implementation of the algorithm to
// pack 64 bit integers into values of a given bit width (<=64).
//
// This algorithm is much slower than the vectorized versions, but is useful
// as a reference implementation to run the tests against, and as fallback when
// the code runs on a CPU which does not support the AVX2 instruction set.
//
// func encodeMiniBlockInt64Default(dst *byte, src *[miniBlockSize]int64, bitWidth uint)
TEXT ·encodeMiniBlockInt64Default(SB), NOSPLIT, $0-24
    MOVQ dst+0(FP), AX
    MOVQ src+8(FP), BX
    MOVQ bitWidth+16(FP), R10

    XORQ R11, R11 // zero
    XORQ DI, DI // bitOffset
    XORQ SI, SI
loop:
    MOVQ DI, CX
    MOVQ DI, DX

    ANDQ $0b111111, CX // bitOffset % 64
    SHRQ $6, DX        // bitOffset / 64

    MOVQ (BX)(SI*8), R8
    MOVQ R8, R9
    SHLQ CX, R8
    NEGQ CX
    ADDQ $64, CX
    SHRQ CX, R9
    CMPQ CX, $64
    CMOVQEQ R11, R9 // needed because shifting by more than 63 is undefined

    ORQ R8, 0(AX)(DX*8)
    ORQ R9, 8(AX)(DX*8)

    ADDQ R10, DI
    INCQ SI
    CMPQ SI, $miniBlockSize
    JNE loop
    RET
