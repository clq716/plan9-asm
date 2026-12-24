//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// asmdecl treats a trailing D as an 8-byte operand. VPBROADCASTL is
// VPBROADCASTD, so a 4-byte stack slot still type-checks.
#define VPBROADCASTL(src, dst) VPBROADCASTD src, dst

#define blockSize 128

// -----------------------------------------------------------------------------
// 32 bits
// -----------------------------------------------------------------------------

#define deltaInt32AVX2x8(baseAddr) \
    VMOVDQU baseAddr, Y1    \ // [0,1,2,3,4,5,6,7]
    VPERMD Y1, Y3, Y2       \ // [7,0,1,2,3,4,5,6]
    VPBLENDD $1, Y0, Y2, Y2 \ // [x,0,1,2,3,4,5,6]
    VPSUBD Y2, Y1, Y2       \ // [0,1,2,...] - [x,0,1,...]
    VMOVDQU Y2, baseAddr    \
    VPERMD Y1, Y3, Y0

// func blockDeltaInt32AVX2(block *[blockSize]int32, lastValue int32) int32
TEXT ·blockDeltaInt32AVX2(SB), NOSPLIT, $0-20
    MOVQ block+0(FP), AX
    MOVL 4*blockSize-4(AX), CX
    MOVL CX, ret+16(FP)

    VPBROADCASTL(lastValue+8(FP), Y0)
    VMOVDQU ·rotateLeft32(SB), Y3

    XORQ SI, SI
loop:
    deltaInt32AVX2x8(0(AX)(SI*4))
    deltaInt32AVX2x8(32(AX)(SI*4))
    deltaInt32AVX2x8(64(AX)(SI*4))
    deltaInt32AVX2x8(96(AX)(SI*4))
    ADDQ $32, SI
    CMPQ SI, $blockSize
    JNE loop
    VZEROUPPER
    RET
