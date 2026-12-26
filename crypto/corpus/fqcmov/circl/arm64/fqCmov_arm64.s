//go:build arm64

#include "textflag.h"

// func fqCmov(c, a *Fq, b int)
// if b != 0 { *c = *a }, in constant time
TEXT ·fqCmov(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	0(R0), (R3, R4)
	LDP	16(R0), (R5, R6)
	LDP	0(R1), (R7, R8)
	LDP	16(R1), (R9, R10)
	CMP	$0, R2
	CSEL	NE, R7, R3, R3
	CSEL	NE, R8, R4, R4
	CSEL	NE, R9, R5, R5
	CSEL	NE, R10, R6, R6
	STP	(R3, R4), 0(R0)
	STP	(R5, R6), 16(R0)
	RET
