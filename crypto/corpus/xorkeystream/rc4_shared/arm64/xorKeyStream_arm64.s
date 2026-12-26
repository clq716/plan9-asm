#include "textflag.h"

// R0 dst, R1 src, R2 bytes left, R3 state, R4 = x, the index of the next round, R5 = j
// (the low 8 bits count), R11 address of state[x]
//
// A load that sometimes needs the result of a recent store is executed after the
// addresses of all earlier stores are known. One round after the other, each round
// waits like this for the previous one. So the main loop loads state[x] to state[x+3] at once
// and calculates four values of j before it swaps. That is only correct if
// the first three values of j are not in this group of four words; otherwise
// single rounds do the work.

// func xorKeyStream(dst, src *byte, n int, state *[256]uint32, i, j *uint8)
TEXT ·xorKeyStream(SB), NOSPLIT, $0-48
	MOVD	n+16(FP), R2
	CMP	$0, R2
	BLE	done
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	state+24(FP), R3
	MOVD	i+32(FP), R20
	MOVD	j+40(FP), R21
	MOVBU	(R20), R4
	MOVBU	(R21), R5
	ADD	$1, R4, R4

	// Single rounds until the index is a multiple of 4; then 4 rounds need no wrap.
head:
	TST	$3, R4
	BEQ	aligned
one:
	AND	$255, R4, R4
	ADD	R4<<2, R3, R11
	MOVWU	(R11), R6
	ADD	R6, R5, R5
	ADD	R5.UXTB<<2, R3, R12
	MOVWU	(R12), R7
	MOVW	R6, (R12)
	ADD	R6, R7, R9
	AND	$255, R9, R9
	MOVW	R7, (R11)
	MOVWU	(R3)(R9<<2), R9
	MOVBU.P	1(R1), R10
	ADD	$1, R4, R4
	SUBS	$1, R2, R2
	EOR	R9, R10, R10
	MOVB.P	R10, 1(R0)
	BNE	head
	B	save

aligned:
	CMP	$4, R2
	BLT	one
	PCALIGN	$32
loop:
	AND	$255, R4, R4
	ADD	R4<<2, R3, R11
	LDPW	(R11), (R6, R7)
	LDPW	8(R11), (R8, R9)
	ADD	R6, R5, R12
	ADD	R7, R12, R13
	ADD	R8, R13, R14
	ADD	R9, R14, R15
	EOR	R4, R12, R16
	TST	$252, R16
	BEQ	one
	EOR	R4, R13, R16
	TST	$252, R16
	BEQ	one
	EOR	R4, R14, R16
	TST	$252, R16
	BEQ	one
	MOVD	R15, R5
	ADD	R12.UXTB<<2, R3, R12
	ADD	R13.UXTB<<2, R3, R13
	ADD	R14.UXTB<<2, R3, R14
	ADD	R15.UXTB<<2, R3, R15

	MOVWU	(R12), R16
	MOVW	R6, (R12)
	ADD	R6, R16, R17
	AND	$255, R17, R17
	MOVW	R16, 0(R11)
	MOVWU	(R3)(R17<<2), R10

	MOVWU	(R13), R16
	MOVW	R7, (R13)
	ADD	R7, R16, R17
	AND	$255, R17, R17
	MOVW	R16, 4(R11)
	MOVWU	(R3)(R17<<2), R17
	BFI	$8, R17, $8, R10

	MOVWU	(R14), R16
	MOVW	R8, (R14)
	ADD	R8, R16, R17
	AND	$255, R17, R17
	MOVW	R16, 8(R11)
	MOVWU	(R3)(R17<<2), R17
	BFI	$16, R17, $8, R10

	MOVWU	(R15), R16
	MOVW	R9, (R15)
	ADD	R9, R16, R17
	AND	$255, R17, R17
	MOVW	R16, 12(R11)
	MOVWU	(R3)(R17<<2), R17
	BFI	$24, R17, $8, R10

	MOVWU.P	4(R1), R16
	ADD	$4, R4, R4
	SUB	$4, R2, R2
	CMP	$4, R2
	EOR	R16, R10, R10
	MOVW.P	R10, 4(R0)
	BGE	loop
	CBNZ	R2, one

save:
	SUB	$1, R4, R4
	MOVB	R4, (R20)
	MOVB	R5, (R21)
done:
	RET
