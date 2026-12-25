// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The fast path was written for this port; the other inputs take the
// official code of src/math/exp_arm64.s unchanged.

#include "textflag.h"

#define	Ln2Hi	6.93147180369123816490e-01
#define	Ln2Lo	1.90821492927058770002e-10
#define	Log2e	1.44269504088896338700e+00
#define	Overflow	7.09782712893383973096e+02
#define	Underflow	-7.45133219101941108420e+02
#define	NearZero	0x3e30000000000000	// 2**-28
#define	PosInf	0x7ff0000000000000
#define	FracMask	0x000fffffffffffff
#define	C1	0x3cb0000000000000	// 2**-52
#define	P1	1.66666666666666657415e-01	// 0x3FC55555; 0x55555555
#define	P2	-2.77777777770155933842e-03	// 0xBF66C16C; 0x16BEBD93
#define	P3	6.61375632143793436117e-05	// 0x3F11566A; 0xAF25DE2C
#define	P4	-1.65339022054652515390e-06	// 0xBEBBBD41; 0xC5D26BF1
#define	P5	4.13813679705723846039e-08	// 0x3E663769; 0x72BEA4D0

// Constants of the fast path, in the order they are needed.
DATA expTab<>+0(SB)/8, $0x3ff71547652b82fe  // Log2e
DATA expTab<>+8(SB)/8, $0x3fe0000000000000  // 0.5
DATA expTab<>+16(SB)/8, $0x8000000000000000 // sign bit
DATA expTab<>+24(SB)/8, $0x3fe62e42fee00000 // Ln2Hi
DATA expTab<>+32(SB)/8, $0x3dea39ef35793c76 // Ln2Lo
DATA expTab<>+40(SB)/8, $0x3e66376972bea4d0 // P5
DATA expTab<>+48(SB)/8, $0xbebbbd41c5d26bf1 // P4
DATA expTab<>+56(SB)/8, $0x3f11566aaf25de2c // P3
DATA expTab<>+64(SB)/8, $0xbf66c16c16bebd93 // P2
DATA expTab<>+72(SB)/8, $0x3fc5555555555555 // P1
DATA expTab<>+80(SB)/8, $0x4000000000000000 // 2.0
DATA expTab<>+88(SB)/8, $0x3ff0000000000000 // 1.0
GLOBL expTab<>(SB), RODATA|NOPTR, $96

// Exp returns e**x, the base-e exponential of x.
//
// For 2**-28 <= |x| < 512 (one integer range test) the result is computed with
// the same floating-point operations in the same order as the official code,
// so it has the same bits, but:
// - k = Log2e*x + copysign(0.5, x) is one FMADD (the official code computes
//   both signs and selects one),
// - float64(int(k)) is FRINTZ, without the round trip through a general
//   register; int(k) comes from FCVTZS into a SIMD register beside it,
// - the result is bits(y) + k<<52 in a SIMD register: for these x the exponent
//   stays normal, where the official Ldexp code multiplies by 1.0,
// - the constants come from one table with LDP.
// NaN, infinities, |x| < 2**-28 and |x| >= 512 run the official code.
//
// func Exp(x float64) float64
TEXT ·archExp(SB), NOSPLIT, $0-16
	FMOVD x+0(FP), F0 // F0 = x
	MOVD  x+0(FP), R0
	MOVD  $expTab<>(SB), R1
	LSL   $1, R0, R2       // |x| without the sign
	MOVD  $(0x3e30000000000000<<1), R3
	SUB   R3, R2, R2
	MOVD  $((0x4080000000000000-0x3e30000000000000)<<1), R4
	CMP   R4, R2
	BHS   other             // not 2**-28 <= |x| < 512
	FLDPD (R1), (F2, F3)    // Log2e, 0.5
	FMOVD 16(R1), F4        // sign bit
	FLDPD 24(R1), (F5, F6)  // Ln2Hi, Ln2Lo
	FLDPD 40(R1), (F8, F9)  // P5, P4
	FLDPD 56(R1), (F10, F11) // P3, P2
	FLDPD 72(R1), (F12, F14) // P1, 2.0
	FMOVD 88(R1), F1        // 1.0
	VBIT  V4.B8, V0.B8, V3.B8 // F3 = copysign(0.5, x)
	FMADDD F0, F3, F2, F3   // F3 = k = Log2e*x +- 0.5
	FRINTZD F3, F18         // F18 = float64(int(k)); -0 instead of +0 when -1 < k < 0, which
	                        // gives the same hi, lo - q and result (x and q are not 0 here)
	WORD  $0x5ee1b871 // fcvtzs d17, d3: int(k), only needed at the end
	FMSUBD F18, F0, F5, F4  // F4 = hi = x - float64(int(k))*Ln2Hi
	FMULD  F18, F6, F5      // F5 = lo = float64(int(k)) * Ln2Lo
	WORD  $0x5f745631 // shl d17, d17, #52  // D17 = int(k) << 52
	FSUBD  F5, F4, F6       // F6 = r = hi - lo
	FMULD  F6, F6, F7       // F7 = t = r * r
	FMADDD F7, F9, F8, F13  // P4+t*P5
	FMADDD F7, F10, F13, F13 // P3+t*(P4+t*P5)
	FMADDD F7, F11, F13, F13 // P2+t*(P3+t*(P4+t*P5))
	FMADDD F7, F12, F13, F13 // P1+t*(P2+t*(P3+t*(P4+t*P5)))
	FMSUBD F7, F6, F13, F13 // F13 = c = r - t*(P1+t*(P2+t*(P3+t*(P4+t*P5))))
	FSUBD  F13, F14         // 2-c
	FMULD  F6, F13, F15
	FDIVD  F14, F15         // F15 = (r*c)/(2-c)
	FSUBD  F15, F5, F15     // lo-(r*c)/(2-c)
	FSUBD  F4, F15, F15     // (lo-(r*c)/(2-c))-hi
	FSUBD  F15, F1, F16     // F16 = y = 1-((lo-(r*c)/(2-c))-hi)
	WORD  $0x5ef18610 // add d16, d16, d17  // Ldexp(y, k) for a normal result
	FMOVD  F16, ret+8(FP)
	RET

other:
	// the official code
	FCMPD	F0, F0
	BNE	isNaN		// x = NaN, return NaN
	FMOVD	$Overflow, F1
	FCMPD	F1, F0
	BGT	overflow	// x > Overflow, return PosInf
	FMOVD	$Underflow, F1
	FCMPD	F1, F0
	BLT	underflow	// x < Underflow, return 0
	MOVD	$NearZero, R0
	FMOVD	R0, F2
	FABSD	F0, F3
	FMOVD	$1.0, F1	// F1 = 1.0
	FCMPD	F2, F3
	BLT	nearzero	// fabs(x) < NearZero, return 1 + x
	// argument reduction, x = k*ln2 + r,  |r| <= 0.5*ln2
	// computed as r = hi - lo for extra precision.
	FMOVD	$Log2e, F2
	FMOVD	$0.5, F3
	FNMSUBD	F0, F3, F2, F4	// Log2e*x - 0.5
	FMADDD	F0, F3, F2, F3	// Log2e*x + 0.5
	FCMPD	$0.0, F0
	FCSELD	LT, F4, F3, F3	// F3 = k
	FCVTZSD	F3, R1		// R1 = int(k)
	SCVTFD	R1, F3		// F3 = float64(int(k))
	FMOVD	$Ln2Hi, F4	// F4 = Ln2Hi
	FMOVD	$Ln2Lo, F5	// F5 = Ln2Lo
	FMSUBD	F3, F0, F4, F4	// F4 = hi = x - float64(int(k))*Ln2Hi
	FMULD	F3, F5		// F5 = lo = float64(int(k)) * Ln2Lo
	FSUBD	F5, F4, F6	// F6 = r = hi - lo
	FMULD	F6, F6, F7	// F7 = t = r * r
	// compute y
	FMOVD	$P5, F8		// F8 = P5
	FMOVD	$P4, F9		// F9 = P4
	FMADDD	F7, F9, F8, F13	// P4+t*P5
	FMOVD	$P3, F10	// F10 = P3
	FMADDD	F7, F10, F13, F13	// P3+t*(P4+t*P5)
	FMOVD	$P2, F11	// F11 = P2
	FMADDD	F7, F11, F13, F13	// P2+t*(P3+t*(P4+t*P5))
	FMOVD	$P1, F12	// F12 = P1
	FMADDD	F7, F12, F13, F13	// P1+t*(P2+t*(P3+t*(P4+t*P5)))
	FMSUBD	F7, F6, F13, F13	// F13 = c = r - t*(P1+t*(P2+t*(P3+t*(P4+t*P5))))
	FMOVD	$2.0, F14
	FSUBD	F13, F14
	FMULD	F6, F13, F15
	FDIVD	F14, F15	// F15 = (r*c)/(2-c)
	FSUBD	F15, F5, F15	// lo-(r*c)/(2-c)
	FSUBD	F4, F15, F15	// (lo-(r*c)/(2-c))-hi
	FSUBD	F15, F1, F16	// F16 = y = 1-((lo-(r*c)/(2-c))-hi)
	// inline Ldexp(y, k), benefit:
	// 1, no parameter pass overhead.
	// 2, skip unnecessary checks for Inf/NaN/Zero
	FMOVD	F16, R0
	AND	$FracMask, R0, R2	// fraction
	LSR	$52, R0, R5	// exponent
	ADD	R1, R5		// R1 = int(k)
	CMP	$1, R5
	BGE	normal
	ADD	$52, R5		// denormal
	MOVD	$C1, R8
	FMOVD	R8, F1		// m = 2**-52
normal:
	ORR	R5<<52, R2, R0
	FMOVD	R0, F0
	FMULD	F1, F0		// return m * x
	FMOVD	F0, ret+8(FP)
	RET
nearzero:
	FADDD	F1, F0
isNaN:
	FMOVD	F0, ret+8(FP)
	RET
underflow:
	MOVD	ZR, ret+8(FP)
	RET
overflow:
	MOVD	$PosInf, R0
	MOVD	R0, ret+8(FP)
	RET
