//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"
#define miniBlockSize 32

// encodeMiniBlockInt32Default is the generic implementation of the algorithm to
// pack 32 bit integers into values of a given bit width (<=32).
//
// This algorithm is much slower than the vectorized versions, but is useful
// as a reference implementation to run the tests against, and as fallback when
// the code runs on a CPU which does not support the AVX2 instruction set.
//
// func encodeMiniBlockInt32Default(dst *byte, src *[miniBlockSize]int32, bitWidth uint)
TEXT ·encodeMiniBlockInt32Default(SB), NOSPLIT, $0-24
    MOVQ dst+0(FP), AX
    MOVQ src+8(FP), BX
    MOVQ bitWidth+16(FP), R9

    XORQ DI, DI // bitOffset
    XORQ SI, SI
loop:
    MOVQ DI, CX
    MOVQ DI, DX

    ANDQ $0b11111, CX // bitOffset % 32
    SHRQ $5, DX       // bitOffset / 32

    MOVLQZX (BX)(SI*4), R8
    SHLQ CX, R8
    ORQ R8, (AX)(DX*4)

    ADDQ R9, DI
    INCQ SI
    CMPQ SI, $miniBlockSize
    JNE loop
    RET
