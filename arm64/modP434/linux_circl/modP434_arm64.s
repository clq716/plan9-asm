//go:build arm64

#include "textflag.h"

// Words 3 to 6 of p = 2^216 * 3^137 - 1; words 0 to 2 are all ones.
DATA p<>+0x00(SB)/8, $0xFDC1767AE2FFFFFF
DATA p<>+0x08(SB)/8, $0x7BC65C783158AEA3
DATA p<>+0x10(SB)/8, $0x6CFC5FD681C52056
DATA p<>+0x18(SB)/8, $0x0002341F27177344
GLOBL p<>(SB), RODATA|NOPTR, $32

// func modP434(x *Fp)
// x -= p if x >= p
TEXT ·modP434(SB), NOSPLIT, $0-8
	MOVD	x+0(FP), R0
	LDP	0(R0), (R1, R2)
	LDP	16(R0), (R3, R4)
	LDP	32(R0), (R5, R6)
	MOVD	48(R0), R7
	MOVD	$p<>(SB), R20
	LDP	0(R20), (R15, R16)
	LDP	16(R20), (R17, R19)
	// subtract p: adding 1 gives the same carries as subtracting the low words of p
	ADDS	$1, R1, R8
	ADCS	ZR, R2, R9
	ADCS	ZR, R3, R10
	SBCS	R15, R4, R11
	SBCS	R16, R5, R12
	SBCS	R17, R6, R13
	SBCS	R19, R7, R14
	CSEL	LO, R1, R8, R1
	CSEL	LO, R2, R9, R2
	CSEL	LO, R3, R10, R3
	CSEL	LO, R4, R11, R4
	CSEL	LO, R5, R12, R5
	CSEL	LO, R6, R13, R6
	CSEL	LO, R7, R14, R7
	STP	(R1, R2), 0(R0)
	STP	(R3, R4), 16(R0)
	STP	(R5, R6), 32(R0)
	MOVD	R7, 48(R0)
	RET
