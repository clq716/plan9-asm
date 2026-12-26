//go:build arm64

#include "textflag.h"

// a = a + x*y for one word y and x in R4-R7: the high halves go into a1..a3
// and the new top word h, the low halves into a0..a3.
#define mulRow(y, a0, a1, a2, a3, h) \
	MUL	y, R4, R12       \
	UMULH	y, R4, R25       \
	MUL	y, R5, R13       \
	UMULH	y, R5, R26       \
	MUL	y, R6, R14       \
	UMULH	y, R6, R1        \
	MUL	y, R7, R15       \
	UMULH	y, R7, h         \
	ADDS	R25, a1          \
	ADCS	R26, a2          \
	ADCS	R1, a3           \
	ADC	ZR, h            \
	ADDS	R12, a0          \
	ADCS	R13, a1          \
	ADCS	R14, a2          \
	ADCS	R15, a3          \
	ADC	ZR, h

// func mulReduce(r *[4]uint64, a, b *[4]uint64)
TEXT ·mulReduce(SB), NOSPLIT, $0-24
	MOVD	r+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	0(R2), (R8, R9)
	LDP	16(R2), (R10, R11)

	// 512-bit product in R16, R17, R19-R24
	MUL	R8, R4, R16
	UMULH	R8, R4, R12
	MUL	R8, R5, R17
	UMULH	R8, R5, R13
	MUL	R8, R6, R19
	UMULH	R8, R6, R14
	MUL	R8, R7, R20
	UMULH	R8, R7, R21
	ADDS	R12, R17
	ADCS	R13, R19
	ADCS	R14, R20
	ADC	ZR, R21
	mulRow(R9, R17, R19, R20, R21, R22)
	mulRow(R10, R19, R20, R21, R22, R23)
	mulRow(R11, R20, R21, R22, R23, R24)

	// fold the high half: 2^256 = R3 (mod p)
	MOVD	$0x1000003D1, R3
	MUL	R3, R21, R12
	MUL	R3, R22, R13
	MUL	R3, R23, R14
	MUL	R3, R24, R15
	ADDS	R12, R16
	UMULH	R3, R21, R12
	ADCS	R13, R17
	UMULH	R3, R22, R13
	ADCS	R14, R19
	UMULH	R3, R23, R14
	ADCS	R15, R20
	UMULH	R3, R24, R15
	ADC	ZR, R15
	ADDS	R12, R17
	ADCS	R13, R19
	ADCS	R14, R20
	ADC	ZR, R15

	// Now the value v = R20:R19:R17:R16 + R15*R3 is below 2p. Compute
	// v + R3 = v - p + 2^256. A carry shows that v >= p; otherwise take
	// R3 off again.
	ADD	$1, R15
	MUL	R3, R15, R12
	UMULH	R3, R15, R13
	ADDS	R12, R16
	ADCS	R13, R17
	ADCS	ZR, R19
	ADCS	ZR, R20
	CSEL	CS, ZR, R3, R12
	SUBS	R12, R16
	SBCS	ZR, R17
	SBCS	ZR, R19
	SBC	ZR, R20
	STP	(R16, R17), 0(R0)
	STP	(R19, R20), 16(R0)
	RET
