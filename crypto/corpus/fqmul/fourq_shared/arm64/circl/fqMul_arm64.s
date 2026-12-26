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

// c1:c0 = (p3:p2:p1:p0) mod 2^127-1 for a number below 2^255: the low 127 bits
// plus the high 128 bits; the top one of these is worth 1 and enters as carry.
#define reduce(p0, p1, p2, p3, c0, c1, h0, h1) \
	EXTR	$63, p2, p3, h1  \
	EXTR	$63, p1, p2, h0  \
	AND	$0x7fffffffffffffff, p1, c1 \
	CMN	h1, h1           \
	AND	$0x7fffffffffffffff, h1 \
	ADCS	h0, p0, c0       \
	ADC	h1, c1           \
	fold(c0, c1, h0)

// func fqMul(c, a, b *Fq)
// c = a*b in GF(p^2), p = 2^127-1, i^2 = -1, with three 128x128-bit products:
// c0 = a0*b0 - a1*b1, c1 = (a0+a1)*(b0+b1) - a0*b0 - a1*b1
TEXT ·fqMul(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	(R2), (R8, R9)
	LDP	16(R2), (R10, R11)
	ADDS	R6, R4, R1
	ADC	R7, R5, R2
	ADDS	R10, R8, R3
	ADC	R11, R9, R26

	// R15:R14:R13:R12 = (a0+a1)*(b0+b1) < 2^256
	MUL	R1, R26, R16
	UMULH	R1, R26, R17
	MUL	R2, R3, R19
	UMULH	R2, R3, R20
	MUL	R1, R3, R12
	UMULH	R1, R3, R13
	MUL	R2, R26, R14
	UMULH	R2, R26, R15
	ADDS	R16, R13
	ADCS	R17, R14
	ADC	ZR, R15
	ADDS	R19, R13
	ADCS	R20, R14
	ADC	ZR, R15

	// R24:R23:R22:R21 = a0*b0 < 2^254
	product(R4, R5, R8, R9, R21, R22, R23, R24, R16, R17, R19, R20)
	SUBS	R21, R12
	SBCS	R22, R13
	SBCS	R23, R14
	SBC	R24, R15

	// R25:R3:R2:R1 = a1*b1 < 2^254
	product(R6, R7, R10, R11, R1, R2, R3, R25, R16, R17, R19, R20)
	SUBS	R1, R12
	SBCS	R2, R13
	SBCS	R3, R14
	SBC	R25, R15

	reduce(R12, R13, R14, R15, R8, R9, R10, R11)

	// R24:R23:R22:R21 = a0*b0 - a1*b1, a signed number of at most 254 bits
	SUBS	R1, R21
	SBCS	R2, R22
	SBCS	R3, R23
	SBCS	R25, R24
	// c0 = low 127 bits + bits 127-253 - borrow. First compute this plus 1:
	// the carry flag is 1 - borrow.
	EXTR	$63, R22, R23, R16
	EXTR	$63, R23, R24, R17
	AND	$0x7fffffffffffffff, R22
	AND	$0x7fffffffffffffff, R17
	ADCS	R16, R21
	ADC	R17, R22
	// If bit 127 is set, clearing it subtracts p and the wanted 1, else subtract 1.
	CMN	R22, R22
	AND	$0x7fffffffffffffff, R22
	SBCS	ZR, R21
	SBC	ZR, R22

	STP	(R21, R22), (R0)
	STP	(R8, R9), 16(R0)
	RET
