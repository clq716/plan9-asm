// This file contains constant-time, 64-bit assembly implementation of
// P256. The optimizations performed here are described in detail in:
// S.Gueron and V.Krasnov, "Fast prime field elliptic-curve cryptography with
//                          256-bit primes"
// http://link.springer.com/article/10.1007%2Fs13389-014-0090-x
// https://eprint.iacr.org/2013/816.pdf
//go:build !purego

#include "textflag.h"

#define res_ptr R0
#define a_ptr R1
#define b_ptr R2
/* ---------------------------------------*/
// func p256MovCond(res, a, b *SM2P256Point, cond int)
// If cond == 0 res=b, else res=a
TEXT ·p256MovCond(SB),NOSPLIT,$0
	MOVD	res+0(FP), res_ptr
	MOVD	a+8(FP), a_ptr
	MOVD	b+16(FP), b_ptr
	MOVD	cond+24(FP), R3

	VEOR V0.B16, V0.B16, V0.B16
	VDUP R3, V1.S4
	VCMEQ V0.S4, V1.S4, V2.S4

	VLD1.P (48)(a_ptr), [V3.B16, V4.B16, V5.B16]
	VLD1.P (48)(b_ptr), [V6.B16, V7.B16, V8.B16]
	VBIT V2.B16, V6.B16, V3.B16
	VBIT V2.B16, V7.B16, V4.B16
	VBIT V2.B16, V8.B16, V5.B16
	VST1.P [V3.B16, V4.B16, V5.B16], (48)(res_ptr)

	VLD1 (a_ptr), [V3.B16, V4.B16, V5.B16]
	VLD1 (b_ptr), [V6.B16, V7.B16, V8.B16]
	VBIT V2.B16, V6.B16, V3.B16
	VBIT V2.B16, V7.B16, V4.B16
	VBIT V2.B16, V8.B16, V5.B16
	VST1 [V3.B16, V4.B16, V5.B16], (res_ptr)

	RET
