#include "textflag.h"

// USHL Vm.D2, Vn.D2, Vd.D2 (Vm holds signed counts: negative ones shift right)
#define VUSHL(m, n, d) WORD $(0x6EE04400 | (m)<<16 | (n)<<5 | (d))

// func shrVU(z, x []Word, s uint) (c Word)
//
// z[i] = x[i]>>s | x[i+1]<<(64-s), from the bottom up, so z may start at x or below it.
// Each pass of the loop loads its words before it stores: six words with NEON (USHL, USHL, ORR),
// two words with the integer units, which would be idle otherwise.
TEXT ·shrVU(SB), NOSPLIT, $0-64
	MOVD	z_len+8(FP), R1
	CBZ	R1, zero
	MOVD	s+48(FP), R3
	MOVD	x_base+24(FP), R2
	MOVD	z_base+0(FP), R0
	CBZ	R3, copy
	NEG	R3, R9			// LSR and LSL use the count modulo 64: 64-s
	ADD	$64, R9, R4
	VDUP	R9, V30.D2		// right by s
	MOVD	(R2), R5
	VDUP	R4, V31.D2		// left by 64-s
	LSL	R9, R5, R6
	VEOR	V29.B16, V29.B16, V29.B16
	MOVD	R6, c+56(FP)
	TBZ	$3, R0, aligned
	// one word first, so that the vectors go to aligned addresses
	LSR	R3, R5, R7
	SUB	$1, R1
	CBZ	R1, highest
	MOVD.W	8(R2), R8
	LSL	R9, R8, R8
	ORR	R8, R7, R7
	MOVD.P	R7, 8(R0)

aligned:
	SUBS	$8, R1
	BLE	tail
	PCALIGN	$32
loop:	// 8 words, at least one more follows
	FLDPQ	(R2), (F0, F1)
	FMOVQ	32(R2), F2
	LDP	48(R2), (R10, R11)
	FMOVQ	40(R2), F6
	MOVD	64(R2), R12
	ADD	$64, R2
	VEXT	$8, V1.B16, V0.B16, V4.B16
	VEXT	$8, V2.B16, V1.B16, V5.B16
	LSR	R3, R10, R13
	LSL	R9, R11, R14
	LSR	R3, R11, R15
	LSL	R9, R12, R16
	VUSHL(30, 0, 0)
	VUSHL(30, 1, 1)
	VUSHL(30, 2, 2)
	ORR	R14, R13, R13
	ORR	R16, R15, R15
	VUSHL(31, 4, 4)
	VUSHL(31, 5, 5)
	VUSHL(31, 6, 6)
	VORR	V4.B16, V0.B16, V0.B16
	VORR	V5.B16, V1.B16, V1.B16
	VORR	V6.B16, V2.B16, V2.B16
	FSTPQ	(F0, F1), (R0)
	FMOVQ	F2, 32(R0)
	STP	(R13, R15), 48(R0)
	ADD	$64, R0
	SUBS	$8, R1
	BGT	loop

tail:
	BEQ	last8
	ADD	$8, R1			// 1..7 words
	CMP	$4, R1
	BLT	two
	BEQ	last4
	FMOVQ	8(R2), F4
	FMOVQ	24(R2), F5
	FLDPQ.P	32(R2), (F0, F1)
	SUB	$4, R1
	VUSHL(30, 0, 0)
	VUSHL(30, 1, 1)
	VUSHL(31, 4, 4)
	VUSHL(31, 5, 5)
	VORR	V4.B16, V0.B16, V0.B16
	VORR	V5.B16, V1.B16, V1.B16
	FSTPQ.P	(F0, F1), 32(R0)
two:
	CMP	$2, R1
	BLT	one
	BEQ	last2
	FMOVQ	8(R2), F4
	FMOVQ.P	16(R2), F0
	SUB	$2, R1
	VUSHL(30, 0, 0)
	VUSHL(31, 4, 4)
	VORR	V4.B16, V0.B16, V0.B16
	FMOVQ.P	F0, 16(R0)
	CMP	$2, R1
	BLT	one
last2:	// zeros come in from above
	FMOVQ	(R2), F0
	VEXT	$8, V29.B16, V0.B16, V4.B16
	VUSHL(30, 0, 0)
	VUSHL(31, 4, 4)
	VORR	V4.B16, V0.B16, V0.B16
	FMOVQ	F0, (R0)
	RET

last4:
	FLDPQ	(R2), (F0, F1)
	FMOVQ	8(R2), F4
	VEXT	$8, V29.B16, V1.B16, V5.B16
	VUSHL(30, 0, 0)
	VUSHL(30, 1, 1)
	VUSHL(31, 4, 4)
	VUSHL(31, 5, 5)
	VORR	V4.B16, V0.B16, V0.B16
	VORR	V5.B16, V1.B16, V1.B16
	FSTPQ	(F0, F1), (R0)
	RET

last8:
	FLDPQ	(R2), (F0, F1)
	FLDPQ	32(R2), (F2, F3)
	FMOVQ	24(R2), F5
	VEXT	$8, V1.B16, V0.B16, V4.B16
	VEXT	$8, V3.B16, V2.B16, V6.B16
	VEXT	$8, V29.B16, V3.B16, V7.B16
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
	FSTPQ	(F0, F1), (R0)
	FSTPQ	(F2, F3), 32(R0)
	RET

one:
	MOVD	(R2), R5
	LSR	R3, R5, R7
highest:
	MOVD	R7, (R0)
	RET

zero:
	MOVD	ZR, c+56(FP)
	RET

copy:	// s = 0
	MOVD	ZR, c+56(FP)
	CMP	R0, R2
	BEQ	copied
	TBZ	$0, R1, copy2
	MOVD.P	8(R2), R5
	MOVD.P	R5, 8(R0)
copy2:
	TBZ	$1, R1, copy4
	FMOVQ.P	16(R2), F0
	FMOVQ.P	F0, 16(R0)
copy4:
	TBZ	$2, R1, copy8
	FLDPQ.P	32(R2), (F0, F1)
	FSTPQ.P	(F0, F1), 32(R0)
copy8:
	LSR	$3, R1, R1
	CBZ	R1, copied
copyloop:
	FLDPQ	32(R2), (F2, F3)
	FLDPQ.P	64(R2), (F0, F1)
	SUB	$1, R1
	FSTPQ	(F2, F3), 32(R0)
	FSTPQ.P	(F0, F1), 64(R0)
	CBNZ	R1, copyloop
copied:
	RET
