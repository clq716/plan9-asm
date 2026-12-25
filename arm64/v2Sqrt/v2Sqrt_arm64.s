#include "textflag.h"

// func v2Sqrt(in uint64) (out uint64)
//
// The result is floor(sqrt(2^66 + 4*in)) - 2^33. The argument of the root is
// rounded to 53 bits, which can only make the result one too large, never too
// small. r is the result if r^2 + r*2^34 <= 4*in, that is, if
// ceil(r^2/4) + r*2^32 <= in.
TEXT ·v2Sqrt(SB), NOSPLIT, $0-16
	MOVD	in+0(FP), R0
	FMOVD	$4.0, F1
	MOVD	$(1089<<52), R1          // 2^66 as a float64
	FMOVD	R1, F2
	UCVTFD	R0, F0
	FMADDD	F1, F2, F0, F0           // 2^66 + 4*in
	FSQRTD	F0, F0
	FCVTZUD	F0, R2
	SUB	$(1<<33), R2, R2         // r, exact or one too large
	MOVD	$3, R3
	MADD	R2, R3, R2, R3           // r*r + 3
	LSR	$2, R3, R3
	ADD	R2<<32, R3, R3           // smallest input with result r
	CMP	R3, R0
	SBC	ZR, R2, R2               // r-1 if in is smaller
	MOVD	R2, out+8(FP)
	RET
