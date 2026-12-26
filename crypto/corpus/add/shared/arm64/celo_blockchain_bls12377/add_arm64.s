//go:build arm64

#include "textflag.h"

// The BLS12-377 base field modulus p, least significant limb first.
DATA modulus<>+0(SB)/8, $0x8508c00000000001
DATA modulus<>+8(SB)/8, $0x170b5d4430000000
DATA modulus<>+16(SB)/8, $0x1ef3622fba094800
DATA modulus<>+24(SB)/8, $0x1a22d9f300f5138f
DATA modulus<>+32(SB)/8, $0xc63b05c06ca1493b
DATA modulus<>+40(SB)/8, $0x01ae3a4617c510ea
GLOBL modulus<>(SB), RODATA|NOPTR, $48

// func add(c, a, b *fe)
TEXT ·add(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	MOVD	$modulus<>(SB), R3
	LDP	0(R1), (R4, R5)
	LDP	0(R2), (R10, R11)
	LDP	0(R3), (R16, R17)
	LDP	16(R1), (R6, R7)
	LDP	16(R2), (R12, R13)
	LDP	16(R3), (R19, R20)
	LDP	32(R1), (R8, R9)
	LDP	32(R2), (R14, R15)
	LDP	32(R3), (R21, R22)
	ADDS	R10, R4
	ADCS	R11, R5
	ADCS	R12, R6
	ADCS	R13, R7
	ADCS	R14, R8
	ADC	R15, R9
	// t = sum - p, keep it unless it borrows
	SUBS	R16, R4, R10
	SBCS	R17, R5, R11
	SBCS	R19, R6, R12
	SBCS	R20, R7, R13
	SBCS	R21, R8, R14
	SBCS	R22, R9, R15
	CSEL	HS, R10, R4, R4
	CSEL	HS, R11, R5, R5
	CSEL	HS, R12, R6, R6
	CSEL	HS, R13, R7, R7
	CSEL	HS, R14, R8, R8
	CSEL	HS, R15, R9, R9
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	STP	(R8, R9), 32(R0)
	RET
