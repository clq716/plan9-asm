// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

// Attribution: The AVX2 vectorization approach used by
// internalNTTAVX2/internalInverseNTTAVX2 in this file is inspired by
// the CRYSTALS-Dilithium project: https://github.com/pq-crystals/dilithium

// All scalar constants packed into a single 56-byte table; use VPBROADCASTD to load.
DATA fieldConsts<>+0x00(SB)/4, $4236238847  // qNegInv
DATA fieldConsts<>+0x04(SB)/4, $8380417     // q
DATA fieldConsts<>+0x08(SB)/4, $4190208     // qMinus1Div2
DATA fieldConsts<>+0x0c(SB)/4, $127         // plus127
DATA fieldConsts<>+0x10(SB)/4, $1025        // decomposeMul1025
DATA fieldConsts<>+0x14(SB)/4, $15          // decomposeMask15
DATA fieldConsts<>+0x18(SB)/4, $523776      // decompose2Gamma32
DATA fieldConsts<>+0x1c(SB)/4, $11275       // decomposeMul11275
DATA fieldConsts<>+0x20(SB)/4, $43          // decomposeConst43
DATA fieldConsts<>+0x24(SB)/4, $1           // one
DATA fieldConsts<>+0x28(SB)/4, $190464      // decompose2Gamma88
DATA fieldConsts<>+0x2c(SB)/4, $41978       // invDegreeMontgomery
GLOBL fieldConsts<>(SB), RODATA, $48

#define qNegInvConst fieldConsts<>+0x00(SB)
#define qConst fieldConsts<>+0x04(SB)

#define Q Y15
#define QNegInv Y14

// nttMatRowVecMulAVX2 computes dst = vec[0]*matRow[0] + vec[1]*matRow[1] + ... + vec[len-1]*matRow[len-1]
// where each element is a polynomial in NTT domain.
// For each 32-byte chunk of the polynomial, all len products are accumulated in
// a register before writing to dst once, eliminating intermediate stores/loads.
TEXT ·nttMatRowVecMulAVX2(SB), NOSPLIT, $0-32
	MOVQ dst+0(FP), DI
	MOVQ vec+8(FP), SI
	MOVQ matRow+16(FP), DX
	MOVQ len+24(FP), CX

	TESTL CX, CX
	JLE mvmDone        // len <= 0: nothing to accumulate

	VPBROADCASTD qNegInvConst, QNegInv
	VPBROADCASTD qConst, Q

	XORQ R9, R9        // chunk_offset = 0
	MOVL $32, R8       // 32 chunks of 32 bytes each

mvmChunkLoop:
	// AX = &vec[0] + chunk_offset, BX = &matRow[0] + chunk_offset
	MOVQ SI, AX
	ADDQ R9, AX
	MOVQ DX, BX
	ADDQ R9, BX

	// Y7 = fieldMul(vec[0][chunk], matRow[0][chunk])
	VMOVDQU (AX), Y0
	VMOVDQU (BX), Y1

	VPMULUDQ Y1, Y0, Y2
	VPSRLQ $32, Y0, Y3
	VPSRLQ $32, Y1, Y4
	VPMULUDQ Y4, Y3, Y3

	VPMULUDQ QNegInv, Y2, Y5
	VPMULUDQ QNegInv, Y3, Y6
	VPMULUDQ Q, Y5, Y5
	VPMULUDQ Q, Y6, Y6
	VPADDQ Y2, Y5, Y5
	VPADDQ Y3, Y6, Y6
	VPSRLQ $32, Y5, Y5
	VPBLENDD $0xAA, Y6, Y5, Y7

	VPCMPGTD Y7, Q, Y2
	VPANDN Q, Y2, Y2
	VPSUBD Y2, Y7, Y7     // Y7 = accumulator for this chunk

	MOVL CX, R11
	DECL R11
	JZ mvmWrite           // len == 1: skip accumulate loop

mvmAccumulate:
	ADDQ $1024, AX        // advance to next element of vec
	ADDQ $1024, BX        // advance to next element of matRow

	VMOVDQU (AX), Y0
	VMOVDQU (BX), Y1

	VPMULUDQ Y1, Y0, Y2
	VPSRLQ $32, Y0, Y3
	VPSRLQ $32, Y1, Y4
	VPMULUDQ Y4, Y3, Y3

	VPMULUDQ QNegInv, Y2, Y5
	VPMULUDQ QNegInv, Y3, Y6
	VPMULUDQ Q, Y5, Y5
	VPMULUDQ Q, Y6, Y6
	VPADDQ Y2, Y5, Y5
	VPADDQ Y3, Y6, Y6
	VPSRLQ $32, Y5, Y5
	VPBLENDD $0xAA, Y6, Y5, Y8  // Y8 = Montgomery product

	VPADDD Y8, Y7, Y7    // accumulate in register (no memory round-trip)
	VPCMPGTD Y7, Q, Y2
	VPANDN Q, Y2, Y2
	VPSUBD Y2, Y7, Y7    // reduce accumulator

	DECL R11
	JNZ mvmAccumulate

mvmWrite:
	// Write accumulated result to dst only once per chunk
	MOVQ DI, R10
	ADDQ R9, R10
	VMOVDQU Y7, (R10)

	ADDQ $32, R9
	DECL R8
	JNZ mvmChunkLoop

mvmDone:
	VZEROUPPER
	RET
