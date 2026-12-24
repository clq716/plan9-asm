// Copyright (c) 2026 The Decred developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

#include "textflag.h"

#define REDUCE() \
	MOVQ  $0x1000003D1, DX        \
	XORQ  CX, CX                  \
	\
	\ // First fold: t = (p0..p3) + c*(p4..p7) as 5 limbs in R12..R15,SI.
	MULXQ R12, R12, AX            \
	MULXQ R13, R13, BX            \
	ADCXQ AX,  R13                \
	MULXQ R14, R14, AX            \
	ADCXQ BX,  R14                \
	MULXQ R15, R15, SI            \
	ADCXQ AX,  R15                \
	ADCXQ CX,  SI                 \
	\
	ADOXQ R8,  R12                \
	ADOXQ R9,  R13                \
	ADOXQ R10, R14                \
	ADOXQ R11, R15                \
	ADOXQ CX,  SI                 \
	\
	\ // Second fold: t4*c back into the low limbs, carry kept in SI.
	MULXQ SI, AX, CX              \
	ADDQ  AX, R12                 \
	ADCQ  CX, R13                 \
	ADCQ  $0, R14                 \
	ADCQ  $0, R15                 \
	MOVQ  $0, SI                  \
	ADCQ  $0, SI                  \
	\
	\ // Constant-time conditional subtract of p.
	MOVQ  $0xFFFFFFFEFFFFFC2F, AX \
	MOVQ  R12, R8                 \
	SUBQ  AX,  R8                 \
	MOVQ  R13, R9                 \
	SBBQ  $-1, R9                 \
	MOVQ  R14, R10                \
	SBBQ  $-1, R10                \
	MOVQ  R15, R11                \
	SBBQ  $-1, R11                \
	MOVQ  SI,  AX                 \
	SBBQ  $0,  AX                 \
	CMOVQCC R8,  R12              \
	CMOVQCC R9,  R13              \
	CMOVQCC R10, R14              \
	CMOVQCC R11, R15              \
	\
	MOVQ  r+0(FP), AX             \
	MOVQ  R12, 0(AX)              \
	MOVQ  R13, 8(AX)              \
	MOVQ  R14, 16(AX)             \
	MOVQ  R15, 24(AX)

// func squareReduceADX(r *[4]uint64, a *[4]uint64)
TEXT ·squareReduceADX(SB), NOSPLIT, $0-16
	MOVQ   a+8(FP), AX
	MOVQ   0(AX), DX   // a0
	MOVQ   8(AX), SI   // a1
	MOVQ   16(AX), R8  // a2
	MOVQ   24(AX), DI  // a3
	XORQ   R13, R13
	XORQ   R15, R15
	XORQ   CX, CX

	// Off-diagonal upper-triangle products into p1..p6
	MULXQ  SI, R9, R10
	MULXQ  R8, BX, R11
	MULXQ  DI, AX, R12
	ADCXQ  BX, R10
	ADCXQ  AX, R11
	ADCXQ  CX, R12

	MOVQ   SI, DX
	MULXQ  R8, BX, AX
	ADOXQ  BX, R11
	ADOXQ  AX, R12
	ADOXQ  CX, R13
	MULXQ  DI, BX, AX
	ADDQ   BX, R12
	ADCXQ  AX, R13

	MOVQ   R8, DX
	MULXQ  DI, BX, R14
	ADDQ   BX, R13
	ADCXQ  CX, R14

	// Double p1..p6, capturing the top carry into p7
	ADDQ   R9, R9
	ADCXQ  R10, R10
	ADCXQ  R11, R11
	ADCXQ  R12, R12
	ADCXQ  R13, R13
	ADCXQ  R14, R14
	ADCXQ  R15, R15

	// Add the diagonal squares a[i]^2 at columns 0,2,4,6.
	MOVQ   a+8(FP), CX
	MOVQ   0(CX), DX
	MULXQ  DX, R8, BX
	ADDQ   BX, R9
	MOVQ   SI, DX
	MULXQ  DX, BX, AX
	ADCXQ  BX, R10
	ADCXQ  AX, R11
	MOVQ   16(CX), DX
	MULXQ  DX, BX, AX
	ADCXQ  BX, R12
	ADCXQ  AX, R13
	MOVQ   DI, DX
	MULXQ  DX, BX, AX
	ADCXQ  BX, R14
	ADCXQ  AX, R15

	REDUCE()
	RET
