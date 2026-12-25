#include "textflag.h"

// xxHash32 with seed 0. A round takes 16 bytes and has four independent lanes:
//	v = rotate(v + x*prime2, 13) * prime1
//
// R0 input, R1 bytes left (less 16 or 128), R2-R5 lanes, R6-R9 input words,
// R11-R15 primes 1 to 5, R16 length

// Two lanes, for long inputs. A 32-bit multiplication has a latency of 2 cycles
// here, but the sum of MADD takes almost 2 more. With MUL and ADD a lane needs 4
// cycles, and the 8 multiplications of a round fill both multipliers for 4 cycles.
// This works only in the order below, two lanes at a time.
#define LANES(off, v, w, x, y) \
	LDPW	off(R0), (x, y)	\
	MULW	R12, x, x	\
	MULW	R12, y, y	\
	ADDW	x, v, v	\
	ADDW	y, w, w	\
	RORW	$19, v, v	\
	RORW	$19, w, w	\
	MULW	R11, v, v	\
	MULW	R11, w, w

#define ROUND(off) \
	LANES(off, R2, R3, R6, R7)	\
	LANES(off+8, R4, R5, R8, R9)

// The same with MADD: fewer instructions, faster for short inputs.
#define SHORTLANES(off, v, w, x, y) \
	LDPW	off(R0), (x, y)	\
	MADDW	R12, v, x, v	\
	MADDW	R12, w, y, w	\
	RORW	$19, v, v	\
	RORW	$19, w, w	\
	MULW	R11, v, v	\
	MULW	R11, w, w

#define WORD(x) \
	MADDW	R13, R2, x, R2	\
	RORW	$15, R2, R2	\
	MULW	R14, R2, R2

#define BYTE(x) \
	MADDW	R15, R2, x, R2	\
	RORW	$21, R2, R2	\
	MULW	R11, R2, R2

// func ChecksumZero(input []byte) uint32
TEXT ·ChecksumZero(SB), NOSPLIT, $0-28
	MOVD	input_base+0(FP), R0
	MOVD	input_len+8(FP), R1
	MOVD	$2654435761, R11
	MOVD	$2246822519, R12
	MOVD	$3266489917, R13
	MOVD	$668265263, R14
	MOVD	$374761393, R15
	MOVD	R1, R16
	ADDW	R15, R1, R2
	SUBS	$16, R1
	BLO	tail
	MOVD	$606290984, R2	// prime1 + prime2
	MOVD	$2246822519, R3	// prime2
	MOVD	ZR, R4
	MOVD	$1640531535, R5	// -prime1
	SUBS	$(128-16), R1
	BLO	short
	PCALIGN	$32

loop:
	ROUND(0)
	ROUND(16)
	ROUND(32)
	ROUND(48)
	ROUND(64)
	ROUND(80)
	ROUND(96)
	ROUND(112)
	ADD	$128, R0
	SUBS	$128, R1
	BHS	loop

short:	// up to 7 rounds
	ADDS	$(128-16), R1
	BLT	merge

one:
	SHORTLANES(0, R2, R3, R6, R7)
	SHORTLANES(8, R4, R5, R8, R9)
	ADD	$16, R0
	SUBS	$16, R1
	BHS	one

merge:
	RORW	$31, R2, R2
	RORW	$25, R3, R3
	RORW	$20, R4, R4
	RORW	$14, R5, R5
	ADDW	R3, R2
	ADDW	R5, R4
	ADDW	R16, R2
	ADDW	R4, R2

tail:	// the last four bits of the length say what is left
	TBZ	$3, R16, four
	LDPW.P	8(R0), (R6, R7)
	WORD(R6)
	WORD(R7)

four:
	TBZ	$2, R16, two
	MOVWU.P	4(R0), R6
	WORD(R6)

two:
	TBZ	$1, R16, single
	MOVBU	(R0), R6
	MOVBU	1(R0), R7
	ADD	$2, R0
	BYTE(R6)
	BYTE(R7)

single:
	TBZ	$0, R16, done
	MOVBU	(R0), R6
	BYTE(R6)

done:
	EORW	R2>>15, R2, R2
	MULW	R12, R2, R2
	EORW	R2>>13, R2, R2
	MULW	R13, R2, R2
	EORW	R2>>16, R2, R2
	MOVW	R2, ret+24(FP)
	RET
