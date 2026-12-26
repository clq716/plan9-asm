//go:build arm64

#include "textflag.h"

// func fpHlf(c, a *Fp)
// c = a/2 mod 2^127-1: the low 127 bits rotated right by one.
TEXT ·fpHlf(SB), NOSPLIT, $0-16
	MOVD	c+0(FP), R0
	MOVD	a+8(FP), R1
	LDP	(R1), (R4, R5)
	EXTR	$1, R4, R5, R6
	BFI	$63, R4, $1, R5
	LSR	$1, R5
	STP	(R6, R5), (R0)
	RET
