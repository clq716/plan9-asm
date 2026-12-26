// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

// Attribution: The AVX2 vectorization approach used by
// samplePolyCBD2AVX2/samplePolyCBD3AVX2/decodeAndDecompressU11AVX2/decodeAndDecompressU10AVX2
// in this file is inspired by the CRYSTALS-Kyber project: https://github.com/pq-crystals/kyber

DATA nttConsts<>+0x00(SB)/2, $3329 // q
DATA nttConsts<>+0x02(SB)/2, $3327 // qNegInv
DATA nttConsts<>+0x04(SB)/2, $1    // one
DATA nttConsts<>+0x06(SB)/2, $1353 // rr = r^2 mod q (fromMont: MontMul(x, rr) = x*r)
DATA nttConsts<>+0x08(SB)/2, $1441 // inverse NTT final scale for Montgomery acc path: 128⁻¹*r² mod q
GLOBL nttConsts<>(SB), RODATA, $10

#define qConst nttConsts<>+0x00(SB)

// Large AVX2 precomputed tables are declared and initialized in field_amd64.go:
//   ·gammaMulTable
//   ·nttTwiddleL8Precomp
//   ·nttTwiddleL4Precomp
//   ·nttTwiddleL2Precomp

// ── CBD sampling constants ────────────────────────────────────────────────────
DATA decodeU11ShufIdx<>+0x00(SB)/8, $0x0504030202010100
DATA decodeU11ShufIdx<>+0x08(SB)/8, $0x0A09090807060605
DATA decodeU11ShufIdx<>+0x10(SB)/8, $0x0807060505040403
DATA decodeU11ShufIdx<>+0x18(SB)/8, $0x0D0C0C0B0A090908
GLOBL decodeU11ShufIdx<>(SB), RODATA, $32

DATA decodeU11SrlvD<>+0x00(SB)/8, $0x0000000100000000
DATA decodeU11SrlvD<>+0x08(SB)/8, $0x0000000000000000
DATA decodeU11SrlvD<>+0x10(SB)/8, $0x0000000100000000
DATA decodeU11SrlvD<>+0x18(SB)/8, $0x0000000000000000
GLOBL decodeU11SrlvD<>(SB), RODATA, $32

DATA decodeU11SrlvQ<>+0x00(SB)/8, $0x0000000000000000
DATA decodeU11SrlvQ<>+0x08(SB)/8, $0x0000000000000002
DATA decodeU11SrlvQ<>+0x10(SB)/8, $0x0000000000000000
DATA decodeU11SrlvQ<>+0x18(SB)/8, $0x0000000000000002
GLOBL decodeU11SrlvQ<>(SB), RODATA, $32

DATA decodeU11Shift<>+0x00(SB)/8, $0x0020000100040020
DATA decodeU11Shift<>+0x08(SB)/8, $0x0004002000010008
DATA decodeU11Shift<>+0x10(SB)/8, $0x0020000100040020
DATA decodeU11Shift<>+0x18(SB)/8, $0x0004002000010008
GLOBL decodeU11Shift<>(SB), RODATA, $32

DATA decodeU11Mask<>+0x00(SB)/2, $32752 // mask for extracting 11-bit values: 0b0111111111110000
GLOBL decodeU11Mask<>(SB), RODATA, $2

// decodeAndDecompressU11AVX2 decodes and decompresses d=11 ciphertext chunks
// into ring elements. It processes 16 coefficients per AVX2 iteration.
// func decodeAndDecompressU11AVX2(dst []ringElement, c []byte)
TEXT ·decodeAndDecompressU11AVX2(SB), NOSPLIT, $32-48
	MOVQ dst_base+0(FP), AX
	MOVQ dst_len+8(FP), BX
	MOVQ c_base+24(FP), CX

	TESTQ BX, BX
	JLE decode_u11_done

	VMOVDQU decodeU11ShufIdx<>(SB), Y9
	VMOVDQU decodeU11SrlvD<>(SB), Y10
	VMOVDQU decodeU11SrlvQ<>(SB), Y11
	VMOVDQU decodeU11Shift<>(SB), Y12
	VPBROADCASTW decodeU11Mask<>(SB), Y13
	VPBROADCASTW qConst, Y14

decode_u11_ring_loop:
	MOVQ CX, SI // input pointer for this ring
	MOVQ AX, DI // output pointer for this ring
	MOVQ $15, DX

decode_u11_block_loop:
	VMOVDQU (SI), Y0
	VPERMQ $0x94, Y0, Y0
	VPSHUFB Y9, Y0, Y0
	VPSRLVD Y10, Y0, Y0
	VPSRLVQ Y11, Y0, Y0
	VPMULLW Y12, Y0, Y0
	VPSRLW $1, Y0, Y0
	VPAND Y13, Y0, Y0
	VPMULHRSW Y14, Y0, Y0
	VMOVDQU Y0, (DI)

	ADDQ $22, SI
	ADDQ $32, DI
	DECQ DX
	JNZ decode_u11_block_loop

	// Tail: copy the final 22 bytes to a zero-padded 32-byte local buffer.
	VPXOR Y1, Y1, Y1
	VMOVDQU Y1, 0(SP)
	MOVOU 330(CX), X2
	MOVOU X2, 0(SP)
	MOVL 346(CX), R8
	MOVL R8, 16(SP)
	MOVWLZX 350(CX), R8
	MOVW R8, 20(SP)

	VMOVDQU 0(SP), Y0
	VPERMQ $0x94, Y0, Y0
	VPSHUFB Y9, Y0, Y0
	VPSRLVD Y10, Y0, Y0
	VPSRLVQ Y11, Y0, Y0
	VPMULLW Y12, Y0, Y0
	VPSRLW $1, Y0, Y0
	VPAND Y13, Y0, Y0
	VPMULHRSW Y14, Y0, Y0
	VMOVDQU Y0, 480(AX)

	ADDQ $512, AX
	ADDQ $352, CX
	DECQ BX
	JNZ decode_u11_ring_loop

decode_u11_done:
	VZEROUPPER
	RET
