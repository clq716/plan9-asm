//go:build arm64

#include "textflag.h"

// func cmov(x, y *Elt, n uint)
// if n != 0 { *x = *y }, in constant time.
TEXT ·cmov(SB), NOSPLIT, $0-24
	MOVD	x+0(FP), R0
	MOVD	y+8(FP), R1
	MOVD	n+16(FP), R2
	LDP	0(R0), (R4, R5)
	LDP	16(R0), (R6, R7)
	LDP	0(R1), (R8, R9)
	LDP	16(R1), (R10, R11)
	CMP	$0, R2
	CSEL	NE, R8, R4, R4
	CSEL	NE, R9, R5, R5
	CSEL	NE, R10, R6, R6
	CSEL	NE, R11, R7, R7
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	RET
