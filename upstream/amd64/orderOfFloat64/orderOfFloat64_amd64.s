//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

#define UNDEFINED 0
#define ASCENDING 1
#define DESCENDING -1

DATA shift1x64<>+0(SB)/4, $1
DATA shift1x64<>+8(SB)/4, $2
DATA shift1x64<>+16(SB)/4, $3
DATA shift1x64<>+24(SB)/4, $4
DATA shift1x64<>+32(SB)/4, $5
DATA shift1x64<>+40(SB)/4, $6
DATA shift1x64<>+48(SB)/4, $7
DATA shift1x64<>+56(SB)/4, $7
GLOBL shift1x64<>(SB), RODATA|NOPTR, $64

// func orderOfFloat64(data []uint64) int
TEXT ·orderOfFloat64(SB), NOSPLIT, $-32
    MOVQ data_base+0(FP), R8
    MOVQ data_len+8(FP), R9
    XORQ SI, SI
    XORQ DI, DI

    CMPQ R9, $2
    JB undefined

    CMPB ·hasAVX512VL(SB), $0
    JE test

    CMPQ R9, $8
    JB test

    XORQ DX, DX
    MOVQ R9, AX
    SHRQ $3, AX
    SHLQ $3, AX
    MOVQ $7, CX
    IDIVQ CX
    IMULQ $7, AX
    DECQ R9

    VMOVDQU64 shift1x64<>(SB), Z2
    KXORB K2, K2, K2
testAscending7:
    VMOVDQU64 (R8)(SI*8), Z0
    VMOVDQU64 Z2, Z1
    VPERMI2Q Z0, Z0, Z1
    VCMPPD $2, Z1, Z0, K1
    KORTESTB K2, K1
    JNC testDescending7
    ADDQ $7, SI
    CMPQ SI, AX
    JNE testAscending7
    VZEROUPPER
    JMP testAscending
testDescending7:
    VMOVDQU64 (R8)(DI*8), Z0
    VMOVDQU64 Z2, Z1
    VPERMI2Q Z0, Z0, Z1
    VCMPPD $5, Z1, Z0, K1
    KORTESTB K2, K1
    JNC undefined7
    ADDQ $7, DI
    CMPQ DI, AX
    JNE testDescending7
    VZEROUPPER
    JMP testDescending

test:
    DECQ R9
testAscending:
    CMPQ SI, R9
    JAE ascending
    MOVQ (R8)(SI*8), BX
    MOVQ 8(R8)(SI*8), DX
    INCQ SI
    MOVQ BX, X0
    MOVQ DX, X1
    UCOMISD X1, X0
    JBE testAscending
    JMP testDescending
ascending:
    MOVQ $ASCENDING, ret+24(FP)
    RET
testDescending:
    CMPQ DI, R9
    JAE descending
    MOVQ (R8)(DI*8), BX
    MOVQ 8(R8)(DI*8), DX
    INCQ DI
    MOVQ BX, X0
    MOVQ DX, X1
    UCOMISD X1, X0
    JAE testDescending
    JMP undefined
descending:
    MOVQ $DESCENDING, ret+24(FP)
    RET
undefined7:
    VZEROUPPER
undefined:
    MOVQ $UNDEFINED, ret+24(FP)
    RET
