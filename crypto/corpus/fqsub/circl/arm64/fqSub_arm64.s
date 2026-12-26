//go:build arm64

#include "textflag.h"

// func fqSub(c, a, b *Fq)
// c = a-b in GF(p^2), p = 2^127-1: two independent subtractions
TEXT ·fqSub(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	LDP	(R2), (R8, R9)
	LDP	16(R2), (R10, R11)
	SUBS	R8, R4
	SBCS	R9, R5
	// Operands are at most p, so bit 127 of the difference is set exactly if there
	// was a borrow. Clear it and subtract the borrow at bit 0, since 2^127 = 1.
	AND	$0x7fffffffffffffff, R5
	SBCS	ZR, R4
	SBC	ZR, R5
	SUBS	R10, R6
	SBCS	R11, R7
	AND	$0x7fffffffffffffff, R7
	SBCS	ZR, R6
	SBC	ZR, R7
	STP	(R4, R5), (R0)
	STP	(R6, R7), 16(R0)
	RET
