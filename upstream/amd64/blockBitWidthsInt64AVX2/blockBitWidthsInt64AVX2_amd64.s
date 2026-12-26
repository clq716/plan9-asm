//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"
#define numMiniBlocks 4

// func blockBitWidthsInt64AVX2(bitWidths *[numMiniBlocks]byte, block *[blockSize]int64)
TEXT ·blockBitWidthsInt64AVX2(SB), NOSPLIT, $0-16
    MOVQ bitWidths+0(FP), AX
    MOVQ block+8(FP), BX

    XORQ DI, DI
loop:
    // OR preserves the highest set bit of the unsigned maximum.
    VMOVDQU (BX), Y0
    VPOR 32(BX), Y0, Y0
    VPOR 64(BX), Y0, Y0
    VPOR 96(BX), Y0, Y0
    VPOR 128(BX), Y0, Y0
    VPOR 160(BX), Y0, Y0
    VPOR 192(BX), Y0, Y0
    VPOR 224(BX), Y0, Y0

    VEXTRACTI128 $1, Y0, X1
    VPOR X1, X0, X0
    MOVQ X0, CX
    VPEXTRQ $1, X0, DX
    ORQ CX, DX

    LZCNTQ DX, DX
    NEGQ DX
    ADDQ $64, DX
    MOVB DX, (AX)(DI*1)

    ADDQ $256, BX
    INCQ DI
    CMPQ DI, $numMiniBlocks
    JNE loop
    VZEROUPPER
    RET
