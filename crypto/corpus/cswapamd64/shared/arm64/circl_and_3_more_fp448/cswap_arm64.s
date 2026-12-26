//go:build arm64

#include "textflag.h"

// func cswap(x, y *Elt, n uint)
// if n != 0 { *x, *y = *y, *x }, in constant time.
TEXT ·cswap(SB), NOSPLIT, $0-24
	MOVD	x+0(FP), R0
	MOVD	y+8(FP), R1
	MOVD	n+16(FP), R2
	LDP	0(R0), (R3, R4)
	LDP	16(R0), (R5, R6)
	LDP	32(R0), (R7, R8)
	MOVD	48(R0), R9
	LDP	0(R1), (R10, R11)
	LDP	16(R1), (R12, R13)
	LDP	32(R1), (R14, R15)
	MOVD	48(R1), R16
	CMP	$0, R2
	CSEL	NE, R10, R3, R17
	CSEL	NE, R11, R4, R19
	CSEL	NE, R12, R5, R20
	CSEL	NE, R13, R6, R21
	CSEL	NE, R14, R7, R22
	CSEL	NE, R15, R8, R23
	CSEL	NE, R16, R9, R24
	CSEL	NE, R3, R10, R10
	CSEL	NE, R4, R11, R11
	CSEL	NE, R5, R12, R12
	CSEL	NE, R6, R13, R13
	CSEL	NE, R7, R14, R14
	CSEL	NE, R8, R15, R15
	CSEL	NE, R9, R16, R16
	STP	(R17, R19), 0(R0)
	STP	(R20, R21), 16(R0)
	STP	(R22, R23), 32(R0)
	MOVD	R24, 48(R0)
	STP	(R10, R11), 0(R1)
	STP	(R12, R13), 16(R1)
	STP	(R14, R15), 32(R1)
	MOVD	R16, 48(R1)
	RET
