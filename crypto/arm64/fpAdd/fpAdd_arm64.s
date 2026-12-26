//go:build arm64

#include "textflag.h"

// c1:c0 = c1:c0 with bit 127 cleared and added at bit 0, since 2^127 = 1.
#define fold(c0, c1, t) \
	CMN	c1, c1           \
	AND	$0x7fffffffffffffff, c1, t \
	ADCS	ZR, c0           \
	ADC	ZR, t, c1

// func fpAdd(c, a, b *Fp)
// c = a+b mod 2^127-1
TEXT ·fpAdd(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	(R1), (R4, R5)
	LDP	(R2), (R6, R7)
	ADDS	R6, R4
	ADC	R7, R5
	fold(R4, R5, R3)
	STP	(R4, R5), (R0)
	RET
