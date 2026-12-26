#include "textflag.h"

// func memmove(to, from unsafe.Pointer, n uintptr)
//
// VL is the size of an SVE vector, 32 bytes on Kunpeng 920B.
//   n <= VL    one predicated vector: no branches on the length, no loops over bytes
//   n <= 2*VL  the first and the last vector, they may overlap
//   n <= 4*VL  the first two and the last two vectors
//   longer     the same ends, and between them a loop over blocks of 2*VL
//              bytes that start at a multiple of 2*VL in the destination
// Outside of the loop everything is loaded before the first store, so an
// overlap of the two buffers only decides the direction of the loop.
//
// R0 dst, R1 src, R2 n, R3 VL, R4 src+n, R5 dst+n, R6 dst-src, R8 2*VL
TEXT ·memmove(SB), NOSPLIT|NOFRAME, $0-24
	MOVD	to+0(FP), R0
	MOVD	from+8(FP), R1
	MOVD	n+16(FP), R2
	WORD $0x04bf5023 // rdvl x3, #1
	WORD $0x25221fe0 // whilelo p0.b, xzr, x2
	CMP	R3, R2
	BHI	over1
	WORD $0xa400a020 // ld1b {z0.b}, p0/z, [x1]
	WORD $0xe400e000 // st1b {z0.b}, p0, [x0]
	RET

over1:	// p0 is all true from here on
	ADD	R1, R2, R4
	ADD	R0, R2, R5
	WORD $0xa5e0a020 // ld1d {z0.d}, p0/z, [x1]
	WORD $0xa5efa083 // ld1d {z3.d}, p0/z, [x4, #-1, mul vl]
	WORD $0xeb03045f // cmp x2, x3, lsl #1
	BHI	over2
	WORD $0xe5e0e000 // st1d {z0.d}, p0, [x0]
	WORD $0xe5efe0a3 // st1d {z3.d}, p0, [x5, #-1, mul vl]
	RET

over2:
	WORD $0xa5e1a021 // ld1d {z1.d}, p0/z, [x1, #1, mul vl]
	WORD $0xa5eea082 // ld1d {z2.d}, p0/z, [x4, #-2, mul vl]
	WORD $0xeb03085f // cmp x2, x3, lsl #2
	BHI	long

ends:
	WORD $0xe5e0e000 // st1d {z0.d}, p0, [x0]
	WORD $0xe5e1e001 // st1d {z1.d}, p0, [x0, #1, mul vl]
	WORD $0xe5eee0a2 // st1d {z2.d}, p0, [x5, #-2, mul vl]
	WORD $0xe5efe0a3 // st1d {z3.d}, p0, [x5, #-1, mul vl]
	RET

long:	// R10 position in dst, R1 in src, R7 where the loop may stop
	SUB	R1, R0, R6
	LSL	$1, R3, R8
	NEG	R8, R9
	CMP	R2, R6
	BLO	backward
	AND	R9, R0, R10
	ADD	R8, R10, R10
	SUB	R6, R10, R1
	SUB	R8, R5, R7
	TST	$15, R6
	CCMP	EQ, R3, $31, $0
	BHI	forwardq
	PCALIGN	$32

forward:
	WORD $0xa5e0a030 // ld1d {z16.d}, p0/z, [x1]
	WORD $0xa5e1a031 // ld1d {z17.d}, p0/z, [x1, #1, mul vl]
	ADD	R8, R1, R1
	WORD $0xe5e0e150 // st1d {z16.d}, p0, [x10]
	WORD $0xe5e1e151 // st1d {z17.d}, p0, [x10, #1, mul vl]
	ADD	R8, R10, R10
	CMP	R7, R10
	BLO	forward
	B	ends

	// Source and destination have the same alignment to 16: loads of 16 bytes
	// never cross a cache line, and four 16-byte stores are faster than two
	// vector stores.
	PCALIGN	$32

forwardq:
	FMOVQ	(R1), F16
	FMOVQ	16(R1), F17
	FMOVQ	32(R1), F18
	FMOVQ	48(R1), F19
	ADD	$64, R1, R1
	FMOVQ	F16, (R10)
	FMOVQ	F17, 16(R10)
	FMOVQ	F18, 32(R10)
	FMOVQ	F19, 48(R10)
	ADD	$64, R10, R10
	CMP	R7, R10
	BLO	forwardq
	B	ends

backward:	// src <= dst < src+n
	CBZ	R6, same
	SUB	$1, R5, R10
	AND	R9, R10, R10
	SUB	R6, R10, R1
	ADD	R8, R0, R7
	TST	$15, R6
	CCMP	EQ, R3, $31, $0
	BHI	backwardq
	PCALIGN	$32

backwardz:
	WORD $0xa5eea030 // ld1d {z16.d}, p0/z, [x1, #-2, mul vl]
	WORD $0xa5efa031 // ld1d {z17.d}, p0/z, [x1, #-1, mul vl]
	SUB	R8, R1, R1
	WORD $0xe5eee150 // st1d {z16.d}, p0, [x10, #-2, mul vl]
	WORD $0xe5efe151 // st1d {z17.d}, p0, [x10, #-1, mul vl]
	SUB	R8, R10, R10
	CMP	R7, R10
	BHI	backwardz
	B	ends

	PCALIGN	$32

backwardq:
	FMOVQ	-64(R1), F16
	FMOVQ	-48(R1), F17
	FMOVQ	-32(R1), F18
	FMOVQ	-16(R1), F19
	SUB	$64, R1, R1
	FMOVQ	F16, -64(R10)
	FMOVQ	F17, -48(R10)
	FMOVQ	F18, -32(R10)
	FMOVQ	F19, -16(R10)
	SUB	$64, R10, R10
	CMP	R7, R10
	BHI	backwardq
	B	ends

same:
	RET
