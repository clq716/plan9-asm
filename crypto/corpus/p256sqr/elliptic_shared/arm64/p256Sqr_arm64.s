//go:build arm64

#include "textflag.h"

// Clears the lowest word m by adding m*p = m*2^256 - m*2^224 + m*2^192 + m*2^96 - m:
// m*2^32 goes into a1:a2, m*R3 = m*(2^64-2^32+1) into a3 and the new top word m.
#define reduce(m, a1, a2, a3) \
	LSR	$32, m, R13      \
	SUB	m<<32, m, R14    \
	ADDS	m<<32, a1        \
	UMULH	R3, m, m         \
	ADCS	R13, a2          \
	ADCS	R14, a3          \
	ADC	ZR, m

// func p256Sqr(res, in []uint64)
TEXT ·p256Sqr(SB), NOSPLIT, $0-48
	MOVD	res_base+0(FP), R0
	MOVD	in_base+24(FP), R1
	MOVD	$0xffffffff00000001, R3
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)

	// products of different words: R17, R19, ..., R23 = words 1 to 6
	MUL	R4, R5, R17
	UMULH	R4, R5, R19
	MUL	R4, R6, R8
	UMULH	R4, R6, R20
	MUL	R4, R7, R9
	UMULH	R4, R7, R21
	MUL	R5, R7, R10
	UMULH	R5, R7, R22
	MUL	R6, R7, R11
	UMULH	R6, R7, R23
	ADDS	R8, R19
	MUL	R5, R6, R12
	ADCS	R9, R20
	UMULH	R5, R6, R13
	ADCS	R10, R21
	MUL	R4, R4, R16
	ADCS	R11, R22
	UMULH	R4, R4, R8
	ADC	ZR, R23
	ADDS	R12, R20
	MUL	R5, R5, R9
	ADCS	R13, R21
	UMULH	R5, R5, R10
	ADCS	ZR, R22
	MUL	R6, R6, R11
	ADC	ZR, R23

	// twice that plus the squares
	LSR	$63, R23, R24
	UMULH	R6, R6, R12
	EXTR	$63, R22, R23, R23
	EXTR	$63, R21, R22, R22
	MUL	R7, R7, R13
	EXTR	$63, R20, R21, R21
	EXTR	$63, R19, R20, R20
	UMULH	R7, R7, R14
	EXTR	$63, R17, R19, R19
	LSL	$1, R17
	ADDS	R8, R17
	ADCS	R9, R19
	ADCS	R10, R20
	ADCS	R11, R21
	ADCS	R12, R22
	ADCS	R13, R23
	ADC	R14, R24

	// The multiples of p that clear the words 0-3 leave their high part in
	// R16, R17, R19 and R20.
	reduce(R16, R17, R19, R20)
	reduce(R17, R19, R20, R16)
	reduce(R19, R20, R16, R17)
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
