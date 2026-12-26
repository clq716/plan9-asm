//go:build arm64

#include "textflag.h"

// c1:c0 = c1:c0 with bit 127 cleared and added at bit 0, since 2^127 = 1.
#define fold(c0, c1, t) \
	CMN	c1, c1           \
	AND	$0x7fffffffffffffff, c1, t \
	ADCS	ZR, c0           \
	ADC	ZR, t, c1

// func fqAdd(c, a, b *Fq)
// c = a+b in GF(p^2), p = 2^127-1: two independent additions
TEXT ·fqAdd(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	(R2), (R8, R9)
	LDP	16(R2), (R10, R11)
	ADDS	R8, R4
	ADC	R9, R5
	ADDS	R10, R6
	ADC	R11, R7
	fold(R4, R5, R3)
	fold(R6, R7, R3)
	STP	(R4, R5), (R0)
	STP	(R6, R7), 16(R0)
	RET
