//go:build arm64

#include "textflag.h"

// The product (p3,p2,p1,p0) = (a1,a0) * (b1,b0) of two numbers below 2^127.
// The two middle products add up to less than 2^128.
#define product(a0, a1, b0, b1, p0, p1, p2, p3, t0, t1, t2, t3) \
	MUL	a0, b1, t0       \
	MUL	a1, b0, t2       \
	UMULH	a0, b1, t1       \
	UMULH	a1, b0, t3       \
	MUL	a0, b0, p0       \
	UMULH	a0, b0, p1       \
	ADDS	t2, t0           \
	MUL	a1, b1, p2       \
	ADC	t3, t1           \
	UMULH	a1, b1, p3       \
	ADDS	t0, p1           \
	ADCS	t1, p2           \
	ADC	ZR, p3

// c1:c0 = c1:c0 with bit 127 cleared and added at bit 0, since 2^127 = 1.
#define fold(c0, c1, t) \
	CMN	c1, c1           \
	AND	$0x7fffffffffffffff, c1, t \
	ADCS	ZR, c0           \
	ADC	ZR, t, c1

// func fpMul(c, a, b *Fp)
// c = a*b mod 2^127-1
TEXT ·fpMul(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	(R1), (R4, R5)
	LDP	(R2), (R6, R7)
	product(R4, R5, R6, R7, R12, R13, R14, R15, R8, R9, R10, R11)
	// high part (product >> 127) plus low 127 bits
	EXTR	$63, R13, R14, R16
	EXTR	$63, R14, R15, R17
	AND	$0x7fffffffffffffff, R13
	ADDS	R16, R12
	ADC	R17, R13
	fold(R12, R13, R3)
	STP	(R12, R13), (R0)
	RET
