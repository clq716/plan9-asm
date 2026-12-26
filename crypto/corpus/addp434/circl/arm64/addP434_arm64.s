//go:build arm64

#include "textflag.h"

// Words 3 to 6 of 2p, p = 2^216 * 3^137 - 1; word 0 is -2, words 1 and 2 are all ones.
DATA p2<>+0x00(SB)/8, $0xFB82ECF5C5FFFFFF
DATA p2<>+0x08(SB)/8, $0xF78CB8F062B15D47
DATA p2<>+0x10(SB)/8, $0xD9F8BFAD038A40AC
DATA p2<>+0x18(SB)/8, $0x0004683E4E2EE688
GLOBL p2<>(SB), RODATA|NOPTR, $32

// func addP434(z, x, y *Fp)
// s = x+y; z = s-2p if s >= 2p, else s
TEXT ·addP434(SB), NOSPLIT, $0-24
	MOVD	z+0(FP), R0
	MOVD	x+8(FP), R1
	MOVD	y+16(FP), R2
	LDP	0(R1), (R3, R4)
	LDP	16(R1), (R5, R6)
	LDP	32(R1), (R7, R8)
	MOVD	48(R1), R9
	LDP	0(R2), (R10, R11)
	LDP	16(R2), (R12, R13)
	LDP	32(R2), (R14, R15)
	MOVD	48(R2), R16
	MOVD	$p2<>(SB), R1
	LDP	0(R1), (R19, R20)
	LDP	16(R1), (R21, R22)
	ADDS	R10, R3
	ADCS	R11, R4
	ADCS	R12, R5
	ADCS	R13, R6
	ADCS	R14, R7
	ADCS	R15, R8
	ADCS	R16, R9
	// subtract 2p: adding 2 gives the same carries as subtracting the low words of 2p
	ADDS	$2, R3, R10
	ADCS	ZR, R4, R11
	ADCS	ZR, R5, R12
	SBCS	R19, R6, R13
	SBCS	R20, R7, R14
	SBCS	R21, R8, R15
	SBCS	R22, R9, R16
	CSEL	LO, R3, R10, R3
	CSEL	LO, R4, R11, R4
	CSEL	LO, R5, R12, R5
	CSEL	LO, R6, R13, R6
	CSEL	LO, R7, R14, R7
	CSEL	LO, R8, R15, R8
	CSEL	LO, R9, R16, R9
	STP	(R3, R4), 0(R0)
	STP	(R5, R6), 16(R0)
	STP	(R7, R8), 32(R0)
	MOVD	R9, 48(R0)
	RET
