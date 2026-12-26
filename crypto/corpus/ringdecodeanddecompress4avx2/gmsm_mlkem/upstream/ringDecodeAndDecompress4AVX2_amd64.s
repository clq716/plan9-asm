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

DATA decompressDecode4Mask<>+0x00(SB)/4, $0x00F0000F
GLOBL decompressDecode4Mask<>(SB), RODATA, $4

DATA decompressDecode4Shift<>+0x00(SB)/4, $0x800800
GLOBL decompressDecode4Shift<>(SB), RODATA, $4

DATA decompressDecode4ShufbIdx<>+0x00(SB)/8, $0x0101010100000000
DATA decompressDecode4ShufbIdx<>+0x08(SB)/8, $0x0303030302020202
DATA decompressDecode4ShufbIdx<>+0x10(SB)/8, $0x0505050504040404
DATA decompressDecode4ShufbIdx<>+0x18(SB)/8, $0x0707070706060606
GLOBL decompressDecode4ShufbIdx<>(SB), RODATA, $32

// ringDecodeAndDecompress4AVX2 computes Decompress_4(ByteDecode_4(b)).
//
// Each input byte packs two 4-bit values:
//   c0 = byte & 0x0f
//   c1 = byte >> 4
// and each nibble is expanded with:
//   decompress(c, 4) = round((c * q) / 16).
//
// Vector strategy (32 input bytes -> 64 output coefficients per loop):
// 1) Load 32 packed bytes and split them into low/high 128-bit lanes.
// 2) VPSHUFB duplicates byte positions so each nibble lands in its own 16-bit lane.
// 3) VPAND keeps only the selected low or high nibble bits.
// 4) VPMULLW applies the fixed-point alignment needed for the decompress scaling.
// 5) VPMULHRSW with q performs the final rounded map back into [0, q).
//
// Four such 16-coefficient vectors are stored per iteration, covering 64
// coefficients = 32 encoded bytes.
// func ringDecodeAndDecompress4AVX2(b *[encodingSize4]byte, f *ringElement)
TEXT ·ringDecodeAndDecompress4AVX2(SB), NOSPLIT, $0
	MOVQ b_base+0(FP), AX
	MOVQ f_base+8(FP), BX

	VPBROADCASTW qConst, Y15
	VPBROADCASTD decompressDecode4Shift<>(SB), Y14
	VPBROADCASTD decompressDecode4Mask<>(SB), Y13
	VMOVDQU decompressDecode4ShufbIdx<>(SB), Y12
	
	XORQ DI, DI  // coefficient index
	XORQ CX, CX  // input byte index

decompress_dencode_loop:
	CMPQ DI, $512
	JGE decompress_dencode_done

	VMOVDQU (AX)(CX*1), Y3
	VPERM2I128 $0x00, Y3, Y3, Y0
	VPERM2I128 $0x11, Y3, Y3, Y3

	VPSHUFB Y12, Y0, Y1
	VPAND Y13, Y1, Y1
	VPMULLW Y14, Y1, Y1
	VPMULHRSW Y15, Y1, Y1
	VMOVDQU Y1, (BX)(DI*1)

	VPSRLDQ $8, Y0, Y0
	VPSHUFB Y12, Y0, Y0
	VPAND Y13, Y0, Y0
	VPMULLW Y14, Y0, Y0
	VPMULHRSW Y15, Y0, Y0
	VMOVDQU Y0, 32(BX)(DI*1)

	VPSHUFB Y12, Y3, Y4
	VPAND Y13, Y4, Y4
	VPMULLW Y14, Y4, Y4
	VPMULHRSW Y15, Y4, Y4
	VMOVDQU Y4, 64(BX)(DI*1)

	VPSRLDQ $8, Y3, Y3
	VPSHUFB Y12, Y3, Y3
	VPAND Y13, Y3, Y3
	VPMULLW Y14, Y3, Y3
	VPMULHRSW Y15, Y3, Y3
	VMOVDQU Y3, 96(BX)(DI*1)	

	ADDQ $32, CX
	ADDQ $128, DI

	JMP decompress_dencode_loop

decompress_dencode_done:
	RET
