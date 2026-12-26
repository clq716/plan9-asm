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

// func mulReduceADX(r *[4]uint64, a, b *[4]uint64)
TEXT ·mulReduceADX(SB), NOSPLIT, $0-24
	MOVQ  a+8(FP), SI
	MOVQ  b+16(FP), DI
	XORQ  BX, BX

	// Row 0: p0..p4 = a0*b.
	MOVQ   0(SI), DX
	MULXQ  0(DI), R8, CX
	MULXQ  8(DI), R9, R15
	ADCXQ  CX, R9
	MULXQ  16(DI), R10, CX
	ADCXQ  R15, R10
	MULXQ  24(DI), R11, R12
	ADCXQ  CX, R11
	ADCXQ  BX, R12

	// Row 1: p1..p4 += a1*b; new top p5 in R13.
	MOVQ   8(SI), DX
	MULXQ  0(DI), AX, CX
	ADOXQ  AX, R9
	MULXQ  8(DI), AX, R15
	ADCXQ  CX, AX
	ADOXQ  AX, R10
	MULXQ  16(DI), AX, CX
	ADCXQ  R15, AX
	ADOXQ  AX, R11
	MULXQ  24(DI), AX, R13
	ADCXQ  CX, AX
	ADOXQ  AX, R12
	ADCXQ  BX, R13
	ADOXQ  BX, R13

	// Row 2: p2..p5 += a2*b; new top p6 in R14.
	MOVQ   16(SI), DX
	MULXQ  0(DI), AX, CX
	ADOXQ  AX, R10
	MULXQ  8(DI), AX, R15
	ADCXQ  CX, AX
	ADOXQ  AX, R11
	MULXQ  16(DI), AX, CX
	ADCXQ  R15, AX
	ADOXQ  AX, R12
	MULXQ  24(DI), AX, R14
	ADCXQ  CX, AX
	ADOXQ  AX, R13
	ADCXQ  BX, R14
	ADOXQ  BX, R14

	// Row 3: p3..p6 += a3*b; new top p7 in R15.
	MOVQ   24(SI), DX
	MULXQ  0(DI), AX, CX
	ADOXQ  AX, R11
	MULXQ  8(DI), AX, R15
	ADCXQ  CX, AX
	ADOXQ  AX, R12
	MULXQ  16(DI), AX, CX
	ADCXQ  R15, AX
	ADOXQ  AX, R13
	MULXQ  24(DI), AX, R15
	ADCXQ  CX, AX
	ADOXQ  AX, R14
	ADCXQ  BX, R15
	ADOXQ  BX, R15

	REDUCE()
	RET
