//go:build arm64

#include "textflag.h"

// x1:x0 = a0*b1 + a1*b0, the middle limbs of (a1,a0)*(b1,b0). Both numbers are
// below 2^127, so the sum is below 2^128.
#define cross(a0, a1, b0, b1, x0, x1, t0, t1) \
	MUL	a0, b1, x0       \
	MUL	a1, b0, t0       \
	UMULH	a0, b1, x1       \
	UMULH	a1, b0, t1       \
	ADDS	t0, x0           \
	ADC	t1, x1

// p3:p2:p1:p0 += x1:x0 << 64
#define middle(x0, x1, p1, p2, p3) \
	ADDS	x0, p1           \
	ADCS	x1, p2           \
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

// func fqSqr(c, a *Fq)
// c = a*a in GF(p^2), p = 2^127-1, i^2 = -1:
// c0 = (a0+a1)*(a0-a1), c1 = 2*a0*a1
TEXT ·fqSqr(SB), NOSPLIT, $0-16
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	LDP	(R1), (R4, R5)
	LDP	16(R1), (R6, R7)

	// R9:R8 = a0-a1 mod p
	SUBS	R6, R4, R8
	SBCS	R7, R5, R9
	AND	$0x7fffffffffffffff, R9
	SBCS	ZR, R8
	SBC	ZR, R9
	// R11:R10 = a0+a1, may need all 128 bits
	ADDS	R6, R4, R10
	ADC	R7, R5, R11

	// R24:R23:R22:R21 = a0*a1 < 2^254, multiplied while a0-a1 is not yet known
	cross(R4, R5, R6, R7, R2, R3, R1, R26)
	MUL	R4, R6, R21
	UMULH	R4, R6, R22
	MUL	R5, R7, R23
	UMULH	R5, R7, R24

	// R15:R14:R13:R12 = (a0+a1)*(a0-a1) < 2^255
	MUL	R8, R10, R12
	UMULH	R8, R10, R13
	MUL	R9, R10, R16
	UMULH	R9, R10, R17
	MUL	R8, R11, R19
	UMULH	R8, R11, R20
	MUL	R9, R11, R14
	UMULH	R9, R11, R15

	middle(R2, R3, R22, R23, R24)
	middle(R16, R17, R13, R14, R15)
	middle(R19, R20, R13, R14, R15)
	reduce(R12, R13, R14, R15, R25, R26, R16, R17)

	// low 127 bits and high 128 bits of 2*a0*a1
	EXTR	$62, R23, R24, R17
	EXTR	$62, R22, R23, R16
	EXTR	$63, R21, R22, R2
	LSL	$1, R21, R1
	CMN	R17, R17
	AND	$0x7fffffffffffffff, R2
	AND	$0x7fffffffffffffff, R17
	ADCS	R16, R1
	ADC	R17, R2
	fold(R1, R2, R16)
	STP	(R25, R26), (R0)
	STP	(R1, R2), 16(R0)
	RET
