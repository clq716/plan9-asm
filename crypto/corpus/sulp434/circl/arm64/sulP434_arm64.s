//go:build arm64

#include "textflag.h"

// Words 3 to 6 of p = 2^216 * 3^137 - 1; words 0 to 2 are all ones.
DATA p<>+0x00(SB)/8, $0xFDC1767AE2FFFFFF
DATA p<>+0x08(SB)/8, $0x7BC65C783158AEA3
DATA p<>+0x10(SB)/8, $0x6CFC5FD681C52056
DATA p<>+0x18(SB)/8, $0x0002341F27177344
GLOBL p<>(SB), RODATA|NOPTR, $32

// func sulP434(z, x, y *FpX2)
// d = x-y; z = d+p*2^448 if x < y, else d
TEXT ·sulP434(SB), NOSPLIT, $0-24
	MOVD	z+0(FP), R0
	MOVD	x+8(FP), R1
	MOVD	y+16(FP), R2
	LDP	0(R1), (R3, R4)
	LDP	16(R1), (R5, R6)
	LDP	32(R1), (R7, R8)
	LDP	48(R1), (R9, R10)
	LDP	0(R2), (R11, R12)
	LDP	16(R2), (R13, R14)
	LDP	32(R2), (R15, R16)
	LDP	48(R2), (R17, R19)
	SUBS	R11, R3
	SBCS	R12, R4
	SBCS	R13, R5
	SBCS	R14, R6
	SBCS	R15, R7
	SBCS	R16, R8
	SBCS	R17, R9
	SBCS	R19, R10
	STP	(R3, R4), 0(R0)
	STP	(R5, R6), 16(R0)
	STP	(R7, R8), 32(R0)
	LDP	64(R1), (R3, R4)
	LDP	80(R1), (R5, R6)
	LDP	96(R1), (R7, R8)
	LDP	64(R2), (R11, R12)
	LDP	80(R2), (R13, R14)
	LDP	96(R2), (R15, R16)
	SBCS	R11, R3
	SBCS	R12, R4
	SBCS	R13, R5
	SBCS	R14, R6
	SBCS	R15, R7
	SBCS	R16, R8
	SBC	ZR, ZR, R1
	MOVD	$p<>(SB), R2
	LDP	0(R2), (R20, R21)
	LDP	16(R2), (R22, R23)
	// add p to the upper half: subtracting 1 gives the same carries as adding the low words of p
	SUBS	$1, R10, R11
	SBCS	ZR, R3, R12
	SBCS	ZR, R4, R13
	ADCS	R20, R5, R14
	ADCS	R21, R6, R15
	ADCS	R22, R7, R16
	ADC	R23, R8, R17
	CMP	$0, R1
	CSEL	NE, R11, R10, R10
	CSEL	NE, R12, R3, R3
	CSEL	NE, R13, R4, R4
	CSEL	NE, R14, R5, R5
	CSEL	NE, R15, R6, R6
	CSEL	NE, R16, R7, R7
	CSEL	NE, R17, R8, R8
	STP	(R9, R10), 48(R0)
	STP	(R3, R4), 64(R0)
	STP	(R5, R6), 80(R0)
	STP	(R7, R8), 96(R0)
	RET
