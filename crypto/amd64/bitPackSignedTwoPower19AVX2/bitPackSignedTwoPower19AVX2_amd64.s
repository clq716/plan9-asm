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

DATA bitPackConsts19<>+0x00(SB)/4, $8904705  // r19 + q = 524288 + 8380417
GLOBL bitPackConsts19<>(SB), RODATA, $4
#define qConst fieldConsts<>+0x04(SB)
#define bitPackConst19 bitPackConsts19<>(SB)

// bitPackSignedTwoPower19AVX2 encodes a polynomial into a byte string using 20 bits
// per coefficient (FIPS 204 BitPack with eta = 2^19).
//
// Strategy: SIMD vectorizes the fieldSub(2^19, f) for 8 values per iteration,
// scalar bit-packing assembles 10 bytes per group of 4 values.
//
// Per group of 4 values v0..v3 (each 20-bit, in [0, 2^20-1]):
//   x1 = v0 | v1<<20 | v2<<40 | v3<<60   (64-bit)
//   x2 = v3 >> 4                           (16-bit overflow, 2 bytes)
//   output: bytes[0..7] = x1 LE, bytes[8..9] = x2 LE
TEXT ·bitPackSignedTwoPower19AVX2(SB), NOSPLIT, $32-16
	MOVQ dst+0(FP), AX
	MOVQ f+8(FP), BX
	MOVL $32, DX

	VPBROADCASTD bitPackConst19, Y8    // Y8 = 8904705 (= 2^19 + q)
	VPBROADCASTD qConst, Y9            // Y9 = q

bitPackSigned19Loop:
	VMOVDQU (BX), Y0                   // load 8 coefficients (32 bytes)

	// v = fieldSub(2^19, f[i]) = (8904705 - f[i]) mod q
	VPSUBD Y0, Y8, Y1                  // Y1 = 8904705 - f (may be >= q)
	VPSUBD Y9, Y1, Y2                  // Y2 = Y1 - q (may underflow)
	VPSRAD $31, Y2, Y3                 // Y3 = borrow mask
	VPAND Y9, Y3, Y3                   // Y3 = q if underflowed, else 0
	VPADDD Y3, Y2, Y1                  // Y1 = reduced result in [0, 2^20-1]

	// Store reduced values to stack for scalar extraction
	VMOVDQU Y1, 0(SP)

	// Pack group 0: coefficients [0..3] → 10 bytes at dst[0..9]
	MOVL 0(SP), R8                     // v0
	MOVL 4(SP), R9                     // v1
	MOVL 8(SP), R10                    // v2
	MOVL 12(SP), R11                   // v3

	MOVQ R8, R12
	MOVQ R9, R13
	SHLQ $20, R13
	ORQ R13, R12
	MOVQ R10, R13
	SHLQ $40, R13
	ORQ R13, R12
	MOVQ R11, R13
	SHLQ $60, R13
	ORQ R13, R12
	MOVQ R12, 0(AX)                    // store bytes 0..7
	SHRQ $4, R11
	MOVW R11, 8(AX)                    // store bytes 8..9

	// Pack group 1: coefficients [4..7] → 10 bytes at dst[10..19]
	MOVL 16(SP), R8                    // v4
	MOVL 20(SP), R9                    // v5
	MOVL 24(SP), R10                   // v6
	MOVL 28(SP), R11                   // v7

	MOVQ R8, R12
	MOVQ R9, R13
	SHLQ $20, R13
	ORQ R13, R12
	MOVQ R10, R13
	SHLQ $40, R13
	ORQ R13, R12
	MOVQ R11, R13
	SHLQ $60, R13
	ORQ R13, R12
	MOVQ R12, 10(AX)                   // store bytes 10..17
	SHRQ $4, R11
	MOVW R11, 18(AX)                   // store bytes 18..19

	ADDQ $32, BX
	ADDQ $20, AX
	DECL DX
	JNZ bitPackSigned19Loop

	VZEROUPPER
	RET
