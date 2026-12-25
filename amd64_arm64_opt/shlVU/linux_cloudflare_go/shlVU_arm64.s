#include "textflag.h"

// USHL Vm.D2, Vn.D2, Vd.D2 (Vm holds signed counts: negative ones shift right)
#define VUSHL(m, n, d) WORD $(0x6EE04400 | (m)<<16 | (n)<<5 | (d))

// func shlVU(z, x []Word, s uint) (c Word)
//
// z[i] = x[i]<<s | x[i-1]>>(64-s), from the top down, so z may start at x or above it.
// Each pass of the loop loads its words before it stores: six words with NEON (USHL, USHL, ORR),
// two words with the integer units, which would be idle otherwise.
TEXT ·shlVU(SB), NOSPLIT, $0-64
	MOVD	z_len+8(FP), R1
	CBZ	R1, zero
	MOVD	s+48(FP), R3
	MOVD	x_base+24(FP), R2
	MOVD	z_base+0(FP), R0
	CBZ	R3, copy
	SUB	$64, R3, R4
	NEG	R3, R9			// LSR and LSL use the count modulo 64: 64-s
	ADD	R1<<3, R2, R2		// end of x
	ADD	R1<<3, R0, R0		// end of z
	VDUP	R3, V30.D2		// left by s
	MOVD	-8(R2), R5
	VDUP	R4, V31.D2		// right by 64-s
	LSR	R9, R5, R6
	VEOR	V29.B16, V29.B16, V29.B16
	MOVD	R6, c+56(FP)
	TBZ	$3, R0, aligned
	// one word first, so that the vectors go to aligned addresses
	LSL	R3, R5, R7
	SUB	$1, R1
	CBZ	R1, lowest
	MOVD	-16(R2), R8
	SUB	$8, R2
	LSR	R9, R8, R8
	ORR	R8, R7, R7
	MOVD.W	R7, -8(R0)

aligned:
	SUBS	$8, R1
	BLE	tail
	PCALIGN	$32
loop:	// 8 words, at least one more follows
	FLDPQ	-32(R2), (F2, F3)
	FMOVQ	-48(R2), F1
	LDP	-64(R2), (R10, R11)
	FMOVQ	-56(R2), F5
	MOVD	-72(R2), R12
	SUB	$64, R2
	VEXT	$8, V2.B16, V1.B16, V6.B16
	VEXT	$8, V3.B16, V2.B16, V7.B16
	LSL	R3, R11, R13
	LSR	R9, R10, R14
	LSL	R3, R10, R15
	LSR	R9, R12, R16
	VUSHL(30, 1, 1)
	VUSHL(30, 2, 2)
	VUSHL(30, 3, 3)
	ORR	R14, R13, R13
	ORR	R16, R15, R15
	VUSHL(31, 5, 5)
	VUSHL(31, 6, 6)
	VUSHL(31, 7, 7)
	VORR	V5.B16, V1.B16, V1.B16
	VORR	V6.B16, V2.B16, V2.B16
	VORR	V7.B16, V3.B16, V3.B16
	FSTPQ	(F2, F3), -32(R0)
	FMOVQ	F1, -48(R0)
	STP.W	(R15, R13), -64(R0)
	SUBS	$8, R1
	BGT	loop

tail:
	BEQ	last8
	ADD	$8, R1			// 1..7 words
	CMP	$4, R1
	BLT	two
	BEQ	last4
	FLDPQ.W	-32(R2), (F0, F1)
	FMOVQ	-8(R2), F4
	FMOVQ	8(R2), F5
	SUB	$4, R1
	VUSHL(30, 0, 0)
	VUSHL(30, 1, 1)
	VUSHL(31, 4, 4)
	VUSHL(31, 5, 5)
	VORR	V4.B16, V0.B16, V0.B16
	VORR	V5.B16, V1.B16, V1.B16
	FSTPQ.W	(F0, F1), -32(R0)
two:
	CMP	$2, R1
	BLT	one
	BEQ	last2
	FMOVQ.W	-16(R2), F0
	FMOVQ	-8(R2), F4
	SUB	$2, R1
	VUSHL(30, 0, 0)
	VUSHL(31, 4, 4)
	VORR	V4.B16, V0.B16, V0.B16
	FMOVQ.W	F0, -16(R0)
	CMP	$2, R1
	BLT	one
last2:	// zeros come in from below
	FMOVQ	-16(R2), F0
	VEXT	$8, V0.B16, V29.B16, V4.B16
	VUSHL(30, 0, 0)
	VUSHL(31, 4, 4)
	VORR	V4.B16, V0.B16, V0.B16
	FMOVQ	F0, -16(R0)
	RET

last4:
	FLDPQ	-32(R2), (F0, F1)
	FMOVQ	-24(R2), F5
	VEXT	$8, V0.B16, V29.B16, V4.B16
	VUSHL(30, 0, 0)
	VUSHL(30, 1, 1)
	VUSHL(31, 4, 4)
	VUSHL(31, 5, 5)
	VORR	V4.B16, V0.B16, V0.B16
	VORR	V5.B16, V1.B16, V1.B16
	FSTPQ	(F0, F1), -32(R0)
	RET

last8:
	FLDPQ	-32(R2), (F2, F3)
	FLDPQ	-64(R2), (F0, F1)
	FMOVQ	-40(R2), F6
	VEXT	$8, V0.B16, V29.B16, V4.B16
	VEXT	$8, V1.B16, V0.B16, V5.B16
	VEXT	$8, V3.B16, V2.B16, V7.B16
	VUSHL(30, 0, 0)
	VUSHL(30, 1, 1)
	VUSHL(30, 2, 2)
	VUSHL(30, 3, 3)
	VUSHL(31, 4, 4)
	VUSHL(31, 5, 5)
	VUSHL(31, 6, 6)
	VUSHL(31, 7, 7)
	VORR	V4.B16, V0.B16, V0.B16
	VORR	V5.B16, V1.B16, V1.B16
	VORR	V6.B16, V2.B16, V2.B16
	VORR	V7.B16, V3.B16, V3.B16
	FSTPQ	(F2, F3), -32(R0)
	FSTPQ	(F0, F1), -64(R0)
	RET

one:
	MOVD	-8(R2), R5
	LSL	R3, R5, R7
lowest:
	MOVD	R7, -8(R0)
	RET

zero:
	MOVD	ZR, c+56(FP)
	RET

copy:	// s = 0
	MOVD	ZR, c+56(FP)
	CMP	R0, R2
	BEQ	copied
	ADD	R1<<3, R2, R2
	ADD	R1<<3, R0, R0
	TBZ	$0, R1, copy2
	MOVD.W	-8(R2), R5
	MOVD.W	R5, -8(R0)
copy2:
	TBZ	$1, R1, copy4
	FMOVQ.W	-16(R2), F0
	FMOVQ.W	F0, -16(R0)
copy4:
	TBZ	$2, R1, copy8
	FLDPQ.W	-32(R2), (F0, F1)
	FSTPQ.W	(F0, F1), -32(R0)
copy8:
	LSR	$3, R1, R1
	CBZ	R1, copied
copyloop:
	FLDPQ	-32(R2), (F2, F3)
	FLDPQ.W	-64(R2), (F0, F1)
	SUB	$1, R1
	FSTPQ	(F2, F3), -32(R0)
	FSTPQ.W	(F0, F1), -64(R0)
	CBNZ	R1, copyloop
copied:
	RET
