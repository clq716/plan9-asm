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
/* ---------------------------------------*/
// func p256BigToLittle(res *p256Element, in *[32]byte)
TEXT ·p256BigToLittle(SB),NOSPLIT,$0
	MOVD	res+0(FP), res_ptr
	MOVD	in+8(FP), a_ptr

	VLD1 (a_ptr), [V0.B16, V1.B16]

	VEXT	$8, V0.B16, V0.B16, V3.B16
	VEXT	$8, V1.B16, V1.B16, V2.B16
	VREV64 V2.B16, V2.B16
	VREV64 V3.B16, V3.B16

	VST1 [V2.B16, V3.B16], (res_ptr)

	RET
