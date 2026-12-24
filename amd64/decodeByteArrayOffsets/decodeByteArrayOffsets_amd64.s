//go:build !purego && (!goexperiment.simd || go1.27)

#include "funcdata.h"
#include "textflag.h"

// func decodeByteArrayOffsets(offsets []uint32, prefix, suffix []int32)
TEXT ·decodeByteArrayOffsets(SB), NOSPLIT, $0-72
    MOVQ offsets_base+0(FP), AX
    MOVQ prefix_base+24(FP), BX
    MOVQ suffix_base+48(FP), CX
    MOVQ suffix_len+56(FP), DX

    XORQ SI, SI
    XORQ R10, R10
    JMP test
loop:
    MOVL (BX)(SI*4), R8
    MOVL (CX)(SI*4), R9
    MOVL R10, (AX)(SI*4)
    ADDL R8, R10
    ADDL R9, R10
    INCQ SI
test:
    CMPQ SI, DX
    JNE loop
    MOVL R10, (AX)(SI*4)
    RET
