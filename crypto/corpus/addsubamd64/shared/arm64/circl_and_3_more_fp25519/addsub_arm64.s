//go:build arm64

#include "textflag.h"

// func addsub(x, y *Elt)
// (x, y) = (x+y, x-y) mod 2^256-38, the same representatives as addsubAmd64.
TEXT ·addsub(SB), NOSPLIT, $0-16
	MOVD	x+0(FP), R0
	MOVD	y+8(FP), R1
	LDP	0(R0), (R4, R5)
	LDP	16(R0), (R6, R7)
	LDP	0(R1), (R8, R9)
	LDP	16(R1), (R10, R11)
	MOVD	$38, R3

	// sum; a carry out is worth 38 and is folded back twice
	ADDS	R8, R4, R12
	ADCS	R9, R5, R13
	ADCS	R10, R6, R14
	ADCS	R11, R7, R15
	CSEL	CS, R3, ZR, R16
	ADDS	R16, R12
	ADCS	ZR, R13
	ADCS	ZR, R14
	ADCS	ZR, R15
	CSEL	CS, R3, ZR, R16

	// difference; a borrow (carry clear) is worth 38
	SUBS	R8, R4
	SBCS	R9, R5
	SBCS	R10, R6
	SBCS	R11, R7
	CSEL	CC, R3, ZR, R17
	SUBS	R17, R4
	SBCS	ZR, R5
	SBCS	ZR, R6
	SBCS	ZR, R7
	CSEL	CC, R3, ZR, R17
	ADD	R16, R12
	SUB	R17, R4
	STP	(R12, R13), 0(R0)
	STP	(R14, R15), 16(R0)
	STP	(R4, R5), 0(R1)
	STP	(R6, R7), 16(R1)
	RET
