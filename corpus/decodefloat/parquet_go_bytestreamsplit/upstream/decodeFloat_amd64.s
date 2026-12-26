 //go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// func decodeFloat(dst, src []byte)
TEXT ·decodeFloat(SB), NOSPLIT, $0-48
    MOVQ dst_base+0(FP), AX
    MOVQ dst_len+8(FP), BX
    MOVQ src_base+24(FP), DX

    MOVQ AX, CX
    ADDQ BX, CX // end
    SHRQ $2, BX // len

    CMPQ BX, $0
    JE done

    CMPB ·decodeFloatHasAVX2(SB), $0
    JE loop1x4

    CMPQ BX, $8
    JB loop1x4

    MOVQ CX, DI
    SUBQ AX, DI
    SHRQ $5, DI
    SHLQ $5, DI
    ADDQ AX, DI

    MOVQ $0xFFFFFFFF, SI
    MOVQ BX, X5
    MOVQ SI, X6
    VMOVDQU shuffle8x4<>(SB), Y0
    VPBROADCASTD X5, Y2
    VPBROADCASTD X6, Y3
    VPMULLD scale8x4<>(SB), Y2, Y2
    VPADDD offset8x4<>(SB), Y2, Y2
    VMOVDQU Y3, Y4
loop8x4:
    VPGATHERDD Y4, (DX)(Y2*1), Y1
    VPSHUFB Y0, Y1, Y1
    VMOVDQU Y1, (AX)
    VMOVDQU Y3, Y4

    ADDQ $32, AX
    ADDQ $8, DX
    CMPQ AX, DI
    JNE loop8x4
    VZEROUPPER

    CMPQ AX, CX
    JE done
loop1x4:
    MOVQ DX, DI
    MOVBLZX (DI), R8
    ADDQ BX, DI
    MOVBLZX (DI), R9
    ADDQ BX, DI
    MOVBLZX (DI), R10
    ADDQ BX, DI
    MOVBLZX (DI), R11

    SHLL $8, R9
    SHLL $16, R10
    SHLL $24, R11

    ORL R9, R8
    ORL R10, R8
    ORL R11, R8

    MOVL R8, (AX)

    ADDQ $4, AX
    INCQ DX
    CMPQ AX, CX
    JB loop1x4
done:
    RET

GLOBL scale8x4<>(SB), RODATA|NOPTR, $32
DATA scale8x4<>+0(SB)/4,  $0
DATA scale8x4<>+4(SB)/4,  $1
DATA scale8x4<>+8(SB)/4,  $2
DATA scale8x4<>+12(SB)/4, $3
DATA scale8x4<>+16(SB)/4, $0
DATA scale8x4<>+20(SB)/4, $1
DATA scale8x4<>+24(SB)/4, $2
DATA scale8x4<>+28(SB)/4, $3

GLOBL offset8x4<>(SB), RODATA|NOPTR, $32
DATA offset8x4<>+0(SB)/4,  $0
DATA offset8x4<>+4(SB)/4,  $0
DATA offset8x4<>+8(SB)/4,  $0
DATA offset8x4<>+12(SB)/4, $0
DATA offset8x4<>+16(SB)/4, $4
DATA offset8x4<>+20(SB)/4, $4
DATA offset8x4<>+24(SB)/4, $4
DATA offset8x4<>+28(SB)/4, $4

GLOBL shuffle8x4<>(SB), RODATA|NOPTR, $32
DATA shuffle8x4<>+0(SB)/4,  $0x0C080400
DATA shuffle8x4<>+4(SB)/4,  $0x0D090501
DATA shuffle8x4<>+8(SB)/4,  $0x0E0A0602
DATA shuffle8x4<>+12(SB)/4, $0x0F0B0703
DATA shuffle8x4<>+16(SB)/4, $0x0C080400
DATA shuffle8x4<>+20(SB)/4, $0x0D090501
DATA shuffle8x4<>+24(SB)/4, $0x0E0A0602
DATA shuffle8x4<>+28(SB)/4, $0x0F0B0703
