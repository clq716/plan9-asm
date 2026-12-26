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

#define acc0 R3
#define acc1 R4
#define acc2 R5
#define acc3 R6
#define t0 R11
#define t1 R12
#define t2 R13
#define t3 R14
#define const0 R15
#define const1 R16
#define y0 R23
#define y1 R24

#define const2 t2
#define const3 t3

DATA p256p<>+0x00(SB)/8, $0xffffffffffffffff
DATA p256p<>+0x08(SB)/8, $0xffffffff00000000
DATA p256p<>+0x10(SB)/8, $0xffffffffffffffff
DATA p256p<>+0x18(SB)/8, $0xfffffffeffffffff
GLOBL p256p<>(SB), RODATA, $32
/* ---------------------------------------*/
// func p256FromMont(res, in *p256Element)
TEXT ·p256FromMont(SB),NOSPLIT,$0
	MOVD	res+0(FP), res_ptr
	MOVD	in+8(FP), a_ptr
	LDP	p256p<>+0x00(SB), (const0, const1)
	LDP	p256p<>+0x10(SB), (const2, const3)

	LDP	0*16(a_ptr), (acc0, acc1)
	LDP	1*16(a_ptr), (acc2, acc3)
	// Only reduce, no multiplications are needed
	// First reduction step
	LSL $32, acc0, y0
	LSR	$32, acc0, y1

	SUBS y0, acc1
	SBCS y1, acc2
	SBCS y0, acc3
	SBC y1, acc0, y0	

	ADDS acc0, acc1, acc1
	ADCS $0, acc2, acc2
	ADCS $0, acc3, acc3
	ADC $0, y0, acc0

	// Second reduction step
	LSL $32, acc1, y0
	LSR	$32, acc1, y1

	SUBS y0, acc2
	SBCS y1, acc3
	SBCS y0, acc0
	SBC y1, acc1, y0

	ADDS acc1, acc2, acc2
	ADCS $0, acc3, acc3
	ADCS $0, acc0, acc0
	ADC $0, y0, acc1

	// Third reduction step
	LSL $32, acc2, y0
	LSR	$32, acc2, y1

	SUBS y0, acc3
	SBCS y1, acc0
	SBCS y0, acc1
	SBC y1, acc2, y0

	ADDS acc2, acc3, acc3
	ADCS $0, acc0, acc0
	ADCS $0, acc1, acc1
	ADC $0, y0, acc2

	// Last reduction step
	LSL $32, acc3, y0
	LSR	$32, acc3, y1

	SUBS y0, acc0
	SBCS y1, acc1
	SBCS y0, acc2
	SBC y1, acc3, y0

	ADDS acc3, acc0, acc0
	ADCS $0, acc1, acc1
	ADCS $0, acc2, acc2
	ADC $0, y0, acc3

	SUBS	const0, acc0, t0
	SBCS	const1, acc1, t1
	SBCS	const2, acc2, t2
	SBCS	const3, acc3, t3

	CSEL	CS, t0, acc0, acc0
	CSEL	CS, t1, acc1, acc1
	CSEL	CS, t2, acc2, acc2
	CSEL	CS, t3, acc3, acc3

	STP	(acc0, acc1), 0*16(res_ptr)
	STP	(acc2, acc3), 1*16(res_ptr)

	RET
