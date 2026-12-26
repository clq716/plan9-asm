//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"
#define numMiniBlocks 4

// func blockBitWidthsInt32AVX2(bitWidths *[numMiniBlocks]byte, block *[blockSize]int32)
TEXT ·blockBitWidthsInt32AVX2(SB), NOSPLIT, $0-16
    MOVQ bitWidths+0(FP), AX
    MOVQ block+8(FP), BX

    // OR preserves the highest set bit across all unsigned values, which
    // is all that is needed to compute the mini-block's bit width.
    XORQ DI, DI
loop:
    VMOVDQU (BX), Y0
    VMOVDQU 32(BX), Y1
    VPOR 64(BX), Y0, Y0
    VPOR 96(BX), Y1, Y1
    VPOR Y1, Y0, Y0

    VEXTRACTI128 $1, Y0, X1
    VPOR X1, X0, X0
    VPSRLDQ $8, X0, X1
    VPOR X1, X0, X0

    MOVQ X0, CX
    MOVL CX, DX
    SHRQ $32, CX
    ORL CX, DX

    LZCNTL DX, DX
    NEGL DX
    ADDL $32, DX
    MOVB DX, (AX)(DI*1)

    ADDQ $128, BX
    INCQ DI
    CMPQ DI, $numMiniBlocks
    JNE loop
    VZEROUPPER
    RET
