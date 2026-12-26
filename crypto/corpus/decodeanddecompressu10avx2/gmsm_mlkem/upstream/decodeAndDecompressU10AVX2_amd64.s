// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

DATA decodeU10ShufIdx<>+0x00(SB)/8, $0x0403030202010100
DATA decodeU10ShufIdx<>+0x08(SB)/8, $0x0908080707060605
DATA decodeU10ShufIdx<>+0x10(SB)/8, $0x0605050404030302
DATA decodeU10ShufIdx<>+0x18(SB)/8, $0x0B0A0A0909080807
GLOBL decodeU10ShufIdx<>(SB), RODATA, $32

DATA decodeU10SllvD<>+0x00(SB)/8, $0x0000000000000004
GLOBL decodeU10SllvD<>(SB), RODATA, $8

DATA decodeU10Q1Const<>+0x00(SB)/4, $0x0D013404 // 4*q + q*2^16 
GLOBL decodeU10Q1Const<>(SB), RODATA, $4

DATA decodeU10MaskConst<>+0x00(SB)/4, $0x7FE01FF8 // mask for extracting 10-bit values: 0b01111111111000000001111111111000
GLOBL decodeU10MaskConst<>(SB), RODATA, $4

// decodeAndDecompressU10AVX2 decodes and decompresses d=10 ciphertext chunks
// into ring elements. It processes 16 coefficients per AVX2 iteration.
// func decodeAndDecompressU10AVX2(dst []ringElement, c []byte)
TEXT ·decodeAndDecompressU10AVX2(SB), NOSPLIT, $32-48
	MOVQ dst_base+0(FP), AX
	MOVQ dst_len+8(FP), BX
	MOVQ c_base+24(FP), CX

	TESTQ BX, BX
	JLE decode_u10_done

	VMOVDQU decodeU10ShufIdx<>(SB), Y9
	VPBROADCASTQ decodeU10SllvD<>(SB), Y10
	VPBROADCASTD decodeU10MaskConst<>(SB), Y11
	VPBROADCASTD decodeU10Q1Const<>(SB), Y12

decode_u10_ring_loop:
	MOVQ CX, SI // input pointer for this ring
	MOVQ AX, DI // output pointer for this ring
	MOVQ $15, DX

decode_u10_block_loop:
	VMOVDQU (SI), Y0
	VPERMQ $0x94, Y0, Y0
	VPSHUFB Y9, Y0, Y0
	VPSLLVD Y10, Y0, Y0
	VPSRLW $1, Y0, Y0
	VPAND Y11, Y0, Y0
	VPMULHRSW Y12, Y0, Y0
	VMOVDQU Y0, (DI)

	ADDQ $20, SI
	ADDQ $32, DI
	DECQ DX
	JNZ decode_u10_block_loop

	// Tail: copy the final 20 bytes to a zero-padded 32-byte local buffer.
	VPXOR Y1, Y1, Y1
	VMOVDQU Y1, 0(SP)
	MOVOU 300(CX), X2
	MOVOU X2, 0(SP)
	MOVL 316(CX), R8
	MOVL R8, 16(SP)

	VMOVDQU 0(SP), Y0
	VPERMQ $0x94, Y0, Y0
	VPSHUFB Y9, Y0, Y0
	VPSLLVD Y10, Y0, Y0
	VPSRLW $1, Y0, Y0
	VPAND Y11, Y0, Y0
	VPMULHRSW Y12, Y0, Y0
	VMOVDQU Y0, 480(AX)

	ADDQ $512, AX
	ADDQ $320, CX
	DECQ BX
	JNZ decode_u10_ring_loop

decode_u10_done:
	VZEROUPPER
	RET
