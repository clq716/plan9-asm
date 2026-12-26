//go:build arm64

#include "textflag.h"

// func cswap(x, y *Elt, n uint)
// if n != 0 { *x, *y = *y, *x }, in constant time.
TEXT ·cswap(SB), NOSPLIT, $0-24
	MOVD	x+0(FP), R0
	MOVD	y+8(FP), R1
	MOVD	n+16(FP), R2
	LDP	0(R0), (R4, R5)
	LDP	16(R0), (R6, R7)
	LDP	0(R1), (R8, R9)
	LDP	16(R1), (R10, R11)
	CMP	$0, R2
	CSEL	NE, R8, R4, R12
	CSEL	NE, R9, R5, R13
	CSEL	NE, R10, R6, R14
	CSEL	NE, R11, R7, R15
	CSEL	NE, R4, R8, R8
	CSEL	NE, R5, R9, R9
	CSEL	NE, R6, R10, R10
	CSEL	NE, R7, R11, R11
	STP	(R12, R13), 0(R0)
	STP	(R14, R15), 16(R0)
	STP	(R8, R9), 0(R1)
	STP	(R10, R11), 16(R1)
	RET
