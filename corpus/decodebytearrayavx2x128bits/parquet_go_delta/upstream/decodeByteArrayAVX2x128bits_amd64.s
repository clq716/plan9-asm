//go:build !purego && (!goexperiment.simd || go1.27)

#include "funcdata.h"
#include "textflag.h"

// func decodeByteArrayAVX2x128bits(dst, src []byte, prefix, suffix []int32) int
TEXT ·decodeByteArrayAVX2x128bits(SB), NOSPLIT, $0-104
    MOVQ dst_base+0(FP), AX
    MOVQ src_base+24(FP), BX
    MOVQ prefix_base+48(FP), CX
    MOVQ suffix_base+72(FP), DX
    MOVQ suffix_len+80(FP), DI

    XORQ SI, SI
    XORQ R8, R8
    XORQ R9, R9
    VPXOR X0, X0, X0

    JMP test
loop:
    MOVLQZX (CX)(SI*4), R8 // prefix length
    MOVLQZX (DX)(SI*4), R9 // suffix length

    VMOVDQU (BX), X1
    VMOVDQU X0, (AX)
    VMOVDQU X1, (AX)(R8*1)
    VMOVDQU (AX), X0

    ADDQ R9, R8
    LEAQ (AX)(R8*1), AX
    LEAQ (BX)(R9*1), BX
    INCQ SI
test:
    CMPQ SI, DI
    JNE loop
    MOVQ dst_base+0(FP), BX
    SUBQ BX, AX
    MOVQ AX, ret+96(FP)
    VZEROUPPER
    RET
