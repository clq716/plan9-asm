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

DATA compressEncode5Shift3<>+0x00(SB)/4, $67108865    // 0x04000001
GLOBL compressEncode5Shift3<>(SB), RODATA, $4

DATA compressEncode5SllvdIdx<>+0x00(SB)/8, $0x000000000000000c
GLOBL compressEncode5SllvdIdx<>(SB), RODATA, $8

DATA compressEncode10ShuffleIdx<>+0x00(SB)/8, $0x0a09080403020100
DATA compressEncode10ShuffleIdx<>+0x08(SB)/8, $0xffffffffffff0c0b
DATA compressEncode10ShuffleIdx<>+0x10(SB)/8, $0xffffffff0c0b0a09
DATA compressEncode10ShuffleIdx<>+0x18(SB)/8, $0x080403020100ffff
GLOBL compressEncode10ShuffleIdx<>(SB), RODATA, $32

// ringCompressAndEncode10AVX2 computes ByteEncode_10(Compress_10(f)).
//
// For each coefficient x in [0, q):
//   c = compress(x, 10) = round((1024*x)/q) mod 1024.
//
// Vector math used here:
//   t1 = high16(x * 20159)                          [approximates (16*x)/q]
//   t2 = x * 161272 = x * (20159 << 3)              [approximates (128*x)/q]
//   c  = round((t1 * 4096) / 2^15) with correction  [computes compress(x, 10)]
//
// Since 20159/2^22 ≈ 16/q in fixed-point, we can compute 1024/q via:
//   t1 ≈ (16*x)/q  =>  t1 * 64 ≈ (1024*x)/q
//
// Correction logic handles rounding and adjustment:
//   t2 - t1 checks if low bits of x * 128/q exceed threshold
//   VPANDN extracts sign bit for conditional adjustment
//
// Packing layout (4 coefficients → 5 bytes, little-endian bits):
//   byte[0] = c[0][7:0]
//   byte[1] = c[1][9:2]
//   byte[2] = c[2][9:0] (merged as c[1][1:0] | c[2][7:0])
//   byte[3] = c[3][9:4]
//   byte[4] = c[3][3:0] (upper nibble)
//
// func ringCompressAndEncode10AVX2(out []byte, f *ringElement)
TEXT ·ringCompressAndEncode10AVX2(SB), NOSPLIT, $0
	MOVQ out_base+0(FP), AX
	MOVQ f_base+24(FP), BX

	VPBROADCASTW oneConst, Y0
	VPBROADCASTW compressEncodeMulV<>(SB), Y8        // Y8 = 20159 (fixed-point approx of 16/q)
	VPSLLW $3, Y8, Y9                                // Y9 = 20159 << 3 = 161272 (fixed-point approx of 128/q)
	VPSLLW $12, Y0, Y10                              // Y10 = 4096 (shift for rounding)
	VPSLLW $10, Y0, Y11                              // Y11 = 1024
	VPSUBW Y0, Y11, Y11                              // Y11 = 1023 (10-bit mask)
	VPBROADCASTW compressEncode4Mask<>(SB), Y12      // Y12 = 0x000F (4-bit mask, used for threshold)
	VPBROADCASTQ compressEncode5SllvdIdx<>(SB), Y13	 // Y13 = 12 (bit shift distance)
	VPBROADCASTD compressEncode5Shift3<>(SB), Y14    // Y14 = 0x04000001 for MADDWD
	VMOVDQU compressEncode10ShuffleIdx<>(SB), Y15    // Y15 = shuffle indices for byte packing

	XORQ DI, DI
	XORQ CX, CX

ring_compress_encode_loop:
	CMPQ DI, $512
	JGE ring_compress_encode_done

	// Load 16 coefficients (32 bytes = 2 x int16 lanes)
	VMOVDQU (BX)(DI*1), Y0

	// Compute t2 = high16(x * 161272) ≈ (128*x)/q
	VPMULLW Y9, Y0, Y1

	// Load threshold for rounding correction
	VPADDW Y12, Y0, Y2

	// Compute t1 = high16(x * 20159) ≈ (16*x)/q; also prepare shifted x
	VPSLLW $3, Y0, Y0
	VPMULHW Y8, Y0, Y0

	// Rounding correction: detect if t2 - threshold suggests upward rounding
	VPSUBW Y2, Y1, Y2
	VPANDN Y2, Y1, Y1    // Extract sign bit
	VPSRLW $15, Y1, Y1   // Broadcast sign to all bits

	// Apply correction: subtract sign bit if needed
	VPSUBW Y1, Y0, Y0

	// Round and mask to 10 bits:
	// c = round((t1 * 4096) / 2^15) = VPMULHRSW(t1, 4096)
	VPMULHRSW Y10, Y0, Y0

	// Mask to 10 bits: c &= 0x3FF (1023)
	VPAND Y11, Y0, Y0

	// Pack bits: VPMADDWD multiplies adjacent int16 pairs and sums
	VPMADDWD Y14, Y0, Y0

	// Shift and repack for byte alignment
	VPSLLVD Y13, Y0, Y0
	VPSRLQ $12, Y0, Y0

	// Shuffle to compact 5-byte output
	VPSHUFB Y15, Y0, Y0

	// Extract high 128-bit lane and blend
	VEXTRACTI128 $1, Y0, X1
	VPBLENDW $0xE0, X1, X0, X0

	// Store 20 bytes: 16 from X0 + 4 from X1
	VMOVDQU X0, (AX)(CX*1)
	MOVL X1, 16(AX)(CX*1)

	ADDQ $32, DI
	ADDQ $20, CX
	JMP ring_compress_encode_loop

ring_compress_encode_done:
	VZEROUPPER
	RET
