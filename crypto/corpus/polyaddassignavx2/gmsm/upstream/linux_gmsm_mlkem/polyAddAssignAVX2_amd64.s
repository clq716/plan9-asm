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

// polyAddAssignAVX2 computes dst[i] = fieldAdd(dst[i], src[i]) for all i in [0, 256).
// Uses AVX2 to process 32 int16 values (64 bytes) per iteration.
TEXT ·polyAddAssignAVX2(SB), NOSPLIT, $0-16
	MOVQ dst+0(FP), AX
	MOVQ src+8(FP), CX

	VPBROADCASTW qConst, Y15

	XORQ DI, DI

poly_add_loop:
	CMPQ DI, $512
	JGE poly_add_done

	VMOVDQU (AX)(DI*1), Y0
	VMOVDQU 32(AX)(DI*1), Y1
	VMOVDQU (CX)(DI*1), Y2
	VMOVDQU 32(CX)(DI*1), Y3

	VPADDW Y2, Y0, Y0
	VPADDW Y3, Y1, Y1

	VPCMPGTW Y0, Y15, Y4  // Y4 = 0xFFFF if result < q else 0
	VPANDN Y15, Y4, Y4    // Y4 = q if result >= q else 0
	VPSUBW Y4, Y0, Y0

	VPCMPGTW Y1, Y15, Y5  // Y5 = 0xFFFF if result < q else 0
	VPANDN Y15, Y5, Y5    // Y5 = q if result >= q else 0
	VPSUBW Y5, Y1, Y1

	VMOVDQU Y0, (AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	ADDQ $64, DI
	JMP poly_add_loop

poly_add_done:
	VZEROUPPER
	RET
