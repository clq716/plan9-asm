#include "textflag.h"

// func lastIndexByteTwo(s []byte, b1, b2 byte) int
//
// VL is the size of an SVE vector, 32 bytes on Kunpeng 920B. The first vector
// covers the end of s, the next ones start at multiples of VL, so that no load
// crosses a cache line, and the last one starts at s[0].
//
// If b1 and b2 are both even or both odd, as the two cases of a letter are, then
// c = (b1+b2)/2 is a whole number, and x is one of the two bytes exactly if
// |x-c| = |b1-c|. That takes one subtraction and one comparison per vector.
// Other pairs take two comparisons.
//
// R0 s, R2 len, R3 address of the vector, everything behind it is done,
// R4 VL, R6 lowest R3 with four (two) more vectors
TEXT ·lastIndexByteTwo(SB), NOSPLIT|NOFRAME, $0-40
	MOVD	s_base+0(FP), R0
	MOVD	s_len+8(FP), R2
	CBZ	R2, none
	MOVBU	b1+24(FP), R1
	MOVBU	b2+25(FP), R7
	WORD $0x04bf5024 // rdvl x4, #1
	WORD $0x2518e3e2 // ptrue p2.b
	SUBS	R4, R2, R3
	CSEL	LO, ZR, R3, R3
	WORD $0x25221c60 // whilelo p0.b, x3, x2
	WORD $0xa4034001 // ld1b {z1.b}, p0/z, [x0, x3]
	WORD $0x05203820 // dup z0.b, w1
	ADD	R1, R7, R8
	TBNZ	$0, R8, two
	LSR	$1, R8, R8
	WORD $0x05203902 // dup z2.b, w8
	WORD $0x040d0840 // uabd z0.b, p2/m, z0.b, z2.b
	WORD $0x040d0841 // uabd z1.b, p2/m, z1.b, z2.b
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	BNE	last
	CBZ	R3, none

	ADD	R0, R3, R3	// round up, the bytes above have been compared already
	ADD	R4, R3, R3
	SUB	$1, R3, R3
	NEG	R4, R7
	AND	R7, R3, R3
	ADD	R4<<2, R0, R6
	CMP	R6, R3
	BLO	tail
	PCALIGN	$64

loop:
	SUB	R4<<2, R3, R3
	WORD $0xa403a861 // ld1b {z1.b}, p2/z, [x3, #3, mul vl]
	WORD $0x040d0841 // uabd z1.b, p2/m, z1.b, z2.b
	WORD $0x2400a821 // cmpeq p1.b, p2/z, z1.b, z0.b
	BNE	hit3
	WORD $0xa402a861 // ld1b {z1.b}, p2/z, [x3, #2, mul vl]
	WORD $0x040d0841 // uabd z1.b, p2/m, z1.b, z2.b
	WORD $0x2400a821 // cmpeq p1.b, p2/z, z1.b, z0.b
	BNE	hit2
	WORD $0xa401a861 // ld1b {z1.b}, p2/z, [x3, #1, mul vl]
	WORD $0x040d0841 // uabd z1.b, p2/m, z1.b, z2.b
	WORD $0x2400a821 // cmpeq p1.b, p2/z, z1.b, z0.b
	BNE	hit1
	WORD $0xa400a861 // ld1b {z1.b}, p2/z, [x3]
	WORD $0x040d0841 // uabd z1.b, p2/m, z1.b, z2.b
	WORD $0x2400a821 // cmpeq p1.b, p2/z, z1.b, z0.b
	BNE	hit
	CMP	R6, R3
	BHS	loop

tail:	// less than four vectors
	SUB	R4, R3, R3
	CMP	R0, R3
	BLS	head
	WORD $0xa400a861 // ld1b {z1.b}, p2/z, [x3]
	WORD $0x040d0841 // uabd z1.b, p2/m, z1.b, z2.b
	WORD $0x2400a821 // cmpeq p1.b, p2/z, z1.b, z0.b
	BEQ	tail
	B	hit

head:	// from s[0] to the end of this vector
	ADD	R4, R3, R3
	WORD $0x25231c00 // whilelo p0.b, x0, x3
	WORD $0xa400a001 // ld1b {z1.b}, p0/z, [x0]
	WORD $0x040d0841 // uabd z1.b, p2/m, z1.b, z2.b
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	MOVD	ZR, R3
	BNE	last

none:
	MOVD	$-1, R0
	MOVD	R0, ret+32(FP)
	RET

hit3:
	ADD	R4, R3, R3

hit2:
	ADD	R4, R3, R3

hit1:
	ADD	R4, R3, R3

hit:
	SUB	R0, R3, R3

last:	// R3 is an index now; count the elements behind the last match
	WORD $0x05344021 // rev p1.b, p1.b
	WORD $0x25904821 // brkb p1.b, p2/z, p1.b
	ADD	R4, R3, R3
	SUB	$1, R3, R3
	WORD $0x252d8823 // decp x3, p1.b
	MOVD	R3, ret+32(FP)
	RET

two:
	WORD $0x052038e2 // dup z2.b, w7
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	WORD $0x2402a023 // cmpeq p3.b, p0/z, z1.b, z2.b
	WORD $0x25c34021 // orrs p1.b, p0/z, p1.b, p3.b
	BNE	last
	CBZ	R3, none

	ADD	R0, R3, R3
	ADD	R4, R3, R3
	SUB	$1, R3, R3
	NEG	R4, R7
	AND	R7, R3, R3
	ADD	R4<<1, R0, R6
	CMP	R6, R3
	BLO	twotail
	PCALIGN	$32

twoloop:
	WORD $0xa40fa863 // ld1b {z3.b}, p2/z, [x3, #-1, mul vl]
	WORD $0xa40ea861 // ld1b {z1.b}, p2/z, [x3, #-2, mul vl]
	WORD $0x2400a861 // cmpeq p1.b, p2/z, z3.b, z0.b
	BNE	twotail
	WORD $0x2402a861 // cmpeq p1.b, p2/z, z3.b, z2.b
	BNE	twotail
	WORD $0x2400a821 // cmpeq p1.b, p2/z, z1.b, z0.b
	BNE	twotail
	WORD $0x2402a821 // cmpeq p1.b, p2/z, z1.b, z2.b
	BNE	twotail
	SUB	R4<<1, R3, R3
	CMP	R6, R3
	BHS	twoloop

twotail:	// less than two vectors, or a match in the next two
	SUB	R4, R3, R3
	CMP	R0, R3
	BLS	twohead
	WORD $0xa400a861 // ld1b {z1.b}, p2/z, [x3]
	WORD $0x2400a821 // cmpeq p1.b, p2/z, z1.b, z0.b
	WORD $0x2402a823 // cmpeq p3.b, p2/z, z1.b, z2.b
	WORD $0x25c34821 // orrs p1.b, p2/z, p1.b, p3.b
	BEQ	twotail
	B	hit

twohead:
	ADD	R4, R3, R3
	WORD $0x25231c00 // whilelo p0.b, x0, x3
	WORD $0xa400a001 // ld1b {z1.b}, p0/z, [x0]
	WORD $0x2400a021 // cmpeq p1.b, p0/z, z1.b, z0.b
	WORD $0x2402a023 // cmpeq p3.b, p0/z, z1.b, z2.b
	WORD $0x25c34021 // orrs p1.b, p0/z, p1.b, p3.b
	MOVD	ZR, R3
	BNE	last
	B	none
