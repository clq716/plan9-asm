// Origin: golang/go, src/math/log_amd64.s (BSD-3-Clause).

// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Adapted from golang/go src/math/log_amd64.s: the same operations in the same
// order, none of them fused. The argument reduction is done on the integer bits.

#include "textflag.h"

DATA logK<>+0(SB)/8, $6.93147180369123816490e-01 // ln 2, high part
DATA logK<>+8(SB)/8, $1.90821492927058770002e-10 // ln 2, low part
DATA logK<>+16(SB)/8, $1.479819860511658591e-01 // L7
DATA logK<>+24(SB)/8, $1.818357216161805012e-01 // L5
DATA logK<>+32(SB)/8, $2.857142874366239149e-01 // L3
DATA logK<>+40(SB)/8, $6.666666666666735130e-01 // L1
DATA logK<>+48(SB)/8, $1.531383769920937332e-01 // L6
DATA logK<>+56(SB)/8, $2.222219843214978396e-01 // L4
DATA logK<>+64(SB)/8, $3.999999999940941908e-01 // L2
DATA logK<>+72(SB)/8, $0x3FE6A09E667F3BCE       // the float64 after sqrt(2)/2
GLOBL logK<>(SB), RODATA|NOPTR, $80

// func archLog(x float64) float64
TEXT ·archLog(SB), NOSPLIT, $0-16
	MOVD	x+0(FP), R0
	MOVD	$logK<>(SB), R1
	MOVD	$(1<<52), R2
	MOVD	$0x7FE0000000000000, R3
	SUB	R2, R0, R4
	CMP	R3, R4
	BHS	special // not a positive normal number

normal:
	// x = 2**k * m with sqrt(2)/2 < m <= sqrt(2): the exponent field of the
	// difference to the lower limit changes exactly there.
	MOVD	72(R1), R3
	FLDPD	0(R1), (F16, F17)
	FLDPD	16(R1), (F18, F19)
	FLDPD	32(R1), (F20, F21)
	FLDPD	48(R1), (F22, F23)
	FMOVD	64(R1), F24
	SUB	R3, R0, R4
	ASR	$52, R4, R5
	AND	$0xFFFFFFFFFFFFF, R4, R4
	ADD	R3, R4, R4
	FMOVD	$1.0, F0
	FMOVD	$2.0, F7
	SCVTFD	R5, F1 // k
	FMOVD	R4, F2
	FSUBD	F0, F2, F2 // f = m - 1, exact
	FADDD	F2, F7, F3
	FMOVD	$0.5, F0
	FDIVD	F3, F2, F3 // s = f / (2 + f)
	FMULD	F2, F0, F0
	FMULD	F1, F17, F17 // k*Ln2Lo
	FMULD	F2, F0, F0 // hfsq = 0.5 * f * f
	FMULD	F1, F16, F16 // k*Ln2Hi
	FMULD	F3, F3, F4 // s2
	FMULD	F4, F4, F5 // s4
	// t1 = s2 * (L1 + s4*(L3+s4*(L5+s4*L7))), t2 = s4 * (L2 + s4*(L4+s4*L6))
	FMULD	F5, F18, F18
	FMULD	F5, F22, F22
	FADDD	F19, F18, F18
	FADDD	F23, F22, F22
	FMULD	F5, F18, F18
	FMULD	F5, F22, F22
	FADDD	F20, F18, F18
	FADDD	F24, F22, F22
	FMULD	F5, F18, F18
	FMULD	F5, F22, F22
	FADDD	F21, F18, F18
	FMULD	F4, F18, F18
	FADDD	F22, F18, F18 // R = t1 + t2
	// k*Ln2Hi - ((hfsq - (s*(hfsq+R) + k*Ln2Lo)) - f)
	FADDD	F0, F18, F18
	FMULD	F3, F18, F18
	FADDD	F17, F18, F18
	FSUBD	F18, F0, F0
	FSUBD	F2, F0, F0
	FSUBD	F0, F16, F16
	FMOVD	F16, ret+8(FP)
	RET

special:
	ADDS	R0, R0, ZR
	BEQ	zero
	TBNZ	$63, R0, negative
	TBZ	$62, R0, subnormal
	MOVD	R0, ret+8(FP) // +Inf or NaN
	RET

subnormal:
	// Scale by 2**52 and take the factor out of the exponent field again; the
	// field becomes negative, which the reduction above allows.
	FMOVD	R0, F6
	FMOVD	$4503599627370496.0, F1
	FMULD	F1, F6, F6
	FMOVD	F6, R0
	SUB	$(52<<52), R0, R0
	B	normal

negative:
	MOVD	$0x7FF8000000000001, R0
	MOVD	R0, ret+8(FP)
	RET

zero:
	MOVD	$0xFFF0000000000000, R0
	MOVD	R0, ret+8(FP)
	RET
