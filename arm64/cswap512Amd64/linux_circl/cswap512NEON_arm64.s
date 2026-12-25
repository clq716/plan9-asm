//go:build arm64

#include "textflag.h"

// func cswap512NEON(x, y *fp, choice uint8)
// exchanges *x and *y if choice is 1, in constant time
TEXT ·cswap512NEON(SB), NOSPLIT, $0-17
	MOVD	x+0(FP), R0
	MOVD	y+8(FP), R1
	MOVBU	choice+16(FP), R2
	FLDPQ	0(R0), (F0, F1)
	FLDPQ	32(R0), (F2, F3)
	FLDPQ	0(R1), (F4, F5)
	FLDPQ	32(R1), (F6, F7)
	// a second copy of x: VBIT overwrites one of its operands
	FLDPQ	0(R0), (F16, F17)
	FLDPQ	32(R0), (F18, F19)
	NEG	R2, R2
	VDUP	R2, V20.S4
	VBIT	V20.B16, V4.B16, V0.B16
	VBIT	V20.B16, V16.B16, V4.B16
	VBIT	V20.B16, V5.B16, V1.B16
	VBIT	V20.B16, V17.B16, V5.B16
	VBIT	V20.B16, V6.B16, V2.B16
	VBIT	V20.B16, V18.B16, V6.B16
	VBIT	V20.B16, V7.B16, V3.B16
	VBIT	V20.B16, V19.B16, V7.B16
	FSTPQ	(F0, F1), 0(R0)
	FSTPQ	(F2, F3), 32(R0)
	FSTPQ	(F4, F5), 0(R1)
	FSTPQ	(F6, F7), 32(R1)
	RET
