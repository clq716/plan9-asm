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

// cbd3 broadcast masks (32-bit unless noted)
// mask249 = 0x00249249  (selects bits 0,3,6,9,12,15,18,21 of each 32-bit word — one bit per 3-bit group)
DATA cbd3Mask249<>+0x00(SB)/4, $0x00249249
GLOBL cbd3Mask249<>(SB), RODATA, $4

// mask6DB = 0x006DB6DB  (sum of 0x00249249<<1 and 0x00249249; used as "add 3 per group" offset)
DATA cbd3Mask6DB<>+0x00(SB)/4, $0x006DB6DB
GLOBL cbd3Mask6DB<>(SB), RODATA, $4

// mask07 = 0x00000007  (isolate low 3-bit group = a value)
DATA cbd3Mask07<>+0x00(SB)/4, $0x00000007
GLOBL cbd3Mask07<>(SB), RODATA, $4

// mask3  = 0x0003 (int16 constant 3; subtract to get a-b from (a, 7-b+3-3) representation)
DATA cbd3Mask3<>+0x00(SB)/2, $3
GLOBL cbd3Mask3<>(SB), RODATA, $2

// cbd3ShufIdx: VPSHUFB table that extracts 3-byte groups from 24-byte input.
// Equivalent to C: _mm256_set_epi8(-1,15,14,13,-1,12,11,10,-1, 9, 8, 7,-1, 6, 5, 4,
//                                  -1,11,10, 9,-1, 8, 7, 6,-1, 5, 4, 3,-1, 2, 1, 0)
// Low  lane (bytes  0..15): groups from buf bytes  0..11
// High lane (bytes 16..31): groups from buf bytes  4..15
DATA cbd3ShufIdx<>+0x00(SB)/8, $0xFF050403FF020100
DATA cbd3ShufIdx<>+0x08(SB)/8, $0xFF0B0A09FF080706
DATA cbd3ShufIdx<>+0x10(SB)/8, $0xFF090807FF060504
DATA cbd3ShufIdx<>+0x18(SB)/8, $0xFF0F0E0DFF0C0B0A
GLOBL cbd3ShufIdx<>(SB), RODATA, $32

// samplePolyCBD3AVX2 computes 256 coefficients of the DÎ·=3 distribution from
// 192 pre-computed PRF bytes. It processes 8 iterations, each consuming 24 bytes
// and producing 32 int16 coefficients.
//
// func samplePolyCBD3AVX2(f *ringElement, buf *[192]byte)
TEXT ·samplePolyCBD3AVX2(SB), NOSPLIT, $0-16
	MOVQ f+0(FP), AX
	MOVQ buf+8(FP), BX

	VMOVDQU  cbd3ShufIdx<>(SB), Y15      // Y15 = shufbidx (invariant across iterations)
	VPBROADCASTD cbd3Mask249<>(SB), Y8   // Y8  = 0x00249249
	VPBROADCASTD cbd3Mask6DB<>(SB), Y9   // Y9  = 0x006DB6DB
	VPBROADCASTD cbd3Mask07<>(SB),  Y10  // Y10 = 0x00000007
	VPBROADCASTW cbd3Mask3<>(SB),   Y12  // Y12 = 3 (int16)
	VPBROADCASTW qConst, Y13             // Y13 = q = 3329
	VPSLLD $16, Y10, Y11                 // Y11 = 0x00070000

	XORQ SI, SI   // input  byte offset (0, 24, 48, ..., 168)
	XORQ DI, DI   // output byte offset (0, 64, ..., 448)

cbd3_loop:
	CMPQ DI, $512
	JGE  cbd3_done

	// Load 32 bytes overlapping the 24-byte chunk
	VMOVDQU (BX)(SI*1), Y0

	// Align 3-byte groups across lanes:
	//   dst[0]=src[0], dst[1]=src[1], dst[2]=src[1], dst[3]=src[2]
	VPERMQ  $0x94, Y0, Y0
	VPSHUFB Y15, Y0, Y0          // 4 x zero-padded 3-byte dwords per 128-bit lane

	// 3-bit group sums: f0[bit 3k] = popcount(input bits 3k..3k+2) in [0,3]
	VPSRLD  $1, Y0, Y1
	VPSRLD  $2, Y0, Y2
	VPAND   Y8, Y0, Y0
	VPAND   Y8, Y1, Y1
	VPAND   Y8, Y2, Y2
	VPADDD  Y1, Y0, Y0
	VPADDD  Y2, Y0, Y0

	// After (f0+mask6DB)-(f0>>3): each 3-bit group k holds (coeff_k+3) in [0,6]
	VPSRLD  $3, Y0, Y1
	VPADDD  Y9, Y0, Y0
	VPSUBD  Y1, Y0, Y0

	// Extract two int16 coefficients per dword via mask07/mask70
	VPSLLD  $10, Y0, Y1
	VPSRLD  $12, Y0, Y2
	VPSRLD  $2,  Y0, Y3
	VPAND   Y10, Y0, Y4
	VPAND   Y11, Y1, Y1
	VPAND   Y10, Y2, Y2
	VPAND   Y11, Y3, Y3
	VPADDW  Y1, Y4, Y4
	VPADDW  Y3, Y2, Y2
	VPSUBW  Y12, Y4, Y4
	VPSUBW  Y12, Y2, Y2

	// Interleave dwords then concat 128-bit halves -> 32 contiguous int16s
	VPUNPCKLDQ Y2, Y4, Y5
	VPUNPCKHDQ Y2, Y4, Y6
	VPERM2I128 $0x20, Y6, Y5, Y0
	VPERM2I128 $0x31, Y6, Y5, Y1

	// Map to fieldElement range [0,q): add q to negative values
	VPSRAW  $15, Y0, Y6
	VPAND   Y13, Y6, Y6
	VPADDW  Y6, Y0, Y0

	VPSRAW  $15, Y1, Y6
	VPAND   Y13, Y6, Y6
	VPADDW  Y6, Y1, Y1

	VMOVDQU Y0, 0(AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	ADDQ $24, SI
	ADDQ $64, DI
	JMP  cbd3_loop

cbd3_done:
	VZEROUPPER
	RET
