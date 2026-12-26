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
#define oneConst nttConsts<>+0x04(SB)

DATA compressEncodeMulV<>+0x00(SB)/2, $20159
GLOBL compressEncodeMulV<>(SB), RODATA, $2

DATA compressEncode4Mask<>+0x00(SB)/2, $0x000F
GLOBL compressEncode4Mask<>(SB), RODATA, $2

DATA compressEncode4PermdIdx<>+0x00(SB)/8, $0x0000000400000000
DATA compressEncode4PermdIdx<>+0x08(SB)/8, $0x0000000500000001
DATA compressEncode4PermdIdx<>+0x10(SB)/8, $0x0000000600000002
DATA compressEncode4PermdIdx<>+0x18(SB)/8, $0x0000000700000003
GLOBL compressEncode4PermdIdx<>(SB), RODATA, $32

// ringCompressAndEncode4AVX2 computes ByteEncode_4(Compress_4(f)).
//
// For each coefficient x in [0, q):
//   c = compress(x, 4) = round((16*x)/q) mod 16.
//
// Vector math used here:
//   t1 = high16(x * 20159)
//   c  = round((t1 * 512) / 2^15)
//
// Since 20159/2^22 is a close fixed-point approximation of 16/q,
// this computes the same 4-bit compressed value as compress(x, 4)
// for ML-KEM input range x in [0, 3328].
//
// Packing layout matches generic implementation:
//   out[i/2] = c[2*i] | (c[2*i+1] << 4)
// for i = 0..127.
//
// func ringCompressAndEncode4AVX2(out []byte, f *ringElement)
TEXT ·ringCompressAndEncode4AVX2(SB), NOSPLIT, $0
	MOVQ out_base+0(FP), AX
	MOVQ f_base+24(FP), BX

	VPBROADCASTW oneConst, Y0
	VPSLLW $9, Y0, Y11  // Y11 = 512
	VPSLLW $12, Y0, Y12 // Y12 = 4096
	VPADDW Y0, Y12, Y12 // Y12 = 4097
	VMOVDQU  compressEncode4PermdIdx<>(SB), Y13
	VPBROADCASTW compressEncodeMulV<>(SB), Y14
	VPBROADCASTW compressEncode4Mask<>(SB), Y15
	
	XORQ DI, DI
	XORQ CX, CX

compress_encode_loop:
	CMPQ DI, $512
	JGE compress_encode_done

	// Load 64 coefficients (4 x YMM, each 16 x int16).
	VMOVDQU (BX)(DI*1), Y0
	VMOVDQU 32(BX)(DI*1), Y1
	VMOVDQU 64(BX)(DI*1), Y2
	VMOVDQU 96(BX)(DI*1), Y3

	// Per-lane compress to 4 bits:
	// 1) VPMULHW with 20159 approximates x * (16/q) in fixed-point.
	// 2) VPMULHRSW with 512 applies round-to-nearest.
	// 3) mask low nibble.
	VPMULHW Y14, Y0, Y0
	VPMULHW Y14, Y1, Y1
	VPMULHW Y14, Y2, Y2
	VPMULHW Y14, Y3, Y3
	VPMULHRSW Y11, Y0, Y0
	VPMULHRSW Y11, Y1, Y1
	VPMULHRSW Y11, Y2, Y2
	VPMULHRSW Y11, Y3, Y3
	VPAND Y15, Y0, Y0
	VPAND Y15, Y1, Y1
	VPAND Y15, Y2, Y2
	VPAND Y15, Y3, Y3

	// Pack 16-bit nibbles to bytes, then combine byte pairs as lo | (hi<<4).
	// VPMADDUBSW with 4097 does: b0*1 + b1*16 for each adjacent byte pair.
	VPACKUSWB Y1, Y0, Y0
	VPACKUSWB Y3, Y2, Y2
	VPMADDUBSW Y12, Y0, Y0
	VPMADDUBSW Y12, Y2, Y2

	// Final byte pack and lane reorder to contiguous 32-byte output block.
	VPACKUSWB Y2, Y0, Y0
	VPERMD Y0, Y13, Y0

	VMOVDQU Y0, (AX)(CX*1)

	ADDQ $128, DI
	ADDQ $32, CX
	JMP compress_encode_loop

compress_encode_done:
	VZEROUPPER
	RET
