//go:build arm64

#include "textflag.h"

// c1:c0 = c1:c0 with bit 127 cleared and added at bit 0, since 2^127 = 1.
#define fold(c0, c1, t) \
	CMN	c1, c1           \
	AND	$0x7fffffffffffffff, c1, t \
	ADCS	ZR, c0           \
	ADC	ZR, t, c1

// func fpSqr(c, a *Fp)
// c = a*a mod 2^127-1
TEXT ·fpSqr(SB), NOSPLIT, $0-16
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	LDP	(R1), (R4, R5)
	LSL	$1, R5, R6	// a1 < 2^63
	MUL	R4, R6, R8
	UMULH	R4, R6, R9
	MUL	R4, R4, R12
	UMULH	R4, R4, R13
	MUL	R5, R5, R14
	UMULH	R5, R5, R15
	ADDS	R8, R13
	ADCS	R9, R14
	ADC	ZR, R15
	// high part (product >> 127) plus low 127 bits
	EXTR	$63, R13, R14, R16
	EXTR	$63, R14, R15, R17
	AND	$0x7fffffffffffffff, R13
	ADDS	R16, R12
	ADC	R17, R13
	fold(R12, R13, R3)
	STP	(R12, R13), (R0)
	RET
