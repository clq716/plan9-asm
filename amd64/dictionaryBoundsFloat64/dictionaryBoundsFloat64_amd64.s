//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

#define errnoIndexOutOfBounds 1

// func dictionaryBoundsFloat64(dict []float64, indexes []int32) (min, max float64, err errno)
TEXT ·dictionaryBoundsFloat64(SB), NOSPLIT, $0-72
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
    MOVSD (AX)(DI*8), X3
    MOVAPD X3, X4

    UCOMISD X3, X3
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
    VPBROADCASTQ X3, Z3 // [min...]
    VMOVDQU64 Z3, Z4    // [max...]
loopAVX512:
    VMOVDQU32 (CX)(SI*4), Y0
    VPCMPUD $1, Y2, Y0, K2
    KMOVW K2, R9
    CMPB R9, $0xFF
    JNE indexOutOfBounds
    VPGATHERDQ (AX)(Y0*8), K1, Z1
    // Keep non-NaN accumulators in SRC2 so NaN lanes preserve Z3 and Z4.
    VMINPD Z3, Z1, Z3
    VMAXPD Z4, Z1, Z4
    KMOVW R8, K1
    ADDQ $8, SI
    CMPQ SI, DI
    JNE loopAVX512

    VPERMQ $0b1110, Z3, Z0
    VPERMQ $0b1110, Z4, Z1
    VMINPD Z0, Z3, Z3
    VMAXPD Z1, Z4, Z4

    VPERMQ $1, Z3, Z0
    VPERMQ $1, Z4, Z1
    VMINPD Z0, Z3, Z3
    VMAXPD Z1, Z4, Z4

    VSHUFF64X2 $2, Z3, Z3, Z0
    VSHUFF64X2 $2, Z4, Z4, Z1
    VMINPD Z0, Z3, Z3
    VMAXPD Z1, Z4, Z4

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
    UNPCKLPD X3, X3
    MOVAPD X3, X4
    MOVAPD X3, X5
    MOVAPD X3, X6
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
    MOVSD (AX)(DI*8), X1
    MOVHPD (AX)(R8*8), X1
    MOVSD (AX)(R9*8), X7
    MOVHPD (AX)(R10*8), X7
    MOVAPD X1, X2
    MOVAPD X7, X0
    // Keep non-NaN accumulators in SRC2 so NaN lanes preserve X3..X6.
    MINPD X3, X1
    MAXPD X4, X2
    MINPD X5, X7
    MAXPD X6, X0
    MOVAPD X1, X3
    MOVAPD X2, X4
    MOVAPD X7, X5
    MOVAPD X0, X6
    ADDQ $4, SI
    CMPQ SI, R11
    JNE loopSSE2

    MINPD X5, X3
    MAXPD X6, X4
    MOVHLPS X3, X1
    MOVHLPS X4, X2
    MINSD X1, X3
    MAXSD X2, X4
    JMP test
indexOutOfBounds:
    MOVQ $errnoIndexOutOfBounds, R12
    JMP return
loop:
    MOVL (CX)(SI*4), DI
    CMPL DI, BX
    JAE indexOutOfBounds
    MOVSD (AX)(DI*8), X1
    MOVAPD X1, X2
    MINSD X3, X1
    MAXSD X4, X2
    MOVAPD X1, X3
    MOVAPD X2, X4
    INCQ SI
test:
    CMPQ SI, DX
    JNE loop
return:
    MOVSD X3, min+48(FP)
    MOVSD X4, max+56(FP)
    MOVQ R12, err+64(FP)
    RET
findNonNaN:
    INCQ SI
    CMPQ SI, DX
    JE return
    MOVL (CX)(SI*4), DI
    CMPL DI, BX
    JAE indexOutOfBounds
    MOVSD (AX)(DI*8), X1
    UCOMISD X1, X1
    JP findNonNaN
    MOVAPD X1, X3
    MOVAPD X1, X4
    CMPB ·hasAVX512VL(SB), $0
    JE initSSE2
    MOVQ DX, DI
    ANDQ $-8, DI
    CMPQ SI, DI
    JAE initSSE2
    ANDQ $-8, SI
    JMP initAVX512
