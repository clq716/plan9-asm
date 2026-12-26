#include "textflag.h"

// func IndexByteString(s string, c byte) int
//
// VL is the size of an SVE vector, 32 bytes on Kunpeng 920B. The first vector
// starts at s[0] and may be partial, the next ones start at multiples of VL, so
// that no load crosses a cache line. A comparison sets the flags, therefore one
// branch per vector is cheaper than combining the results of several vectors,
// and the position is known at once.
//
// R0 s, R2 len, R3 position, R4 VL, R5 end, R6 last position with four vectors
TEXT ·IndexByteString(SB), NOSPLIT|NOFRAME, $0-32
	MOVD	s_base+0(FP), R0
	MOVD	s_len+8(FP), R2
	CBZ	R2, none
	MOVBU	c+16(FP), R1
	WORD $0x05203820 // dup z0.b, w1
	WORD $0x25221fe0 // whilelo p0.b, xzr, x2
	WORD $0xa400a001 // ld1b {z1.b}, p0/z, [x0]
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	BNE	first
	WORD $0x04bf5024 // rdvl x4, #1
	CMP	R4, R2
	BLS	none

	ADD	R0, R2, R5
	ADD	R4, R0, R3
	NEG	R4, R7
	AND	R7, R3, R3
	SUB	R4<<2, R5, R6
	WORD $0x2518e3e0 // ptrue p0.b
	CMP	R6, R3
	BHI	tail
	PCALIGN	$64

loop:
	WORD $0xa400a061 // ld1b {z1.b}, p0/z, [x3]
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	BNE	hit
	WORD $0xa401a061 // ld1b {z1.b}, p0/z, [x3, #1, mul vl]
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	BNE	hit1
	WORD $0xa402a061 // ld1b {z1.b}, p0/z, [x3, #2, mul vl]
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	BNE	hit2
	WORD $0xa403a061 // ld1b {z1.b}, p0/z, [x3, #3, mul vl]
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	BNE	hit3
	ADD	R4<<2, R3, R3
	CMP	R6, R3
	BLS	loop

tail:	// less than four vectors
	WORD $0x25251c60 // whilelo p0.b, x3, x5
	BEQ	none
	WORD $0xa400a061 // ld1b {z1.b}, p0/z, [x3]
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	BNE	hit
	ADD	R4, R3, R3
	B	tail

none:
	MOVD	$-1, R0
	MOVD	R0, ret+24(FP)
	RET

first:	// count the bytes before the first match
	WORD $0x25904021 // brkb p1.b, p0/z, p1.b
	WORD $0x25208020 // cntp x0, p0, p1.b
	MOVD	R0, ret+24(FP)
	RET

hit3:
	ADD	R4, R3, R3

hit2:
	ADD	R4, R3, R3

hit1:
	ADD	R4, R3, R3

hit:
	WORD $0x25904021 // brkb p1.b, p0/z, p1.b
	SUB	R0, R3, R0
	WORD $0x252c8820 // incp x0, p1.b
	MOVD	R0, ret+24(FP)
	RET
