//go:build arm64

#include "textflag.h"

// func ldouble(c, a *fe)
TEXT ·ldouble(SB), NOSPLIT, $0-16
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	32(R1), (R8, R9)
	EXTR	$63, R8, R9, R9
	EXTR	$63, R7, R8, R8
	EXTR	$63, R6, R7, R7
	EXTR	$63, R5, R6, R6
	EXTR	$63, R4, R5, R5
	LSL	$1, R4, R4
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	STP	(R8, R9), 32(R0)
	RET
