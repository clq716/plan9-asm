//go:build arm64

#include "textflag.h"

// a = a + x*y for one word y and x in R4-R7: the low halves go into a0..a3,
// the high halves into a1..a3 and the new top word h.
#define mulRow(y, a0, a1, a2, a3, h) \
	MUL	y, R4, R12       \
	MUL	y, R5, R13       \
	MUL	y, R6, R14       \
	MUL	y, R7, R15       \
	ADDS	R12, a0          \
	UMULH	y, R4, R12       \
	ADCS	R13, a1          \
	UMULH	y, R5, R13       \
	ADCS	R14, a2          \
	UMULH	y, R6, R14       \
	ADCS	R15, a3          \
	UMULH	y, R7, h         \
	ADC	ZR, h            \
	ADDS	R12, a1          \
	ADCS	R13, a2          \
	ADCS	R14, a3          \
	ADC	ZR, h

// Clears the lowest word m by adding m*p = m*2^256 - m*2^224 + m*2^192 + m*2^96 - m:
// m*2^32 goes into a1:a2, m*R3 = m*(2^64-2^32+1) into a3 and the new top word m.
#define reduce(m, a1, a2, a3) \
	LSL	$32, m, R12      \
	ADDS	R12, a1          \
	LSR	$32, m, R13      \
	SUB	R12, m, R14      \
	ADCS	R13, a2          \
	UMULH	R3, m, m         \
	ADCS	R14, a3          \
	ADC	ZR, m

// func p256Mul(res, in1, in2 []uint64)
TEXT ·p256Mul(SB), NOSPLIT, $0-72
	MOVD	res_base+0(FP), R0
	MOVD	in1_base+24(FP), R1
	MOVD	in2_base+48(FP), R2
	MOVD	$0xffffffff00000001, R3
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	0(R2), (R8, R9)
	LDP	16(R2), (R10, R11)

	// The words 4-7 of the product stay in R21-R24, those of the multiples of
	// p that clear the words 0-3 are collected in R16, R17, R19 and R20.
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
	reduce(R16, R17, R19, R20)
	mulRow(R9, R17, R19, R20, R21, R22)
	reduce(R17, R19, R20, R16)
	mulRow(R10, R19, R20, R21, R22, R23)
	reduce(R19, R20, R16, R17)
	mulRow(R11, R20, R21, R22, R23, R24)
	reduce(R20, R16, R17, R19)

	// Add both parts, the sum is below 2^256 + p.
	MOVD	$0x00000000ffffffff, R2
	ADDS	R21, R16
	ADCS	R22, R17
	ADCS	R23, R19
	ADCS	R24, R20
	ADC	ZR, ZR, R8

	// Subtract p once if that does not borrow.
	ADDS	$1, R16, R12
	SBCS	R2, R17, R13
	SBCS	ZR, R19, R14
	SBCS	R3, R20, R15
	SBCS	ZR, R8, ZR
	CSEL	CS, R12, R16, R16
	CSEL	CS, R13, R17, R17
	CSEL	CS, R14, R19, R19
	CSEL	CS, R15, R20, R20
	STP	(R16, R17), 0(R0)
	STP	(R19, R20), 16(R0)
	RET
