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
#define scale1441Const nttConsts<>+0x08(SB)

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

// INTT_BUTTERFLY performs one Gentleman-Sande (decimation-in-frequency) butterfly on 16 int16 lanes.
// Operation: a' = a + b  (with fieldReduceOnce)
//            b' = zeta * (b - a)  (Montgomery multiply of the difference)
// Inputs:  YA=a, YB=b, YZ=zeta-broadcast (consumed; caller must re-broadcast if reused).
// Constants: Y15=q, Y14=qNegInv, Y10=one, Y8=zero.
// Clobbers: Y9, Y11, Y12, Y13.
// INTT_BUTTERFLY: Gentleman-Sande butterfly.
//   YA' = fieldReduceOnce(YA + YB)
//   YB' = MontMul(YZ, fieldSub(YB, YA_old))
// Constants: Y15=q, Y14=qNegInv, Y10=1, Y8=0.
// Clobbers: Y9, Y11, Y12, Y13.
#define INTT_BUTTERFLY(YA, YB, YZ) \
	VMOVDQA YA, Y9 \
	\ // new YA = YA + YB (mod q, with at most one reduction needed)
	VPADDW YB, YA, YA \
	VPSUBW Y15, YA, Y11 \
	VPSRAW $15, Y11, Y13 \
	VPAND Y15, Y13, Y13 \
	VPADDW Y13, Y11, YA \
	\ // new YB = YZ * (YB - Y9)
	\ // step 1: YB - Y9
	VPSUBW Y9, YB, YB \
	VPSRAW $15, YB, Y12 \
	VPAND Y15, Y12, Y12 \
	VPADDW Y12, YB, YB \
	\ // step 2: MontMul(YZ, YB)
	MONT_MUL_VEC(YB, YZ, YB)

#define inttLevel0(dataAddr, zeta, scale, offset) \
	VMOVDQU (offset*32)(dataAddr), Y0 \
	VMOVDQU (offset*32+256)(dataAddr), Y1 \
	INTT_BUTTERFLY(Y0, Y1, zeta) \
	MONT_MUL_VEC(Y0, scale, Y0) \
	VMOVDQU Y0, (offset*32)(dataAddr) \
	MONT_MUL_VEC(Y1, scale, Y1) \
	VMOVDQU Y1, (offset*32+256)(dataAddr)

#define inttLevel1(dataAddr, zeta, groupIdx, offset) \
	VMOVDQU (groupIdx*256+32*offset)(dataAddr), Y0 \
	VMOVDQU (groupIdx*256+32*offset+128)(dataAddr), Y1 \
	INTT_BUTTERFLY(Y0, Y1, zeta) \
	VMOVDQU Y0, (groupIdx*256+32*offset)(dataAddr) \
	VMOVDQU Y1, (groupIdx*256+32*offset+128)(dataAddr)

#define inttLevel2(dataAddr, zeta, groupIdx, offset) \
	VMOVDQU (groupIdx*128+32*offset)(dataAddr), Y0 \
	VMOVDQU (groupIdx*128+32*offset+64)(dataAddr), Y1 \
	INTT_BUTTERFLY(Y0, Y1, zeta) \
	VMOVDQU Y0, (groupIdx*128+32*offset)(dataAddr) \
	VMOVDQU Y1, (groupIdx*128+32*offset+64)(dataAddr)

#define inttLevel3(dataAddr, zeta, groupIdx) \
	VMOVDQU (groupIdx*64)(dataAddr), Y0 \
	VMOVDQU (groupIdx*64+32)(dataAddr), Y1 \
	INTT_BUTTERFLY(Y0, Y1, zeta) \
	VMOVDQU Y0, (groupIdx*64)(dataAddr) \
	VMOVDQU Y1, (groupIdx*64+32)(dataAddr)

// internalInverseNTTAVX2 computes the full inverse NTT (all 7 layers) 
// in Gentleman-Sande (decimation-in-frequency) order: len=2→4→8→16→32→64→128 and
// then applies the final scale-by-1441 for the Montgomery accumulator path.
// 1441 = 128⁻¹ * r² mod q.
// AX = f pointer, BX = zetasMontgomery pointer
TEXT ·internalInverseNTTAVX2(SB), NOSPLIT, $0-8
	MOVQ f+0(FP), AX
	MOVQ $·zetasMontgomery(SB), BX

	// Setup YMM constants.
	VPBROADCASTW qConst, Y15
	VPBROADCASTW qNegInvConst, Y14
	VPBROADCASTW oneConst, Y10
	VPXOR Y8, Y8, Y8

	// L6: len=2, 64 groups, zeta = zetasMontgomery[127..64]
	LEAQ ·inttTwiddleL2Precomp(SB), SI
	XORQ CX, CX
	XORQ DI, DI
intt_len2_loop:
	CMPQ CX, $8
	JGE intt_len4_start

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

	INTT_BUTTERFLY(Y0, Y2, Y7)

	// Repack back to contiguous layout.
	VPUNPCKLQDQ Y2, Y0, Y6
	VPUNPCKHQDQ Y2, Y0, Y1
	VPSHUFD $0xD8, Y6, Y6
	VPSHUFD $0xD8, Y1, Y1
	VMOVDQU Y6, (AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	INCQ CX
	ADDQ $32, SI
	ADDQ $64, DI // next 8 group offset
	JMP intt_len2_loop

	// L5: len=4, 32 groups, zeta = zetasMontgomery[63..32]
intt_len4_start:
	LEAQ ·inttTwiddleL4Precomp(SB), SI
	XORQ CX, CX
	XORQ DI, DI
intt_len4_loop:
	CMPQ CX, $8
	JGE intt_len8_start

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

	// Inverse butterfly on 4 groups in parallel.
	INTT_BUTTERFLY(Y0, Y1, Y7)

	// Repack back to contiguous [g0|g1] and [g2|g3].
	VPUNPCKLQDQ Y1, Y0, Y6
	VPUNPCKHQDQ Y1, Y0, Y1
	VPERM2I128 $0x20, Y1, Y6, Y0
	VPERM2I128 $0x31, Y1, Y6, Y1
	VMOVDQU Y0, (AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	INCQ CX
	ADDQ $32, SI
	ADDQ $64, DI // next 4 group offset
	JMP intt_len4_loop

	// L4: len=8, 16 groups, zeta = zetasMontgomery[31..16]
intt_len8_start:
	LEAQ ·inttTwiddleL8Precomp(SB), SI
	XORQ CX, CX
	XORQ DI, DI
intt_len8_loop:
	CMPQ CX, $8
	JGE intt_len16_start

	VMOVDQU (SI), Y7

	VMOVDQU (AX)(DI*1), Y6
	VMOVDQU 32(AX)(DI*1), Y1
	VPERM2I128 $0x20, Y1, Y6, Y0
	VPERM2I128 $0x31, Y1, Y6, Y1
	INTT_BUTTERFLY(Y0, Y1, Y7)
	VPERM2I128 $0x20, Y1, Y0, Y6
	VPERM2I128 $0x31, Y1, Y0, Y1
	VMOVDQU Y6, (AX)(DI*1)
	VMOVDQU Y1, 32(AX)(DI*1)

	INCQ CX
	ADDQ $32, SI
	ADDQ $64, DI // next group offset
	JMP intt_len8_loop

intt_len16_start:
	// ── L3: len=16, 8 groups, zeta = zetasMontgomery[15..8] ─────────────
	// group g: fl at g*64 bytes, fr at g*64+32 bytes
	// twiddle index = 15-g → byte offset = (15-g)*2 = 30-g*2
	VPBROADCASTW 30(BX), Y7
	VPBROADCASTW 28(BX), Y6
	inttLevel3(AX, Y7, 0)
	inttLevel3(AX, Y6, 1)

	VPBROADCASTW 26(BX), Y7
	VPBROADCASTW 24(BX), Y6
	inttLevel3(AX, Y7, 2)
	inttLevel3(AX, Y6, 3)

	VPBROADCASTW 22(BX), Y7
	VPBROADCASTW 20(BX), Y6
	inttLevel3(AX, Y7, 4)
	inttLevel3(AX, Y6, 5)

	VPBROADCASTW 18(BX), Y7
	VPBROADCASTW 16(BX), Y6
	inttLevel3(AX, Y7, 6)
	inttLevel3(AX, Y6, 7)

	// ── L2: len=32, 4 groups, zeta = zetasMontgomery[7..4] - batch load 2 zetas for ILP
	// group g: fl at g*128 bytes, fr at g*128+64 bytes
	// twiddle index = 7-g → byte offset = (7-g)*2 = 14-g*2
	VPBROADCASTW 14(BX), Y7
	VPBROADCASTW 12(BX), Y6
	inttLevel2(AX, Y7, 0, 0)
	inttLevel2(AX, Y7, 0, 1)
	inttLevel2(AX, Y6, 1, 0)
	inttLevel2(AX, Y6, 1, 1)

	VPBROADCASTW 10(BX), Y7
	VPBROADCASTW 8(BX), Y6
	inttLevel2(AX, Y7, 2, 0)
	inttLevel2(AX, Y7, 2, 1)
	inttLevel2(AX, Y6, 3, 0)
	inttLevel2(AX, Y6, 3, 1)

	// ── L1: len=64, 2 groups, zeta = zetasMontgomery[3..2] - batch load 2 zetas for ILP
	// group 0: fl at 0, fr at 128 bytes; group 1: fl at 256, fr at 384
	VPBROADCASTW 6(BX), Y7
	VPBROADCASTW 4(BX), Y6
	inttLevel1(AX, Y7, 0, 0)
	inttLevel1(AX, Y7, 0, 1)
	inttLevel1(AX, Y7, 0, 2)
	inttLevel1(AX, Y7, 0, 3)
	inttLevel1(AX, Y6, 1, 0)
	inttLevel1(AX, Y6, 1, 1)
	inttLevel1(AX, Y6, 1, 2)
	inttLevel1(AX, Y6, 1, 3)

	// ── L0: len=128, 1 group, zeta = zetasMontgomery[1] ─────────────────
	// fl at 0..255 bytes (128 × int16), fr at 256..511 bytes
	VPBROADCASTW 2(BX), Y7
	VPBROADCASTW scale1441Const, Y2
	inttLevel0(AX, Y7, Y2, 0)
	inttLevel0(AX, Y7, Y2, 1)
	inttLevel0(AX, Y7, Y2, 2)
	inttLevel0(AX, Y7, Y2, 3)
	inttLevel0(AX, Y7, Y2, 4)
	inttLevel0(AX, Y7, Y2, 5)
	inttLevel0(AX, Y7, Y2, 6)
	inttLevel0(AX, Y7, Y2, 7)

	VZEROUPPER
	RET
