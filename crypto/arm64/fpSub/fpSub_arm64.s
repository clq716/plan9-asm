//go:build arm64

#include "textflag.h"

// func fpSub(c, a, b *Fp)
// c = a-b mod p, p = 2^127-1
TEXT ·fpSub(SB), NOSPLIT, $0-24
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	LDP	(R1), (R4, R5)
	LDP	(R2), (R6, R7)
	SUBS	R6, R4
	SBCS	R7, R5
	// Operands are at most p, so bit 127 of the difference is set exactly if there
	// was a borrow. Clear it and subtract the borrow at bit 0, since 2^127 = 1.
	AND	$0x7fffffffffffffff, R5
	SBCS	ZR, R4
	SBC	ZR, R5
	STP	(R4, R5), (R0)
	RET
