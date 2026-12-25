//go:build arm64

#include "textflag.h"

// func cmovP434(x, y *Fp, choice uint8)
// copies *y to *x if choice is 1, in constant time
TEXT ·cmovP434(SB), NOSPLIT, $0-17
	MOVD	x+0(FP), R0
	MOVD	y+8(FP), R1
	MOVBU	choice+16(FP), R2
	FLDPQ	0(R0), (F0, F1)
	FMOVQ	32(R0), F2
	FMOVD	48(R0), F3
	FLDPQ	0(R1), (F4, F5)
	FMOVQ	32(R1), F6
	FMOVD	48(R1), F7
	NEG	R2, R2
	VDUP	R2, V20.D2
	VBIT	V20.B16, V4.B16, V0.B16
	VBIT	V20.B16, V5.B16, V1.B16
	VBIT	V20.B16, V6.B16, V2.B16
	VBIT	V20.B16, V7.B16, V3.B16
	FSTPQ	(F0, F1), 0(R0)
	FMOVQ	F2, 32(R0)
	FMOVD	F3, 48(R0)
	RET
