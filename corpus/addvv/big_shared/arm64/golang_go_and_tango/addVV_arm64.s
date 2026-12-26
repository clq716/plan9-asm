#include "textflag.h"

// Eight words at offset off of x and y; LDP pairs. x goes to R4-R11, y to R12-R17, R19, R20.
#define LOAD8(off) \
	LDP	(off+0)(R1), (R4, R5) \
	LDP	(off+16)(R1), (R6, R7) \
	LDP	(off+32)(R1), (R8, R9) \
	LDP	(off+48)(R1), (R10, R11) \
	LDP	(off+0)(R2), (R12, R13) \
	LDP	(off+16)(R2), (R14, R15) \
	LDP	(off+32)(R2), (R16, R17) \
	LDP	(off+48)(R2), (R19, R20)

#define STORE8(off) \
	STP	(R4, R5), (off+0)(R3) \
	STP	(R6, R7), (off+16)(R3) \
	STP	(R8, R9), (off+32)(R3) \
	STP	(R10, R11), (off+48)(R3)

// The words after the first one.
#define ADCS7 \
	ADCS	R13, R5 \
	ADCS	R14, R6 \
	ADCS	R15, R7 \
	ADCS	R16, R8 \
	ADCS	R17, R9 \
	ADCS	R19, R10 \
	ADCS	R20, R11

// Adds the carry in the flags to the words after the first one.
#define RIPPLE7 \
	ADCS	ZR, R5 \
	ADCS	ZR, R6 \
	ADCS	ZR, R7 \
	ADCS	ZR, R8 \
	ADCS	ZR, R9 \
	ADCS	ZR, R10 \
	ADCS	ZR, R11

// func addVV(z, x, y []Word) (c Word)
//
// A carry chain runs at one word per cycle, but the CPU can execute two flag-setting instructions
// per cycle. So every eight words start a chain of their own, without carry, and chains overlap.
// The carry of the chain before is added to the first word afterwards. That word wraps around only
// if it is all ones, which is so rare that a branch deals with it (math/big is not constant-time).
TEXT ·addVV(SB), NOSPLIT, $0-80
	MOVD	z_len+8(FP), R0
	MOVD	x_base+24(FP), R1
	MOVD	y_base+48(FP), R2
	MOVD	z_base+0(FP), R3
	ADDS	$0, R0			// no carry
	TBZ	$0, R0, two
	MOVD.P	8(R1), R4
	MOVD.P	8(R2), R12
	ADCS	R12, R4
	MOVD.P	R4, 8(R3)
two:
	TBZ	$1, R0, four
	LDP.P	16(R1), (R4, R5)
	LDP.P	16(R2), (R12, R13)
	ADCS	R12, R4
	ADCS	R13, R5
	STP.P	(R4, R5), 16(R3)
four:
	TBZ	$2, R0, eight
	LDP.P	32(R1), (R4, R5)
	LDP	-16(R1), (R6, R7)
	LDP.P	32(R2), (R12, R13)
	LDP	-16(R2), (R14, R15)
	ADCS	R12, R4
	ADCS	R13, R5
	ADCS	R14, R6
	ADCS	R15, R7
	STP.P	(R4, R5), 32(R3)
	STP	(R6, R7), -16(R3)
eight:
	TBZ	$3, R0, sixteen
	LOAD8(0)
	ADD	$64, R1
	ADD	$64, R2
	ADCS	R12, R4
	ADCS7
	STORE8(0)
	ADD	$64, R3
sixteen:
	CSET	HS, R21			// carry so far
	LSR	$4, R0, R0
	CBZ	R0, done
	PCALIGN	$32
loop:	// two chains
	LOAD8(0)
	ADDS	R12, R4
	ADCS7
	CSET	HS, R22
	ADDS	R21, R4
	BHS	wrap1
store1:
	STORE8(0)
	LOAD8(64)
	ADDS	R12, R4
	ADCS7
	CSET	HS, R21
	ADDS	R22, R4
	BHS	wrap2
store2:
	STORE8(64)
	SUB	$1, R0
	ADD	$128, R1
	ADD	$128, R2
	ADD	$128, R3
	CBNZ	R0, loop
done:
	MOVD	R21, c+72(FP)
	RET

wrap1:
	RIPPLE7
	CINC	HS, R22, R22
	B	store1
wrap2:
	RIPPLE7
	CINC	HS, R21, R21
	B	store2
