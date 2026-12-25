//go:build arm64

#include "textflag.h"

// func ladd(c, a, b *fe)
TEXT ·ladd(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	0(R1), (R4, R5)
	LDP	0(R2), (R10, R11)
	LDP	16(R1), (R6, R7)
	LDP	16(R2), (R12, R13)
	LDP	32(R1), (R8, R9)
	LDP	32(R2), (R14, R15)
	ADDS	R10, R4
	ADCS	R11, R5
	ADCS	R12, R6
	ADCS	R13, R7
	ADCS	R14, R8
	ADC	R15, R9
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	STP	(R8, R9), 32(R0)
	RET
