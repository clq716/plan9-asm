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
#define SBCS7 \
	SBCS	R13, R5 \
	SBCS	R14, R6 \
	SBCS	R15, R7 \
	SBCS	R16, R8 \
	SBCS	R17, R9 \
	SBCS	R19, R10 \
	SBCS	R20, R11

// Subtracts the borrow in the flags from the words after the first one.
#define RIPPLE7 \
	SBCS	ZR, R5 \
	SBCS	ZR, R6 \
	SBCS	ZR, R7 \
	SBCS	ZR, R8 \
	SBCS	ZR, R9 \
	SBCS	ZR, R10 \
	SBCS	ZR, R11

// func subVV(z, x, y []Word) (c Word)
//
// A borrow chain runs at one word per cycle, but the CPU can execute two flag-setting instructions
// per cycle. So every eight words start a chain of their own, without borrow, and chains overlap.
// The borrow of the chain before is subtracted from the first word afterwards. That word wraps around only
// if it is zero, which is so rare that a branch deals with it (math/big is not constant-time).
TEXT ·subVV(SB), NOSPLIT, $0-80
	MOVD	z_len+8(FP), R0
	MOVD	x_base+24(FP), R1
	MOVD	y_base+48(FP), R2
	MOVD	z_base+0(FP), R3
	SUBS	$0, R0			// no borrow
	TBZ	$0, R0, two
	MOVD.P	8(R1), R4
	MOVD.P	8(R2), R12
	SBCS	R12, R4
	MOVD.P	R4, 8(R3)
two:
	TBZ	$1, R0, four
	LDP.P	16(R1), (R4, R5)
	LDP.P	16(R2), (R12, R13)
	SBCS	R12, R4
	SBCS	R13, R5
	STP.P	(R4, R5), 16(R3)
four:
	TBZ	$2, R0, eight
	LDP.P	32(R1), (R4, R5)
	LDP	-16(R1), (R6, R7)
	LDP.P	32(R2), (R12, R13)
	LDP	-16(R2), (R14, R15)
	SBCS	R12, R4
	SBCS	R13, R5
	SBCS	R14, R6
	SBCS	R15, R7
	STP.P	(R4, R5), 32(R3)
	STP	(R6, R7), -16(R3)
eight:
	TBZ	$3, R0, sixteen
	LOAD8(0)
	ADD	$64, R1
	ADD	$64, R2
	SBCS	R12, R4
	SBCS7
	STORE8(0)
	ADD	$64, R3
sixteen:
	CSET	LO, R21			// borrow so far
	LSR	$4, R0, R0
	CBZ	R0, done
	PCALIGN	$32
loop:	// two chains
	LOAD8(0)
	SUBS	R12, R4
	SBCS7
	CSET	LO, R22
	SUBS	R21, R4
	BLO	wrap1
store1:
	STORE8(0)
	LOAD8(64)
	SUBS	R12, R4
	SBCS7
	CSET	LO, R21
	SUBS	R22, R4
	BLO	wrap2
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
	CINC	LO, R22, R22
	B	store1
wrap2:
	RIPPLE7
	CINC	LO, R21, R21
	B	store2
