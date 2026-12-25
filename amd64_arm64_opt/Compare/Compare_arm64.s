#include "textflag.h"

// func Compare(a, b []byte) int
//
// The first 16 bytes are compared in general registers, because many keys differ
// there and the result is ready earlier than with vectors. The vector part starts
// again at a[0], so it does not have to wait for anything.
//
// VL is the size of an SVE vector, 32 bytes on Kunpeng 920B. The first vectors
// are filled with zeros behind the end of a and b. If they are equal and the
// shorter slice ends there, then the lengths decide; if they differ, then the
// first difference decides, also if it is behind the end of one slice.
//
// R0 len(a), R1 len(b), R2 a, R3 b, R4 VL, R5 end of a, R6 last position with
// four vectors, R7 bytes behind the first 16
TEXT ·Compare(SB), NOSPLIT|NOFRAME, $0-56
	MOVD	a_base+0(FP), R2
	MOVD	a_len+8(FP), R0
	MOVD	b_base+24(FP), R3
	MOVD	b_len+32(FP), R1
	CMP	R1, R0
	CSEL	LO, R0, R1, R6
	SUBS	$16, R6, R7
	BLO	under16
	LDP	(R2), (R4, R8)
	LDP	(R3), (R5, R9)
	CMP	R4, R5
	BNE	word
	CMP	R8, R9
	BNE	word2
	CBZ	R7, lengths

vector:
	WORD $0x25201fe0 // whilelo p0.b, xzr, x0
	WORD $0x25211fe1 // whilelo p1.b, xzr, x1
	WORD $0x2518e3e2 // ptrue p2.b
	WORD $0xa400a040 // ld1b {z0.b}, p0/z, [x2]
	WORD $0xa400a461 // ld1b {z1.b}, p1/z, [x3]
	WORD $0x2401a811 // cmpne p1.b, p2/z, z0.b, z1.b
	BNE	differ
	WORD $0x04bf5024 // rdvl x4, #1
	CMP	R4, R6
	BHI	long

lengths:
	CMP	R1, R0
	CSET	NE, R0
	CNEG	LO, R0, R0
	MOVD	R0, ret+48(FP)
	RET

differ:	// p1 marks the differences; N is the result for the first of them
	WORD $0x24000431 // cmphi p1.b, p1/z, z1.b, z0.b
	MOVD	$1, R0
	CNEG	MI, R0, R0
	MOVD	R0, ret+48(FP)
	RET

word2:
	MOVD	R8, R4
	MOVD	R9, R5

word:	// the first different byte decides
	REV	R4, R4
	REV	R5, R5
	CMP	R5, R4
	MOVD	$1, R0
	CNEG	LO, R0, R0
	MOVD	R0, ret+48(FP)
	RET

under16:
	ADDS	$8, R7, R7
	BLT	vector
	MOVD	(R2), R4
	MOVD	(R3), R5
	CMP	R4, R5
	BNE	word
	CBZ	R7, lengths
	MOVD	(R2)(R7), R4	// the last 8 bytes
	MOVD	(R3)(R7), R5
	CMP	R4, R5
	BNE	word
	B	lengths

long:
	CMP	R2, R3
	BEQ	lengths
	ADD	R2, R6, R5
	SUB	R2, R3, R9
	ADD	R4, R2, R2	// the next multiple of VL
	NEG	R4, R7
	AND	R7, R2, R2
	ADD	R2, R9, R3
	SUB	R4<<2, R5, R6
	CMP	R6, R2
	BLS	loop

tail:	// less than four vectors
	WORD $0x25251c40 // whilelo p0.b, x2, x5
	BEQ	lengths
	WORD $0xa400a040 // ld1b {z0.b}, p0/z, [x2]
	WORD $0xa400a061 // ld1b {z1.b}, p0/z, [x3]
	WORD $0x2401a011 // cmpne p1.b, p0/z, z0.b, z1.b
	BNE	differ
	ADD	R4, R2, R2
	ADD	R4, R3, R3
	B	tail

	PCALIGN	$64

loop:
	WORD $0xa400a840 // ld1b {z0.b}, p2/z, [x2]
	WORD $0xa400a861 // ld1b {z1.b}, p2/z, [x3]
	WORD $0x2401a811 // cmpne p1.b, p2/z, z0.b, z1.b
	BNE	differ
	WORD $0xa401a840 // ld1b {z0.b}, p2/z, [x2, #1, mul vl]
	WORD $0xa401a861 // ld1b {z1.b}, p2/z, [x3, #1, mul vl]
	WORD $0x2401a811 // cmpne p1.b, p2/z, z0.b, z1.b
	BNE	differ
	WORD $0xa402a840 // ld1b {z0.b}, p2/z, [x2, #2, mul vl]
	WORD $0xa402a861 // ld1b {z1.b}, p2/z, [x3, #2, mul vl]
	WORD $0x2401a811 // cmpne p1.b, p2/z, z0.b, z1.b
	BNE	differ
	WORD $0xa403a840 // ld1b {z0.b}, p2/z, [x2, #3, mul vl]
	WORD $0xa403a861 // ld1b {z1.b}, p2/z, [x3, #3, mul vl]
	WORD $0x2401a811 // cmpne p1.b, p2/z, z0.b, z1.b
	BNE	differ
	ADD	R4<<2, R2, R2
	ADD	R4<<2, R3, R3
	CMP	R6, R2
	BLS	loop
	B	tail
