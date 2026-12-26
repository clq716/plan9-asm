//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

#define blockSize 128

// -----------------------------------------------------------------------------
// 64 bits
// -----------------------------------------------------------------------------

#define deltaInt64AVX2x4(baseAddr)  \
    VMOVDQU baseAddr, Y1            \ // [0,1,2,3]
    VPERMQ $0b10010011, Y1, Y2      \ // [3,0,1,2]
    VPBLENDD $3, Y0, Y2, Y2         \ // [x,0,1,2]
    VPSUBQ Y2, Y1, Y2               \ // [0,1,2,3] - [x,0,1,2]
    VMOVDQU Y2, baseAddr            \
    VPERMQ $0b10010011, Y1, Y0

// func blockDeltaInt64AVX2(block *[blockSize]int64, lastValue int64) int64
TEXT ·blockDeltaInt64AVX2(SB), NOSPLIT, $0-24
    MOVQ block+0(FP), AX
    MOVQ 8*blockSize-8(AX), CX
    MOVQ CX, ret+16(FP)

    VPBROADCASTQ lastValue+8(FP), Y0
    XORQ SI, SI
loop:
    deltaInt64AVX2x4((AX)(SI*8))
    deltaInt64AVX2x4(32(AX)(SI*8))
    deltaInt64AVX2x4(64(AX)(SI*8))
    deltaInt64AVX2x4(96(AX)(SI*8))
    ADDQ $16, SI
    CMPQ SI, $blockSize
    JNE loop
    VZEROUPPER
    RET
