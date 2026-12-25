//go:build arm64

#include "textflag.h"

// func modp(z *Elt)
// z = z mod p, the unique value below p = 2^255-19.
TEXT ·modp(SB), NOSPLIT, $0-8
	MOVD	z+0(FP), R0
	LDP	0(R0), (R4, R5)
	LDP	16(R0), (R6, R7)

	// z = 2^255*q + r = r + 19*q (mod p); add another 19 to see whether the sum reaches p
	MOVD	$19, R3
	LSR	$63, R7, R8
	AND	$~(1<<63), R7
	MADD	R3, R3, R8, R8
	ADDS	R8, R4
	ADCS	ZR, R5
	ADCS	ZR, R6
	ADCS	ZR, R7

	// bit 255 set: the sum was at least p, drop the bit; else take the extra 19 back
	CSEL	PL, R3, ZR, R8
	AND	$~(1<<63), R7
	SUBS	R8, R4
	SBCS	ZR, R5
	SBCS	ZR, R6
	SBC	ZR, R7
	STP	(R4, R5), 0(R0)
	STP	(R6, R7), 16(R0)
	RET
