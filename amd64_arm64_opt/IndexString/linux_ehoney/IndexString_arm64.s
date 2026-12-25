#include "textflag.h"

// func IndexString(a, b string) int
//
// Requires len(b) >= 2. A match can start at t = len(a)-len(b)+1 positions. One
// step compares the first and the last byte of b at VL positions, VL is the size
// of an SVE vector, 32 bytes on Kunpeng 920B. At the first position where both
// are equal, all of b is compared. If that fails, the other bytes of b are
// compared one by one, but at all positions that are left at the same time, so
// that inputs with many partial matches are not slow.
//
// R0 a, R1 len(a), R2 b, R3 len(b), R4 VL, R5 t, R6 position, R7 a+len(b)-1,
// R8 last position with two vectors, Z0 first byte of b, Z1 last byte of b,
// P0 valid positions of this step, P1 possible matches
TEXT ·IndexString(SB), NOSPLIT|NOFRAME, $0-40
	MOVD	a_base+0(FP), R0
	MOVD	a_len+8(FP), R1
	MOVD	b_base+16(FP), R2
	MOVD	b_len+24(FP), R3
	SUB	$1, R3, R7
	SUBS	R7, R1, R5
	BLE	none
	ADD	R2, R7, R9
	ADD	R0, R7, R7
	WORD $0x2518e3e7 // ptrue p7.b
	WORD $0x25251fe0 // whilelo p0.b, xzr, x5
	WORD $0x84409c40 // ld1rb {z0.b}, p7/z, [x2]
	WORD $0x84409d21 // ld1rb {z1.b}, p7/z, [x9]
	WORD $0xa400a002 // ld1b {z2.b}, p0/z, [x0]
	WORD $0xa400a0e3 // ld1b {z3.b}, p0/z, [x7]
	MOVD	ZR, R6
	WORD $0x04bf5024 // rdvl x4, #1
	WORD $0x2400a041 // cmpeq p1.b, p0/z, z2.b, z0.b
	WORD $0x2401a461 // cmpeq p1.b, p1/z, z3.b, z1.b
	BNE	candidate
	CMP	R4, R5
	BLS	none

second:
	ADD	R0, R4, R6	// a+R6 is a multiple of VL from now on
	NEG	R4, R9
	AND	R9, R6, R6
	SUB	R0, R6, R6
	SUB	R4<<1, R5, R8
	CMP	R8, R6
	BLE	loop

tail:	// less than two vectors
	WORD $0x25251cc0 // whilelo p0.b, x6, x5
	BEQ	none
	WORD $0xa4064002 // ld1b {z2.b}, p0/z, [x0, x6]
	WORD $0xa40640e3 // ld1b {z3.b}, p0/z, [x7, x6]
	WORD $0x2400a041 // cmpeq p1.b, p0/z, z2.b, z0.b
	WORD $0x2401a461 // cmpeq p1.b, p1/z, z3.b, z1.b
	BNE	candidate
	ADD	R4, R6, R6
	B	tail

none:
	MOVD	$-1, R0
	MOVD	R0, ret+32(FP)
	RET

	PCALIGN	$32

loop:	// all elements of P0 are active since the first vector
	WORD $0xa4064002 // ld1b {z2.b}, p0/z, [x0, x6]
	WORD $0xa40640e3 // ld1b {z3.b}, p0/z, [x7, x6]
	WORD $0x2400a041 // cmpeq p1.b, p0/z, z2.b, z0.b
	WORD $0x2401a461 // cmpeq p1.b, p1/z, z3.b, z1.b
	BNE	candidate
	ADD	R4, R6, R6
	WORD $0xa4064002 // ld1b {z2.b}, p0/z, [x0, x6]
	WORD $0xa40640e3 // ld1b {z3.b}, p0/z, [x7, x6]
	WORD $0x2400a041 // cmpeq p1.b, p0/z, z2.b, z0.b
	WORD $0x2401a461 // cmpeq p1.b, p1/z, z3.b, z1.b
	BNE	candidate
	ADD	R4, R6, R6
	CMP	R8, R6
	BLE	loop
	B	tail

candidate:	// p1 marks positions where the first and the last byte are equal
	WORD $0x25905c22 // brkb p2.b, p7/z, p1.b
	WORD $0x25209c49 // cntp x9, p7, p2.b
	ADD	R6, R9, R9
	CMP	$2, R3
	BEQ	found
	ADD	R0, R9, R10
	MOVD	ZR, R11

verify:
	WORD $0x25231d63 // whilelo p3.b, x11, x3
	WORD $0xa40b4d44 // ld1b {z4.b}, p3/z, [x10, x11]
	WORD $0xa40b4c45 // ld1b {z5.b}, p3/z, [x2, x11]
	WORD $0x2405ac92 // cmpne p2.b, p3/z, z4.b, z5.b
	BNE	others
	ADD	R4, R11, R11
	CMP	R3, R11
	BLO	verify

found:
	MOVD	R9, ret+32(FP)
	RET

others:
	ADD	R0, R6, R12
	ADD	$1, R2, R11
	SUB	$2, R3, R10

column:	// the next byte of b at all positions that are left
	ADD	$1, R12, R12
	WORD $0x84409d64 // ld1rb {z4.b}, p7/z, [x11]
	WORD $0xa400a185 // ld1b {z5.b}, p0/z, [x12]
	WORD $0x2404a4a1 // cmpeq p1.b, p1/z, z5.b, z4.b
	BEQ	next
	ADD	$1, R11, R11
	SUBS	$1, R10, R10
	BNE	column
	WORD $0x25905c22 // brkb p2.b, p7/z, p1.b
	WORD $0x25209c49 // cntp x9, p7, p2.b
	ADD	R6, R9, R9
	MOVD	R9, ret+32(FP)
	RET

next:	// no match in this vector
	CBZ	R6, first
	ADD	R4, R6, R6
	CMP	R8, R6
	BLE	loop
	B	tail

first:
	CMP	R4, R5
	BHI	second
	B	none
