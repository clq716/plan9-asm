//go:build arm64

#include "textflag.h"

// func mulA24(z, x *Elt)
// z = 121666*x mod 2^256-38, the same representative as mulA24Amd64.
TEXT ·mulA24(SB), NOSPLIT, $0-16
	MOVD	z+0(FP), R0
	MOVD	x+8(FP), R1
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	MOVD	$121666, R2
	MOVD	$38, R3
	MUL	R2, R4, R8
	UMULH	R2, R4, R12
	MUL	R2, R5, R9
	UMULH	R2, R5, R13
	MUL	R2, R6, R10
	UMULH	R2, R6, R14
	MUL	R2, R7, R11
	UMULH	R2, R7, R15
	ADDS	R12, R9
	ADCS	R13, R10
	ADCS	R14, R11
	ADC	ZR, R15

	// fold the top limb: 2^256 = 38 (mod p), then the last carry into limb 0
	MUL	R3, R15
	ADDS	R15, R8
	ADCS	ZR, R9
	ADCS	ZR, R10
	ADCS	ZR, R11
	CSEL	CS, R3, ZR, R12
	ADD	R12, R8
	STP	(R8, R9), 0(R0)
	STP	(R10, R11), 16(R0)
	RET
