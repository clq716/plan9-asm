//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

#define errnoIndexOutOfBounds 1

// func dictionaryBoundsFloat32(dict []float32, indexes []int32) (min, max float32, err errno)
TEXT ·dictionaryBoundsFloat32(SB), NOSPLIT, $0-64
    MOVQ dict_base+0(FP), AX
    MOVQ dict_len+8(FP), BX

    MOVQ indexes_base+24(FP), CX
    MOVQ indexes_len+32(FP), DX

    PXOR X3, X3   // min
    PXOR X4, X4   // max
    XORQ R12, R12 // err
    XORQ SI, SI

    CMPQ DX, $0
    JE return

    MOVL (CX), DI
    CMPL DI, BX
    JAE indexOutOfBounds
    MOVSS (AX)(DI*4), X3
    MOVAPS X3, X4

    UCOMISS X3, X3
    JP findNonNaN

    CMPQ DX, $8
    JB initSSE2

    CMPB ·hasAVX512VL(SB), $0
    JE initSSE2

    MOVQ DX, DI
    ANDQ $-8, DI
initAVX512:
    MOVQ $0xFFFF, R8
    KMOVW R8, K1

    VPBROADCASTD BX, Y2 // [len(dict)...]
    VPBROADCASTD X3, Y3 // [min...]
    VMOVDQU32 Y3, Y4    // [max...]
loopAVX512:
    VMOVDQU32 (CX)(SI*4), Y0
    VPCMPUD $1, Y2, Y0, K2
    KMOVW K2, R9
    CMPB R9, $0xFF
    JNE indexOutOfBounds
    VPGATHERDD (AX)(Y0*4), K1, Y1
    // Keep non-NaN accumulators in SRC2 so NaN lanes preserve Y3 and Y4.
    VMINPS Y3, Y1, Y3
    VMAXPS Y4, Y1, Y4
    KMOVW R8, K1
    ADDQ $8, SI
    CMPQ SI, DI
    JNE loopAVX512

    VPERM2I128 $1, Y3, Y3, Y0
    VPERM2I128 $1, Y4, Y4, Y1
    VMINPS Y0, Y3, Y3
    VMAXPS Y1, Y4, Y4

    VPSHUFD $0b1110, Y3, Y0
    VPSHUFD $0b1110, Y4, Y1
    VMINPS Y0, Y3, Y3
    VMAXPS Y1, Y4, Y4

    VPSHUFD $1, Y3, Y0
    VPSHUFD $1, Y4, Y1
    VMINPS Y0, Y3, Y3
    VMAXPS Y1, Y4, Y4

    VZEROUPPER
    JMP test
    PCALIGN $32
initSSE2:
    INCQ SI
    MOVQ DX, R11
    SUBQ SI, R11
    CMPQ R11, $4
    JB test
    ANDQ $-4, R11
    ADDQ SI, R11
    SHUFPS $0, X3, X3
    MOVAPS X3, X4
    PCALIGN $16
loopSSE2:
    MOVL (CX)(SI*4), DI
    MOVL 4(CX)(SI*4), R8
    MOVL 8(CX)(SI*4), R9
    MOVL 12(CX)(SI*4), R10
    CMPL DI, BX
    JAE indexOutOfBounds
    CMPL R8, BX
    JAE indexOutOfBounds
    CMPL R9, BX
    JAE indexOutOfBounds
    CMPL R10, BX
    JAE indexOutOfBounds
    MOVSS (AX)(DI*4), X1
    MOVSS (AX)(R8*4), X2
    UNPCKLPS X2, X1
    MOVSS (AX)(R9*4), X5
    MOVSS (AX)(R10*4), X6
    UNPCKLPS X6, X5
    MOVLHPS X5, X1
    MOVAPS X1, X2
    // Keep non-NaN accumulators in SRC2 so NaN lanes preserve X3 and X4.
    MINPS X3, X1
    MAXPS X4, X2
    MOVAPS X1, X3
    MOVAPS X2, X4
    ADDQ $4, SI
    CMPQ SI, R11
    JNE loopSSE2

    MOVHLPS X3, X1
    MOVHLPS X4, X2
    MINPS X1, X3
    MAXPS X2, X4
    PSHUFD $1, X3, X1
    PSHUFD $1, X4, X2
    MINSS X1, X3
    MAXSS X2, X4
    JMP test
indexOutOfBounds:
    MOVQ $errnoIndexOutOfBounds, R12
    JMP return
loop:
    MOVL (CX)(SI*4), DI
    CMPL DI, BX
    JAE indexOutOfBounds
    MOVSS (AX)(DI*4), X1
    MOVAPS X1, X2
    MINSS X3, X1
    MAXSS X4, X2
    MOVAPS X1, X3
    MOVAPS X2, X4
    INCQ SI
test:
    CMPQ SI, DX
    JNE loop
return:
    MOVSS X3, min+48(FP)
    MOVSS X4, max+52(FP)
    MOVQ R12, err+56(FP)
    RET
findNonNaN:
    INCQ SI
    CMPQ SI, DX
    JE return
    MOVL (CX)(SI*4), DI
    CMPL DI, BX
    JAE indexOutOfBounds
    MOVSS (AX)(DI*4), X1
    UCOMISS X1, X1
    JP findNonNaN
    MOVAPS X1, X3
    MOVAPS X1, X4
    CMPB ·hasAVX512VL(SB), $0
    JE initSSE2
    MOVQ DX, DI
    ANDQ $-8, DI
    CMPQ SI, DI
    JAE initSSE2
    ANDQ $-8, SI
    JMP initAVX512
