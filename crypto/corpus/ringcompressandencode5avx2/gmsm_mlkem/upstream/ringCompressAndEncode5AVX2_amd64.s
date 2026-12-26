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

DATA compressEncode5Mask<>+0x00(SB)/2, $0x001F
GLOBL compressEncode5Mask<>(SB), RODATA, $2

DATA compressEncode5Shift3<>+0x00(SB)/4, $67108865    // 0x04000001
GLOBL compressEncode5Shift3<>(SB), RODATA, $4

DATA compressEncode5SllvdIdx<>+0x00(SB)/8, $0x000000000000000c
GLOBL compressEncode5SllvdIdx<>(SB), RODATA, $8

DATA compressEncode5ShuffleIdx<>+0x00(SB)/8, $0xffffff0403020100
DATA compressEncode5ShuffleIdx<>+0x08(SB)/8, $0xff0c0b0a0908ffff
DATA compressEncode5ShuffleIdx<>+0x10(SB)/8, $0x020100ff0c0b0a09
DATA compressEncode5ShuffleIdx<>+0x18(SB)/8, $0x08ffffffffff0403
GLOBL compressEncode5ShuffleIdx<>(SB), RODATA, $32

// ringCompressAndEncode5AVX2 computes ByteEncode_5(Compress_5(f)).
//
// For each coefficient x in [0, q):
//   c = compress(x, 5) = round((32*x)/q) mod 32.
//
// Vector math used here:
//   t1 = high16(x * 20159)
//   c  = round((t1 * 1024) / 2^15)
//
// Since 20159/2^21 is a close fixed-point approximation of 32/q,
// this computes the same 5-bit compressed value as compress(x, 5)
// for ML-KEM input range x in [0, 3328].
//
// Packing strategy (32 coefficients -> 20 bytes per loop):
// 1) VPACKUSWB: pack 16-bit c values to bytes.
// 2) VPMADDUBSW with 8193: combine adjacent pairs as c0 + (c1 << 5).
// 3) VPMADDWD with 0x04000001: merge 10-bit pairs into 20-bit groups.
// 4) VPSLLVD/VPSRLVQ + VPSHUFB: align and compact bit fields.
// 5) VPBLENDVB + stores: emit contiguous 20-byte block.
//
// Output layout matches generic ByteEncode_5:
//   every 8 compressed coefficients are serialized into 5 bytes,
//   little-endian bit order within each byte.
TEXT ·ringCompressAndEncode5AVX2(SB), NOSPLIT, $0
	MOVQ out_base+0(FP), AX
	MOVQ f_base+24(FP), BX

	VPBROADCASTW oneConst, Y0
	VPBROADCASTW compressEncodeMulV<>(SB), Y9    // Y9 = 20159 (fixed-point approx of 16/q)
	VPSLLW $10, Y0, Y10  // Y10 = 1024 (shift for rounding)
	VPSLLW $13, Y0, Y11  // Y11 = 8192
	VPADDW Y0, Y11, Y11  // Y11 = 8193 = (32<<8)+1 for MADDUBSW
	VPBROADCASTD compressEncode5Shift3<>(SB), Y12 // Y12 = 0x04000001 for MADDWD
	VPBROADCASTW compressEncode5Mask<>(SB), Y13  // Y13 = 0x001F (5-bit mask)
	VPBROADCASTQ compressEncode5SllvdIdx<>(SB), Y14 // Y14 = 12
	VMOVDQU compressEncode5ShuffleIdx<>(SB), Y15   // Y15 = shuffle indices

	XORQ DI, DI  // coefficient index
	XORQ CX, CX  // output byte index

ring_compress_encode_loop:
	CMPQ DI, $512
	JGE ring_compress_encode_done

	// Load 32 coefficients (2 YMM registers, 16 int16 each)
	VMOVDQU (BX)(DI*1), Y0
	VMOVDQU 32(BX)(DI*1), Y1

	// Compress to 5 bits: c = round((32*x)/q) & 0x1F
	// Step 1: VPMULHW approximates (16*x)/q
	VPMULHW Y9, Y0, Y0
	VPMULHW Y9, Y1, Y1
	
	// Step 2: VPMULHRSW applies rounding: round((t1*1024)/2^15)
	VPMULHRSW Y10, Y0, Y0
	VPMULHRSW Y10, Y1, Y1
	
	// Step 3: Mask to 5 bits
	VPAND Y13, Y0, Y0
	VPAND Y13, Y1, Y1
	
	// Pack 16-bit compressed values to bytes: 16 x int16 -> 16 x uint8
	VPACKUSWB Y1, Y0, Y0
	
	// Packing step: combine byte pairs as (b0 + b1*32) in int16
	// VPMADDUBSW Y11, Y0, Y0 where Y11 = (32<<8)+1
	// produces: word = byte[0]*1 + byte[1]*32
	VPMADDUBSW Y11, Y0, Y0
	
	// Now Y0 contains 8 x int16 values with 5-bit nibbles interleaved
	// Need to multiply with shift3 and do bit manipulations
	// Key step: VPMADDWD multiplies adjacent 16-bit pairs
	// According to Intel doc: VPMADDWD reg1, reg2 -> result[i] = reg2[2i]*reg1[2i] + reg2[2i+1]*reg1[2i+1]
	VPMADDWD Y12, Y0, Y0
	
	// Y0 now contains 4 x int32 values
	// Apply variable shifts: SLL by 12, then SRL by 12 (on 64-bit chunks)
	VPSLLVD Y14, Y0, Y0
	VPSRLVQ Y14, Y0, Y0
	
	// Now Y0 should contain the bit-packed result
	// Extract and shuffle: VPSHUFB with lookup table
	VPSHUFB Y15, Y0, Y0
	
	// Split into lower and upper 128-bit halves
	VEXTRACTI128 $1, Y0, X1
	
	// Blend the two 128-bit halves using shufbidx as mask
	// VPBLENDVB selects bytes from X1 (if mask bit=1) or X0 (if mask bit=0)
	VPBLENDVB X15, X1, X0, X0
	
	// Store 20 bytes: 16 from X0 + 4 from X1
	VMOVDQU X0, (AX)(CX*1)
	MOVL X1, 16(AX)(CX*1)
	
	ADDQ $64, DI
	ADDQ $20, CX
	JMP ring_compress_encode_loop

ring_compress_encode_done:
	VZEROUPPER
	RET
