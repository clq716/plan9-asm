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

DATA decompressDecode5Mask<>+0x00(SB)/8, $0x0f80007c03e0001f
DATA decompressDecode5Mask<>+0x08(SB)/8, $0x00f807c0003e01f0
DATA decompressDecode5Mask<>+0x10(SB)/8, $0x0f80007c03e0001f
DATA decompressDecode5Mask<>+0x18(SB)/8, $0x00f807c0003e01f0
GLOBL decompressDecode5Mask<>(SB), RODATA, $32

DATA decompressDecode5Shift<>+0x00(SB)/8, $0x0008010000200400
DATA decompressDecode5Shift<>+0x08(SB)/8, $0x0080001002000040
DATA decompressDecode5Shift<>+0x10(SB)/8, $0x0008010000200400
DATA decompressDecode5Shift<>+0x18(SB)/8, $0x0080001002000040
GLOBL decompressDecode5Shift<>(SB), RODATA, $32

DATA decompressDecode5ShufbIdx<>+0x00(SB)/8, $0x0201010101000000
DATA decompressDecode5ShufbIdx<>+0x08(SB)/8, $0x0404040303030302
DATA decompressDecode5ShufbIdx<>+0x10(SB)/8, $0x0706060606050505
DATA decompressDecode5ShufbIdx<>+0x18(SB)/8, $0x0909090808080807
GLOBL decompressDecode5ShufbIdx<>(SB), RODATA, $32

// ringDecodeAndDecompress5AVX2 computes Decompress_5(ByteDecode_5(b)).
//
// For d=5, every 10 input bytes encode 16 coefficients (5 bits each).
// The vector path decodes one such 10-byte chunk per iteration:
// 1) Load 10 bytes into low 128 bits and mirror them to both 128-bit lanes.
// 2) VPSHUFB expands packed bit fields so each candidate 5-bit value is placed
//    in a dedicated 16-bit lane position.
// 3) VPAND applies the per-lane mask to keep only the desired 5-bit payload.
// 4) VPMULLW applies a fixed shift factor used by the generic decompress map.
// 5) VPMULHRSW with q performs rounded scaling back to [0, q).
//
// Main loop handles 15 chunks (240 coefficients). The final 16 coefficients are
// decoded by a tail path that builds the last 10-byte chunk from 8+2 bytes.
//
// func ringDecodeAndDecompress5AVX2(b *[encodingSize5]byte, f *ringElement)
TEXT ·ringDecodeAndDecompress5AVX2(SB), NOSPLIT, $0
	MOVQ b_base+0(FP), AX
	MOVQ f_base+8(FP), BX

	VPBROADCASTW qConst, Y15
	VMOVDQU decompressDecode5Mask<>(SB), Y14
	VMOVDQU decompressDecode5Shift<>(SB), Y13
	VMOVDQU decompressDecode5ShufbIdx<>(SB), Y12
	
	XORQ DI, DI  // coefficient index
	XORQ CX, CX  // input byte index

decompress_dencode_loop:
	CMPQ DI, $480
	JGE decompress_dencode_tail

	// Load 10-byte chunk into low lane, duplicate to 256b for uniform shuffle.
	VMOVDQU (AX)(CX*1), X0
	VINSERTI128 $1, X0, Y0, Y0
	// Decode 16 packed 5-bit values then apply Decompress_5 rounding to q-domain.
	VPSHUFB Y12, Y0, Y0
	VPAND Y14, Y0, Y0
	VPMULLW Y13, Y0, Y0
	VPMULHRSW Y15, Y0, Y0
	VMOVDQU Y0, (BX)(DI*1)

	ADDQ $10, CX
	ADDQ $32, DI
	JMP decompress_dencode_loop

decompress_dencode_tail:
	// Tail: assemble final 10-byte chunk from 8-byte load + 2-byte load.
	MOVQ (AX)(CX*1), X0
	MOVW 8(AX)(CX*1), R8
	PINSRW $4, R8, X0
	VINSERTI128 $1, X0, Y0, Y0
	VPSHUFB Y12, Y0, Y0
	VPAND Y14, Y0, Y0
	VPMULLW Y13, Y0, Y0
	VPMULHRSW Y15, Y0, Y0
	VMOVDQU Y0, (BX)(DI*1)
	VZEROUPPER
	RET
