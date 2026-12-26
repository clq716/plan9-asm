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
#define const0 R15
#define const1 R16
/* ---------------------------------------*/
// func p256Select(res *SM2P256Point, table *p256Table, idx, limit int)
TEXT ·p256Select(SB),NOSPLIT,$0
	MOVD	limit+24(FP), a_ptr
	MOVD	idx+16(FP), const0
	MOVD	table+8(FP), b_ptr
	MOVD	res+0(FP), res_ptr

	VDUP const0, V0.S4

	VEOR V2.B16, V2.B16, V2.B16
	VEOR V3.B16, V3.B16, V3.B16
	VEOR V4.B16, V4.B16, V4.B16
	VEOR V5.B16, V5.B16, V5.B16
	VEOR V6.B16, V6.B16, V6.B16
	VEOR V7.B16, V7.B16, V7.B16

	MOVD	$0, const1

loop_select:
		ADD	$1, const1
		VDUP const1, V1.S4
		VCMEQ V0.S4, V1.S4, V14.S4
		VLD1.P (48)(b_ptr), [V8.B16, V9.B16, V10.B16]
		VLD1.P (48)(b_ptr), [V11.B16, V12.B16, V13.B16]
		VBIT V14.B16, V8.B16, V2.B16
		VBIT V14.B16, V9.B16, V3.B16
		VBIT V14.B16, V10.B16, V4.B16
		VBIT V14.B16, V11.B16, V5.B16
		VBIT V14.B16, V12.B16, V6.B16
		VBIT V14.B16, V13.B16, V7.B16

		CMP	a_ptr, const1
		BNE	loop_select
	VST1.P [V2.B16, V3.B16, V4.B16], (48)(res_ptr)
	VST1 [V5.B16, V6.B16, V7.B16], (res_ptr)
	RET
