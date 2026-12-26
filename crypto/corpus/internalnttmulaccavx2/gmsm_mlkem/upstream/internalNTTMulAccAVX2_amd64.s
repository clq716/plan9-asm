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

// internalNTTMulAccAVX2 computes acc[i] += NTT_MulAcc(lhs, rhs)[i] for all 256 coefficients,
// using Montgomery multiplication. Implements nttMontMulAcc in AVX2.
//
// For each pair (i, i+1):
//   acc[i]   += MontMul(a0,b0) + MontMul(MontMul(a1,b1), gamma[i/2])
//   acc[i+1] += MontMul(a0,b1) + MontMul(a1,b0)
//
// Strategy: process 8 pairs (16 elements) per YMM iteration using VPHADDW
// to combine pair results and VPUNPCKLWD to re-interleave even/odd updates.
//
// gammaMulTable contains [r, γ[0], r, γ[1], ...] (r=2285=Montgomery 1).
// MontMul(x, r) = x, so even entries act as identity for MontMul.
//
// func internalNTTMulAccAVX2(acc, lhs, rhs *nttElement)
TEXT ·internalNTTMulAccAVX2(SB), NOSPLIT, $0-24
	MOVQ acc+0(FP), AX
	MOVQ lhs+8(FP), BX
	MOVQ rhs+16(FP), DX

	VPBROADCASTW qConst, Y15
	VPBROADCASTW qNegInvConst, Y14
	VPBROADCASTW oneConst, Y10
	VPXOR Y8, Y8, Y8

	LEAQ ·gammaMulTable(SB), SI
	XORQ DI, DI           // DI = block byte offset (0..480 step 32)

nttmlacc_loop:
	CMPQ DI, $512
	JGE nttmlacc_done

	// Load 8 pairs (16 × int16) from lhs, rhs, acc, and gammaMulTable.
	VMOVDQU (BX)(DI*1), Y0    // Y0 = lhs[DI/2 .. DI/2+15]
	VMOVDQU (DX)(DI*1), Y1    // Y1 = rhs
	VMOVDQU (AX)(DI*1), Y2    // Y2 = acc
	VMOVDQU (SI)(DI*1), Y3    // Y3 = [r,γ[k], r,γ[k+1], ...] 8 entries

	// Y4 = rhs with adjacent pairs swapped: [b1,b0, b3,b2, ...]
	VPSHUFLW $0xB1, Y1, Y4
	VPSHUFHW $0xB1, Y4, Y4

	// Y5 = t_ab = MontMul(lhs, rhs) = [a0*b0, a1*b1, a2*b2, ...]
	MONT_MUL_VEC(Y0, Y1, Y5)

	// Y6 = t_cross = MontMul(lhs, rhs_swapped) = [a0*b1, a1*b0, a2*b3, ...]
	MONT_MUL_VEC(Y0, Y4, Y6)

	// Y7 = t_scaled = MontMul(t_ab, gamma):
	//   even positions: MontMul(a0*b0, r) = a0*b0
	//   odd positions:  MontMul(a1*b1, γ[k]) = γ[k]*a1*b1
	MONT_MUL_VEC(Y5, Y3, Y7)

	// Horizontal add pairs to combine even/odd contributions:
	//   Y7 → [a0*b0 + γ[k]*a1*b1, ...] (4 values per 128-bit lane, doubled)
	//   Y6 → [a0*b1 + a1*b0, ...]       (4 values per 128-bit lane, doubled)
	VPHADDW Y7, Y7, Y7
	VPHADDW Y6, Y6, Y6

	// fieldReduceOnce on both hadd results (values in [0, 2q))
	VPCMPGTW Y7, Y15, Y11
	VPANDN Y15, Y11, Y11
	VPSUBW Y11, Y7, Y7

	VPCMPGTW Y6, Y15, Y11
	VPANDN Y15, Y11, Y11
	VPSUBW Y11, Y6, Y6

	// Re-interleave even (Y7) and odd (Y6) sums:
	//   VPUNPCKLWD takes low 4 words per lane from each src
	//   Result: [Y7[0],Y6[0], Y7[1],Y6[1], Y7[2],Y6[2], Y7[3],Y6[3] | ...]
	//         = [acc[0]_delta, acc[1]_delta, acc[2]_delta, ...]
	VPUNPCKLWD Y6, Y7, Y5

	// Add update to acc, then fieldReduceOnce (sum in [0, 2q))
	VPADDW Y5, Y2, Y2
	VPCMPGTW Y2, Y15, Y11
	VPANDN Y15, Y11, Y11
	VPSUBW Y11, Y2, Y2

	VMOVDQU Y2, (AX)(DI*1)

	ADDQ $32, DI
	JMP nttmlacc_loop

nttmlacc_done:
	VZEROUPPER
	RET
