#include "textflag.h"

// func gfpSub(c, a, b *gfP)
//
// a-b and a-b+p are computed by two carry chains that overlap: the second one starts as
// soon as the lowest word of the difference is known. The borrow then selects the result.
// Straight-line code without data-dependent branches or addresses.
TEXT ·gfpSub(SB), NOSPLIT|NOFRAME, $0-24
	MOVD	a+8(FP), R0
	MOVD	b+16(FP), R1
	MOVD	$·p2(SB), R2
	LDP	(R0), (R3, R4)
	LDP	16(R0), (R5, R6)
	LDP	(R1), (R7, R8)
	LDP	16(R1), (R9, R10)
	LDP	(R2), (R11, R12)
	LDP	16(R2), (R13, R14)
	MOVD	c+0(FP), R0
	SUBS	R7, R3, R3
	SBCS	R8, R4, R4
	SBCS	R9, R5, R5
	SBCS	R10, R6, R6
	CSETM	CC, R7 // borrow

	ADDS	R11, R3, R11
	ADCS	R12, R4, R12
	ADCS	R13, R5, R13
	ADC	R14, R6, R14

	CMP	$0, R7
	CSEL	NE, R11, R3, R3
	CSEL	NE, R12, R4, R4
	CSEL	NE, R13, R5, R5
	CSEL	NE, R14, R6, R6
	STP	(R3, R4), (R0)
	STP	(R5, R6), 16(R0)
	RET
