#include "textflag.h"

// func subVW(z, x []Word, y Word) (c Word)
//
// From eight words on: once a group of four words leaves no borrow, the rest is a copy, or nothing
// at all if z is x. The first test comes after four words, so that an arbitrary y, whose borrow out
// of the first word is unpredictable, causes no mispredicted branch.
TEXT ·subVW(SB), NOSPLIT, $0-64
	MOVD	z_len+8(FP), R0
	MOVD	x_base+24(FP), R1
	MOVD	y+48(FP), R2
	MOVD	z_base+0(FP), R3
	CMP	$8, R0
	BGE	large
	SUBS	$0, R0			// no borrow

	// Up to seven words. R2 is y until it has been subtracted from a word, then 0.
short:
	TBZ	$0, R0, two
	MOVD.P	8(R1), R4
	SBCS	R2, R4
	MOVD	ZR, R2
	MOVD.P	R4, 8(R3)
two:
	TBZ	$1, R0, four
	LDP.P	16(R1), (R4, R5)
	SBCS	R2, R4
	SBCS	ZR, R5
	MOVD	ZR, R2
	STP.P	(R4, R5), 16(R3)
four:
	TBZ	$2, R0, done
	LDP	(R1), (R4, R5)
	LDP	16(R1), (R6, R7)
	SBCS	R2, R4
	SBCS	ZR, R5
	SBCS	ZR, R6
	SBCS	ZR, R7
	MOVD	ZR, R2
	STP	(R4, R5), (R3)
	STP	(R6, R7), 16(R3)
done:
	CINC	LO, R2, R2
	MOVD	R2, c+56(FP)
	RET

large:
	LDP.P	32(R1), (R4, R5)
	LDP	-16(R1), (R6, R7)
	SUB	$4, R0
	SUBS	R2, R4
	SBCS	ZR, R5
	SBCS	ZR, R6
	SBCS	ZR, R7
	STP.P	(R4, R5), 32(R3)
	STP	(R6, R7), -16(R3)
	BLO	ripple
copy:	// no borrow, at least four words left
	MOVD	ZR, c+56(FP)
	CMP	R1, R3
	BEQ	return
	ADD	R0<<3, R1, R8
	ADD	R0<<3, R3, R9
	FLDPQ	-32(R8), (F6, F7)	// the last four words, stored at the end
	SUBS	$8, R0
	BLE	copy4
copy8:
	FLDPQ	(R1), (F0, F1)
	FLDPQ	32(R1), (F2, F3)
	ADD	$64, R1
	FSTPQ	(F0, F1), (R3)
	FSTPQ	(F2, F3), 32(R3)
	ADD	$64, R3
	SUBS	$8, R0
	BGT	copy8
copy4:
	CMP	$-4, R0
	BLE	last
	FLDPQ	(R1), (F0, F1)
	FSTPQ	(F0, F1), (R3)
last:
	FSTPQ	(F6, F7), -32(R9)
return:
	RET

ripple:	// borrow, at least four words left
	LDP.P	32(R1), (R4, R5)
	LDP	-16(R1), (R6, R7)
	SUB	$4, R0
	SBCS	ZR, R4
	SBCS	ZR, R5
	SBCS	ZR, R6
	SBCS	ZR, R7
	LSR	$2, R0, R8
	STP.P	(R4, R5), 32(R3)
	STP	(R6, R7), -16(R3)
	CBZ	R8, rest
	BLO	ripple
	B	copy
rest:
	MOVD	ZR, R2
	B	short
