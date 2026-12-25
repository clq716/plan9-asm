// Origin: Consensys-Incorporated/gnark-crypto, field/asm/element_6w/element_6w_arm64.s (Apache-2.0).

// Copyright 2020-2025 Consensys Software Inc.
// Licensed under the Apache License, Version 2.0. See the LICENSE file of consensys/gnark-crypto.
// Function mul of field/asm/element_6w/element_6w_arm64.s, unchanged except for its name. Baseline for the benchmark only.

#include "textflag.h"
#include "go_asm.h"

// mul(res, x, y *Element)
// Algorithm 2 of Faster Montgomery Multiplication and Multi-Scalar-Multiplication for SNARKS
// by Y. El Housni and G. Botrel https://doi.org/10.46586/tches.v2023.i3.504-521
TEXT ·Mul(SB), NOFRAME|NOSPLIT, $0-24
#define DIVSHIFT() \
	MUL   R17, R16, R0 \
	ADDS  R0, R8, R8   \
	MUL   R19, R16, R0 \
	ADCS  R0, R9, R9   \
	MUL   R20, R16, R0 \
	ADCS  R0, R10, R10 \
	MUL   R21, R16, R0 \
	ADCS  R0, R11, R11 \
	MUL   R22, R16, R0 \
	ADCS  R0, R12, R12 \
	MUL   R23, R16, R0 \
	ADCS  R0, R13, R13 \
	ADC   R14, ZR, R14 \
	UMULH R17, R16, R0 \
	ADDS  R0, R9, R8   \
	UMULH R19, R16, R0 \
	ADCS  R0, R10, R9  \
	UMULH R20, R16, R0 \
	ADCS  R0, R11, R10 \
	UMULH R21, R16, R0 \
	ADCS  R0, R12, R11 \
	UMULH R22, R16, R0 \
	ADCS  R0, R13, R12 \
	UMULH R23, R16, R0 \
	ADCS  R0, R14, R13 \

#define MUL_WORD_N() \
	MUL   R2, R1, R0   \
	ADDS  R0, R8, R8   \
	MUL   R8, R15, R16 \
	MUL   R3, R1, R0   \
	ADCS  R0, R9, R9   \
	MUL   R4, R1, R0   \
	ADCS  R0, R10, R10 \
	MUL   R5, R1, R0   \
	ADCS  R0, R11, R11 \
	MUL   R6, R1, R0   \
	ADCS  R0, R12, R12 \
	MUL   R7, R1, R0   \
	ADCS  R0, R13, R13 \
	ADC   ZR, ZR, R14  \
	UMULH R2, R1, R0   \
	ADDS  R0, R9, R9   \
	UMULH R3, R1, R0   \
	ADCS  R0, R10, R10 \
	UMULH R4, R1, R0   \
	ADCS  R0, R11, R11 \
	UMULH R5, R1, R0   \
	ADCS  R0, R12, R12 \
	UMULH R6, R1, R0   \
	ADCS  R0, R13, R13 \
	UMULH R7, R1, R0   \
	ADC   R0, R14, R14 \
	DIVSHIFT()         \

#define MUL_WORD_0() \
	MUL   R2, R1, R8   \
	MUL   R3, R1, R9   \
	MUL   R4, R1, R10  \
	MUL   R5, R1, R11  \
	MUL   R6, R1, R12  \
	MUL   R7, R1, R13  \
	UMULH R2, R1, R0   \
	ADDS  R0, R9, R9   \
	UMULH R3, R1, R0   \
	ADCS  R0, R10, R10 \
	UMULH R4, R1, R0   \
	ADCS  R0, R11, R11 \
	UMULH R5, R1, R0   \
	ADCS  R0, R12, R12 \
	UMULH R6, R1, R0   \
	ADCS  R0, R13, R13 \
	UMULH R7, R1, R0   \
	ADC   R0, ZR, R14  \
	MUL   R8, R15, R16 \
	DIVSHIFT()         \

	MOVD y+16(FP), R24
	MOVD x+8(FP), R0
	LDP  0(R0), (R2, R3)
	LDP  16(R0), (R4, R5)
	LDP  32(R0), (R6, R7)
	MOVD 0(R24), R1
	MOVD $const_qInvNeg, R15
	LDP  ·qElement+0(SB), (R17, R19)
	LDP  ·qElement+16(SB), (R20, R21)
	LDP  ·qElement+32(SB), (R22, R23)
	MUL_WORD_0()
	MOVD 8(R24), R1
	MUL_WORD_N()
	MOVD 16(R24), R1
	MUL_WORD_N()
	MOVD 24(R24), R1
	MUL_WORD_N()
	MOVD 32(R24), R1
	MUL_WORD_N()
	MOVD 40(R24), R1
	MUL_WORD_N()

	// reduce if necessary
	SUBS R17, R8, R17
	SBCS R19, R9, R19
	SBCS R20, R10, R20
	SBCS R21, R11, R21
	SBCS R22, R12, R22
	SBCS R23, R13, R23
	MOVD res+0(FP), R0
	CSEL CS, R17, R8, R8
	CSEL CS, R19, R9, R9
	STP  (R8, R9), 0(R0)
	CSEL CS, R20, R10, R10
	CSEL CS, R21, R11, R11
	STP  (R10, R11), 16(R0)
	CSEL CS, R22, R12, R12
	CSEL CS, R23, R13, R13
	STP  (R12, R13), 32(R0)
	RET
