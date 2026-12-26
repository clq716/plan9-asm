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

DATA bitPackConsts17<>+0x00(SB)/4, $8511489  // r17 + q = 131072 + 8380417
GLOBL bitPackConsts17<>(SB), RODATA, $4
#define qConst fieldConsts<>+0x04(SB)

#define bitPackConst17 bitPackConsts17<>(SB)

// bitPackSignedTwoPower17AVX2 encodes a polynomial into a byte string using 18 bits
// per coefficient (FIPS 204 BitPack with eta = 2^17).
//
// Strategy: SIMD vectorizes the fieldSub(2^17, f) for 8 values per iteration,
// scalar bit-packing assembles 9 bytes per group of 4 values.
//
// Per group of 4 values v0..v3 (each 18-bit, in [0, 2^18-1]):
//   x1 = v0 | v1<<18 | v2<<36 | v3<<54   (64-bit, uses lower 64 bits)
//   x2 = v3 >> 10                          (8-bit overflow)
//   output: bytes[0..7] = x1 LE, bytes[8] = x2
TEXT ·bitPackSignedTwoPower17AVX2(SB), NOSPLIT, $32-16
	MOVQ dst+0(FP), AX
	MOVQ f+8(FP), BX
	MOVL $32, DX

	VPBROADCASTD bitPackConst17, Y8    // Y8 = 8511489 (= 2^17 + q)
	VPBROADCASTD qConst, Y9            // Y9 = q

bitPackSigned17Loop:
	VMOVDQU (BX), Y0                   // load 8 coefficients (32 bytes)

	// v = fieldSub(2^17, f[i]) = (8511489 - f[i]) mod q
	VPSUBD Y0, Y8, Y1                  // Y1 = 8511489 - f (may be >= q)
	VPSUBD Y9, Y1, Y2                  // Y2 = Y1 - q (may underflow)
	VPSRAD $31, Y2, Y3                 // Y3 = borrow mask (0xFFFFFFFF if underflowed)
	VPAND Y9, Y3, Y3                   // Y3 = q if underflowed, else 0
	VPADDD Y3, Y2, Y1                  // Y1 = reduced result in [0, 2^18-1]

	// Store reduced values to stack for scalar extraction
	VMOVDQU Y1, 0(SP)

	// Pack group 0: coefficients [0..3] → 9 bytes at dst[0..8]
	MOVL 0(SP), R8                     // v0
	MOVL 4(SP), R9                     // v1
	MOVL 8(SP), R10                    // v2
	MOVL 12(SP), R11                   // v3

	MOVQ R8, R12
	MOVQ R9, R13
	SHLQ $18, R13
	ORQ R13, R12
	MOVQ R10, R13
	SHLQ $36, R13
	ORQ R13, R12
	MOVQ R11, R13
	SHLQ $54, R13
	ORQ R13, R12
	MOVQ R12, 0(AX)                    // store bytes 0..7
	SHRQ $10, R11
	MOVB R11, 8(AX)                    // store byte 8

	// Pack group 1: coefficients [4..7] → 9 bytes at dst[9..17]
	MOVL 16(SP), R8                    // v4
	MOVL 20(SP), R9                    // v5
	MOVL 24(SP), R10                   // v6
	MOVL 28(SP), R11                   // v7

	MOVQ R8, R12
	MOVQ R9, R13
	SHLQ $18, R13
	ORQ R13, R12
	MOVQ R10, R13
	SHLQ $36, R13
	ORQ R13, R12
	MOVQ R11, R13
	SHLQ $54, R13
	ORQ R13, R12
	MOVQ R12, 9(AX)                    // store bytes 9..16
	SHRQ $10, R11
	MOVB R11, 17(AX)                   // store byte 17

	ADDQ $32, BX
	ADDQ $18, AX
	DECL DX
	JNZ bitPackSigned17Loop

	VZEROUPPER
	RET
