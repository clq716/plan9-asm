//go:build arm64

#include "textflag.h"

// One schoolbook row: (h,a3,a2,a1,a0) = (a3,a2,a1,a0) + x*y with x in R4-R7.
// a0 is final after the row; the carry limb lands in h.
#define mulRow(y, a0, a1, a2, a3, h) \
	MUL	y, R4, R12       \
	MUL	y, R5, R13       \
	MUL	y, R6, R14       \
	MUL	y, R7, R15       \
	ADDS	R12, a0          \
	UMULH	y, R4, R12       \
	ADCS	R13, a1          \
	UMULH	y, R5, R13       \
	ADCS	R14, a2          \
	UMULH	y, R6, R14       \
	ADCS	R15, a3          \
	UMULH	y, R7, h         \
	ADC	ZR, h            \
	ADDS	R12, a1          \
	ADCS	R13, a2          \
	ADCS	R14, a3          \
	ADC	ZR, h

// func mulArm64(z, x, y *Elt)
// z = x*y mod 2^256-38, any representative below 2^256 (same reduction steps as mulAmd64).
TEXT ·mulArm64(SB), NOSPLIT, $0-24
	MOVD	z+0(FP), R0
	MOVD	x+8(FP), R1
	MOVD	y+16(FP), R2
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	0(R2), (R8, R9)
	LDP	16(R2), (R10, R11)

	// row 0
	MUL	R8, R4, R16
	UMULH	R8, R4, R12
	MUL	R8, R5, R17
	UMULH	R8, R5, R13
	MUL	R8, R6, R19
	UMULH	R8, R6, R14
	MUL	R8, R7, R20
	UMULH	R8, R7, R21
	ADDS	R12, R17
	ADCS	R13, R19
	ADCS	R14, R20
	ADC	ZR, R21
	// rows 1-3
	mulRow(R9, R17, R19, R20, R21, R22)
	mulRow(R10, R19, R20, R21, R22, R23)
	mulRow(R11, R20, R21, R22, R23, R24)

	// fold the high half: 2^256 = 38 (mod p)
	MOVD	$38, R3
	MUL	R3, R21, R12
	MUL	R3, R22, R13
	MUL	R3, R23, R14
	MUL	R3, R24, R15
	ADDS	R12, R16
	UMULH	R3, R21, R12
	ADCS	R13, R17
	UMULH	R3, R22, R13
	ADCS	R14, R19
	UMULH	R3, R23, R14
	ADCS	R15, R20
	UMULH	R3, R24, R15
	ADC	ZR, R15
	ADDS	R12, R17
	ADCS	R13, R19
	ADCS	R14, R20
	ADC	ZR, R15
	// fold the remaining limb and the final carry
	MUL	R3, R15, R15
	ADDS	R15, R16
	ADCS	ZR, R17
	ADCS	ZR, R19
	ADCS	ZR, R20
	CSEL	CS, R3, ZR, R3
	ADD	R3, R16
	STP	(R16, R17), 0(R0)
	STP	(R19, R20), 16(R0)
	RET
