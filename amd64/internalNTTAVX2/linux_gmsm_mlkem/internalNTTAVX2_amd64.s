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
#define qNegInvConst nttConsts<>+0x02(SB)
#define oneConst nttConsts<>+0x04(SB)

// MONT_MUL_VEC computes lane-wise Montgomery multiplication YOUT = MontMul(YA, YZ).
// Inputs: YA=value, YZ=multiplier-broadcast.
// Constants: Y15=q, Y14=qNegInv, Y10=one, Y8=zero.
// Clobbers: Y11, Y12, Y13.
#define MONT_MUL_VEC(YA, YZ, YOUT) \
	\ // mul YA by YZ, producing 32-bit products in Y11 (low) and Y12 (high)
	VPMULLW YZ, YA, Y11 \    // lo = (YA * YZ) mod 2^16
	VPMULHUW YZ, YA, Y12 \   // hi = (YA * YZ) >> 16  [unsigned]
	\ // montgomery reduction: m = (t_ab[even] * qNegInv) mod r, t = (t_ab + m*q) / r
	VPMULLW Y14, Y11, Y13 \  // t  = lo * qNegInv mod 2^16
	VPMULHUW Y15, Y13, Y13 \ // correction = (t * q) >> 16
	VPADDW Y13, Y12, Y12 \   // result = hi + correction
	\ // lo==0 edge-case correction (adds 1 when lo != 0):
	VPCMPEQW Y8, Y11, Y13 \  // Y13 = 0xFFFF if lo==0 else 0
	VPADDW Y10, Y13, Y13 \   // Y13 = 0 if lo==0 else 1  (1+0xFFFF=0, 1+0=1)
	VPADDW Y13, Y12, Y12 \   // result += Y13  (adds 1 when lo != 0)
	\ // final conditional subtraction to reduce mod q: if t >= q, subtract q; else keep t
	VPCMPGTW Y12, Y15, Y13 \ // Y13 = 0xFFFF if result < q else 0
	VPANDN Y15, Y13, Y13 \   // Y13 = q if result >= q else 0
	VPSUBW Y13, Y12, YOUT

// BUTTERFLY performs one Cooley-Tukey butterfly on 16 lanes.
// Inputs: YA=a, YB=b, YZ=zeta-broadcast.
// Constants: Y15=q, Y14=qNegInv, Y10=one, Y8=zero.
// Clobbers: Y11, Y12, Y13.
#define BUTTERFLY(YA, YB, YZ) \
	\ // compute t = YZ * YB = Y12
	MONT_MUL_VEC(YB, YZ, Y12) \
	\ // new YB = YA - t
	VPSUBW Y12, YA, YB \
	VPSRAW $15, YB, Y11 \
	VPAND Y15, Y11, Y11 \
	VPADDW Y11, YB, YB \
	\ // new YA = YA + t
	VPADDW Y12, YA, Y12 \
	VPCMPGTW Y12, Y15, Y13 \
	VPANDN Y15, Y13, Y13 \
	VPSUBW Y13, Y12, YA

#define nttLevel0(dataAddr, zeta, offset) \
	VMOVDQU (offset*32)(dataAddr), Y0 \
	VMOVDQU (offset*32+256)(dataAddr), Y1 \
	BUTTERFLY(Y0, Y1, zeta) \
	VMOVDQU Y0, (offset*32)(dataAddr) \
	VMOVDQU Y1, (offset*32+256)(dataAddr)

#define nttLevel1(dataAddr, zeta, groupIdx, offset) \
	VMOVDQU (groupIdx*256+32*offset)(dataAddr), Y0 \
	VMOVDQU (groupIdx*256+32*offset+128)(dataAddr), Y1 \
	BUTTERFLY(Y0, Y1, zeta) \
	VMOVDQU Y0, (groupIdx*256+32*offset)(dataAddr) \
	VMOVDQU Y1, (groupIdx*256+32*offset+128)(dataAddr)

#define nttLevel2(dataAddr, zeta, groupIdx, offset) \
	VMOVDQU (groupIdx*128+32*offset)(dataAddr), Y0 \
	VMOVDQU (groupIdx*128+32*offset+64)(dataAddr), Y1 \
	BUTTERFLY(Y0, Y1, zeta) \
	VMOVDQU Y0, (groupIdx*128+32*offset)(dataAddr) \
	VMOVDQU Y1, (groupIdx*128+32*offset+64)(dataAddr)

#define nttLevel3(dataAddr, zeta, groupIdx) \
	VMOVDQU (groupIdx*64)(dataAddr), Y0 \
	VMOVDQU (groupIdx*64+32)(dataAddr), Y1 \
	BUTTERFLY(Y0, Y1, zeta) \
	VMOVDQU Y0, (groupIdx*64)(dataAddr) \
	VMOVDQU Y1, (groupIdx*64+32)(dataAddr)

// internalNTTAVX2 computes full forward NTT layers len=128..2.
TEXT ·internalNTTAVX2(SB), NOSPLIT, $0-8
	MOVQ f+0(FP), AX
	MOVQ $·zetasMontgomery(SB), BX

	VPBROADCASTW qConst, Y15
	VPBROADCASTW qNegInvConst, Y14
	VPBROADCASTW oneConst, Y10
	VPXOR Y8, Y8, Y8

	// Layer len=128, zeta = zetasMontgomery[1], chunk pairs (0,8)..(7,15)
	VPBROADCASTW 2(BX), Y7
	nttLevel0(AX, Y7, 0)
	nttLevel0(AX, Y7, 1)
	nttLevel0(AX, Y7, 2)
	nttLevel0(AX, Y7, 3)
	nttLevel0(AX, Y7, 4)
	nttLevel0(AX, Y7, 5)
	nttLevel0(AX, Y7, 6)
	nttLevel0(AX, Y7, 7)

	// Layer len=64 - batch load 2 zetas for ILP
	// Group 0,1: zeta=zetasMontgomery[2,3]
	VPBROADCASTW 4(BX), Y7
	VPBROADCASTW 6(BX), Y6
	nttLevel1(AX, Y7, 0, 0)
	nttLevel1(AX, Y7, 0, 1)
	nttLevel1(AX, Y7, 0, 2)
	nttLevel1(AX, Y7, 0, 3)
	nttLevel1(AX, Y6, 1, 0)
	nttLevel1(AX, Y6, 1, 1)
	nttLevel1(AX, Y6, 1, 2)
	nttLevel1(AX, Y6, 1, 3)

	// Layer len=32 - batch load 2 zetas for ILP
	// Group 0,1: zeta=zetasMontgomery[4,5]
	VPBROADCASTW 8(BX), Y7
	VPBROADCASTW 10(BX), Y6
	nttLevel2(AX, Y7, 0, 0)
	nttLevel2(AX, Y7, 0, 1)
	nttLevel2(AX, Y6, 1, 0)
	nttLevel2(AX, Y6, 1, 1)

	// Group 2,3: zeta=zetasMontgomery[6,7]
	VPBROADCASTW 12(BX), Y7
	VPBROADCASTW 14(BX), Y6
	nttLevel2(AX, Y7, 2, 0)
	nttLevel2(AX, Y7, 2, 1)
	nttLevel2(AX, Y6, 3, 0)
	nttLevel2(AX, Y6, 3, 1)

	// Layer len=16 - batch load 2 zetas for ILP
	// Group g uses zetasMontgomery[8+g], chunk pairs (2g, 2g+1)
	VPBROADCASTW 16(BX), Y7
	VPBROADCASTW 18(BX), Y6
	nttLevel3(AX, Y7, 0)
	nttLevel3(AX, Y6, 1)

	VPBROADCASTW 20(BX), Y7
	VPBROADCASTW 22(BX), Y6
	nttLevel3(AX, Y7, 2)
	nttLevel3(AX, Y6, 3)

	VPBROADCASTW 24(BX), Y7
	VPBROADCASTW 26(BX), Y6
	nttLevel3(AX, Y7, 4)
	nttLevel3(AX, Y6, 5)

	VPBROADCASTW 28(BX), Y7
	VPBROADCASTW 30(BX), Y6
	nttLevel3(AX, Y7, 6)
	nttLevel3(AX, Y6, 7)

	// Continue with layers len=8, len=4, len=2
len8_start:
	// Layer len=8, groups g=0..15, zeta index = 16+g
	LEAQ ·nttTwiddleL8Precomp(SB), SI
	XORQ CX, CX
	XORQ DI, DI
len8_loop:
	CMPQ CX, $8
	JGE len4_start
	VMOVDQU (SI), Y7

	VMOVDQU (AX)(DI*1), Y6
	VMOVDQU 32(AX)(DI*1), Y1
	VPERM2I128 $0x20, Y1, Y6, Y0
	VPERM2I128 $0x31, Y1, Y6, Y1
	BUTTERFLY(Y0, Y1, Y7)
	VPERM2I128 $0x20, Y1, Y0, Y6
	VPERM2I128 $0x31, Y1, Y0, Y1
	VMOVDQU Y6, (AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	INCQ CX
	ADDQ $32, SI
	ADDQ $64, DI
	JMP len8_loop

	// Layer len=4, groups g=0..31, zeta index = 32+g
len4_start:
	LEAQ ·nttTwiddleL4Precomp(SB), SI
	XORQ CX, CX
	XORQ DI, DI
len4_loop:
	CMPQ CX, $8
	JGE len2_start

	// Load precomputed twiddle vector: [z0*4, z1*4, z2*4, z3*4].
	VMOVDQU (SI), Y7

	// Load 4 contiguous groups (32 coefficients): [g0|g1] and [g2|g3].
	VMOVDQU (AX)(DI*1), Y6
	VMOVDQU 32(AX)(DI*1), Y1

	// Split each group into low/high halves, then pack lows into Y0 and highs into Y2.
	VPERM2I128 $0x01, Y6, Y6, Y3
	VPERM2I128 $0x01, Y1, Y1, Y4
	VPUNPCKLQDQ Y3, Y6, Y0
	VPUNPCKHQDQ Y3, Y6, Y2
	VPUNPCKLQDQ Y4, Y1, Y5
	VPUNPCKHQDQ Y4, Y1, Y3
	VPERM2I128 $0x20, Y5, Y0, Y0
	VPERM2I128 $0x20, Y3, Y2, Y1

	// Butterfly on 4 groups in parallel.
	BUTTERFLY(Y0, Y1, Y7)

	// Repack back to contiguous [g0|g1] and [g2|g3].
	VPUNPCKLQDQ Y1, Y0, Y6
	VPUNPCKHQDQ Y1, Y0, Y1
	VPERM2I128 $0x20, Y1, Y6, Y0
	VPERM2I128 $0x31, Y1, Y6, Y1
	VMOVDQU Y0, (AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	INCQ CX
	ADDQ $32, SI
	ADDQ $64, DI
	JMP len4_loop

	// Layer len=2, groups g=0..63, zeta index = 64+g
len2_start:
	LEAQ ·nttTwiddleL2Precomp(SB), SI
	XORQ CX, CX
	XORQ DI, DI
len2_loop:
	CMPQ CX, $8
	JGE len2_done

	// Load precomputed twiddle vector for 8 groups.
	VMOVDQU (SI), Y7

	// Load 8 contiguous groups (32 coefficients).
	VMOVDQU (AX)(DI*1), Y6
	VMOVDQU 32(AX)(DI*1), Y1

	// Pack low/high halves for each group in twiddle-aligned order.
	VPSHUFD $0xD8, Y6, Y6
	VPSHUFD $0xD8, Y1, Y1
	VPUNPCKLQDQ Y1, Y6, Y0
	VPUNPCKHQDQ Y1, Y6, Y2

	BUTTERFLY(Y0, Y2, Y7)

	// Repack back to contiguous layout.
	VPUNPCKLQDQ Y2, Y0, Y6
	VPUNPCKHQDQ Y2, Y0, Y1
	VPSHUFD $0xD8, Y6, Y6
	VPSHUFD $0xD8, Y1, Y1
	VMOVDQU Y6, (AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	INCQ CX
	ADDQ $32, SI
	ADDQ $64, DI
	JMP len2_loop

len2_done:
	VZEROUPPER
	RET
