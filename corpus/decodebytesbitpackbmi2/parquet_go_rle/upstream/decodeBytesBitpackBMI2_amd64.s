//go:build !purego && (!goexperiment.simd || go1.27)

#include "textflag.h"

// Mask table for bitWidth 1..8 (bytes 0..63), followed by the trailing-group
// count floor(7 / bitWidth) for bitWidth 1..8 (bytes 64..71).
GLOBL bitMasks<>(SB), RODATA|NOPTR, $72
DATA bitMasks<>+0(SB)/8,  $0b0000000100000001000000010000000100000001000000010000000100000001
DATA bitMasks<>+8(SB)/8,  $0b0000001100000011000000110000001100000011000000110000001100000011
DATA bitMasks<>+16(SB)/8, $0b0000011100000111000001110000011100000111000001110000011100000111
DATA bitMasks<>+24(SB)/8, $0b0000111100001111000011110000111100001111000011110000111100001111
DATA bitMasks<>+32(SB)/8, $0b0001111100011111000111110001111100011111000111110001111100011111
DATA bitMasks<>+40(SB)/8, $0b0011111100111111001111110011111100111111001111110011111100111111
DATA bitMasks<>+48(SB)/8, $0b0111111101111111011111110111111101111111011111110111111101111111
DATA bitMasks<>+56(SB)/8, $0b1111111111111111111111111111111111111111111111111111111111111111
DATA bitMasks<>+64(SB)/1, $7
DATA bitMasks<>+65(SB)/1, $3
DATA bitMasks<>+66(SB)/1, $2
DATA bitMasks<>+67(SB)/1, $1
DATA bitMasks<>+68(SB)/1, $1
DATA bitMasks<>+69(SB)/1, $1
DATA bitMasks<>+70(SB)/1, $1
DATA bitMasks<>+71(SB)/1, $0

// func decodeBytesBitpackBMI2(dst, src []byte, count, bitWidth uint)
TEXT ·decodeBytesBitpackBMI2(SB), NOSPLIT, $0-64
    MOVQ dst_base+0(FP), AX
    MOVQ src_base+24(FP), BX
    MOVQ count+48(FP), CX
    MOVQ bitWidth+56(FP), DX
    SHRQ $3, CX
    JZ done
    TESTQ DX, DX
    JZ zero

    LEAQ bitMasks<>(SB), DI
    MOVBQZX 63(DI)(DX*1), R9
    MOVQ -8(DI)(DX*8), DI
    XORQ SI, SI
    MOVQ CX, R10
    SUBQ R9, CX
    JBE small_tail

    MOVQ CX, R11
    ANDQ $-2, R11
    JZ loop1_check
    LEAQ (DX)(DX*1), R12

    PCALIGN $32
loop2:
    MOVQ (BX), R8
    MOVQ (BX)(DX*1), R13
    PDEPQ DI, R8, R8
    PDEPQ DI, R13, R13
    MOVQ R8, (AX)(SI*8)
    MOVQ R13, 8(AX)(SI*8)
    ADDQ R12, BX
    ADDQ $2, SI
    CMPQ SI, R11
    JNE loop2

loop1_check:
    CMPQ SI, CX
    JE loop_done
    MOVQ (BX), R8
    PDEPQ DI, R8, R8
    MOVQ R8, (AX)(SI*8)
    ADDQ DX, BX
    INCQ SI
loop_done:
    CMPQ SI, R10
    JE done

    // The remaining R9 groups occupy 4..7 bytes at [BX, BX+R9*DX). Since the
    // loop ran at least once, total input length is >= 8 bytes, so loading the
    // final 8 bytes at BX+R9*DX-8 stays within [src_base, src_end).
    IMULQ DX, R9
    MOVQ -8(BX)(R9*1), R8
    MOVQ $8, R11
    SUBQ R9, R11
    SHLQ $3, R11
    SHRXQ R11, R8, R8
    JMP tail_decode

small_tail:
    // Total input is R10 * DX bytes (1..7 bytes). Load strictly within
    // [BX, BX+R9) using byte-bounded 1/2/4-byte loads.
    MOVQ R10, R9
    IMULQ DX, R9
    LEAQ (BX)(R9*1), R11
    XORQ R8, R8
    TESTQ $1, R9
    JZ load2
    DECQ R11
    MOVBQZX (R11), R8
load2:
    TESTQ $2, R9
    JZ load4
    SUBQ $2, R11
    SHLQ $16, R8
    MOVWQZX (R11), R12
    ORQ R12, R8
load4:
    TESTQ $4, R9
    JZ tail_decode
    SUBQ $4, R11
    SHLQ $32, R8
    MOVLQZX (R11), R12
    ORQ R12, R8

tail_decode:
    SHLQ $3, DX
tail_loop:
    PDEPQ DI, R8, R9
    MOVQ R9, (AX)(SI*8)
    SHRXQ DX, R8, R8
    INCQ SI
    CMPQ SI, R10
    JNE tail_loop
    RET

zero:
    XORQ R8, R8
    XORQ SI, SI
zero_loop:
    MOVQ R8, (AX)(SI*8)
    INCQ SI
    CMPQ SI, CX
    JNE zero_loop
done:
    RET
