//go:build arm64

#include "textflag.h"

// func lsubAssign(a, b *fe)
TEXT ·lsubAssign(SB), NOSPLIT, $0-16
	MOVD	a+0(FP), R0
	MOVD	b+8(FP), R1
	LDP	0(R0), (R4, R5)
	LDP	0(R1), (R10, R11)
	LDP	16(R0), (R6, R7)
	LDP	16(R1), (R12, R13)
	LDP	32(R0), (R8, R9)
	LDP	32(R1), (R14, R15)
	SUBS	R10, R4
	SBCS	R11, R5
	SBCS	R12, R6
	SBCS	R13, R7
	SBCS	R14, R8
	SBC	R15, R9
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	STP	(R8, R9), 32(R0)
	RET
