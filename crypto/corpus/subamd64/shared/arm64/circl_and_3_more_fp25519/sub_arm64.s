//go:build arm64

#include "textflag.h"

// func sub(z, x, y *Elt)
// z = x-y mod 2^256-38, the same representative as subAmd64.
TEXT ·sub(SB), NOSPLIT, $0-24
	MOVD	z+0(FP), R0
	MOVD	x+8(FP), R1
	MOVD	y+16(FP), R2
	LDP	0(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	0(R2), (R8, R9)
	LDP	16(R2), (R10, R11)
	MOVD	$38, R3

	SUBS	R8, R4
	SBCS	R9, R5
	SBCS	R10, R6
	SBCS	R11, R7

	// a borrow is worth 38 (carry clear means borrow); after a second one limb 0 is large
	CSEL	CC, R3, ZR, R12
	SUBS	R12, R4
	SBCS	ZR, R5
	SBCS	ZR, R6
	SBCS	ZR, R7
	CSEL	CC, R3, ZR, R12
	SUB	R12, R4
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	RET
