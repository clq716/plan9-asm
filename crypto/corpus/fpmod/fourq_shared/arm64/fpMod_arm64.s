//go:build arm64

#include "textflag.h"

// func fpMod(c *Fp)
// c = c mod 2^127-1. For c < 2^128-1, c+1 has bit 127 set exactly if c >= p, and
// c+1 without this bit is c-p. 2^128-1 keeps its value.
TEXT ·fpMod(SB), NOSPLIT, $0-8
	MOVD	c+0(FP), R0
	LDP	(R0), (R1, R2)
	ADDS	$1, R1, R3
	ADCS	ZR, R2, R4
	AND	$0x7fffffffffffffff, R4, R5
	CSEL	MI, R3, R1, R1
	CSEL	MI, R5, R2, R2
	STP	(R1, R2), (R0)
	RET
