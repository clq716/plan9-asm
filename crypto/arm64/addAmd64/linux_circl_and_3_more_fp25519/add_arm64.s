//go:build arm64

#include "textflag.h"

// func add(z, x, y *Elt)
// z = x+y mod 2^256-38, the same representative as addAmd64.
TEXT ·add(SB), NOSPLIT, $0-24
	MOVD	z+0(FP), R0
	MOVD	x+8(FP), R1
	MOVD	y+16(FP), R2
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	0(R2), (R8, R9)
	LDP	16(R2), (R10, R11)
	MOVD	$38, R3

	ADDS	R8, R4
	ADCS	R9, R5
	ADCS	R10, R6
	ADCS	R11, R7

	// a carry out is worth 38; a second one leaves limb 0 below 38
	CSEL	CS, R3, ZR, R12
	ADDS	R12, R4
	ADCS	ZR, R5
	ADCS	ZR, R6
	ADCS	ZR, R7
	CSEL	CS, R3, ZR, R12
	ADD	R12, R4
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	RET
