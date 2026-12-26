// This file contains constant-time, 64-bit assembly implementation of
// P256. The optimizations performed here are described in detail in:
// S.Gueron and V.Krasnov, "Fast prime field elliptic-curve cryptography with
//                          256-bit primes"
// http://link.springer.com/article/10.1007%2Fs13389-014-0090-x
// https://eprint.iacr.org/2013/816.pdf
//go:build !purego

#include "textflag.h"

#define res_ptr R0
#define t0 R11
#define t1 R12
#define t2 R13
/* ---------------------------------------*/
// func p256SelectAffine(res *p256AffinePoint, table *p256AffineTable, idx int)
TEXT ·p256SelectAffine(SB),NOSPLIT,$0
	MOVD	idx+16(FP), t0
	MOVD	table+8(FP), t1
	MOVD	res+0(FP), res_ptr

	VDUP t0, V0.S4

	VEOR V2.B16, V2.B16, V2.B16
	VEOR V3.B16, V3.B16, V3.B16
	VEOR V4.B16, V4.B16, V4.B16
	VEOR V5.B16, V5.B16, V5.B16

	MOVD	$0, t2

loop_select:
		ADD	$1, t2
		VDUP t2, V1.S4
		VCMEQ V0.S4, V1.S4, V10.S4
		VLD1.P (64)(t1), [V6.B16, V7.B16, V8.B16, V9.B16]
		VBIT V10.B16, V6.B16, V2.B16
		VBIT V10.B16, V7.B16, V3.B16
		VBIT V10.B16, V8.B16, V4.B16
		VBIT V10.B16, V9.B16, V5.B16

		CMP	$32, t2
		BNE	loop_select

	VST1 [V2.B16, V3.B16, V4.B16, V5.B16], (res_ptr)
	RET
