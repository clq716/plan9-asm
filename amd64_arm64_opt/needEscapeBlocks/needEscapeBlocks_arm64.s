#include "textflag.h"

// func needEscapeBlocks(b string) bool
//
// len(b) is a positive multiple of 16. Reports whether b has a byte below 0x20
// or one of the bytes " ' < \.
//
// i = |x-62| is less than 32 for the bytes 31 to 93. Every i belongs to two bytes,
// 62-i and 62+i, and escapeTable[i] is a number that brings only the one that has
// to be escaped below 32 when it is subtracted, and never the other one. It is 0
// for all other i. So the smallest x-escapeTable[|x-62|] tells the result, with
// four instructions for 16 bytes: UABD, TBL, SUB, UMIN.
//
// Bytes may be looked at twice, so vectors overlap instead of a loop for the rest.
DATA	·escapeTable+0(SB)/8, $0x00000000001d0000
DATA	·escapeTable+8(SB)/8, $0x0000000000000000
DATA	·escapeTable+16(SB)/8, $0x2700000000000000
DATA	·escapeTable+24(SB)/8, $0x005c002200000000
GLOBL	·escapeTable(SB), RODATA|NOPTR, $32

TEXT ·needEscapeBlocks(SB), NOSPLIT|NOFRAME, $0-17
	MOVD	b_base+0(FP), R0
	MOVD	b_len+8(FP), R1
	MOVD	$·escapeTable(SB), R2
	VLD1	(R2), [V30.B16, V31.B16]
	VMOVI	$62, V29.B16
	SUB	$16, R1, R3	// offset of the last vector
	CMP	$32, R1
	BHI	over32
	FMOVQ	(R0), F0
	WORD $0x3ce36801 // ldr q1, [x0, x3]
	WORD $0x6e3d7404 // uabd v4.16b, v0.16b, v29.16b
	WORD $0x6e3d7425 // uabd v5.16b, v1.16b, v29.16b
	VTBL	V4.B16, [V30.B16, V31.B16], V4.B16
	VTBL	V5.B16, [V30.B16, V31.B16], V5.B16
	VSUB	V4.B16, V0.B16, V0.B16
	VSUB	V5.B16, V1.B16, V1.B16
	VUMIN	V1.B16, V0.B16, V0.B16
	WORD $0x6e31a800 // uminv b0, v0.16b
	FMOVS	F0, R3
	CMPW	$32, R3
	CSET	LO, R3
	MOVB	R3, ret+16(FP)
	RET

over32:
	CMP	$64, R1
	BHI	over64
	FMOVQ	(R0), F0
	FMOVQ	16(R0), F1
	SUB	$16, R3, R4
	WORD $0x3ce46802 // ldr q2, [x0, x4]
	WORD $0x3ce36803 // ldr q3, [x0, x3]
	WORD $0x6e3d7404 // uabd v4.16b, v0.16b, v29.16b
	WORD $0x6e3d7425 // uabd v5.16b, v1.16b, v29.16b
	WORD $0x6e3d7446 // uabd v6.16b, v2.16b, v29.16b
	WORD $0x6e3d7467 // uabd v7.16b, v3.16b, v29.16b
	VTBL	V4.B16, [V30.B16, V31.B16], V4.B16
	VTBL	V5.B16, [V30.B16, V31.B16], V5.B16
	VTBL	V6.B16, [V30.B16, V31.B16], V6.B16
	VTBL	V7.B16, [V30.B16, V31.B16], V7.B16
	VSUB	V4.B16, V0.B16, V0.B16
	VSUB	V5.B16, V1.B16, V1.B16
	VSUB	V6.B16, V2.B16, V2.B16
	VSUB	V7.B16, V3.B16, V3.B16
	VUMIN	V1.B16, V0.B16, V0.B16
	VUMIN	V3.B16, V2.B16, V2.B16
	VUMIN	V2.B16, V0.B16, V0.B16
	WORD $0x6e31a800 // uminv b0, v0.16b
	FMOVS	F0, R3
	CMPW	$32, R3
	CSET	LO, R3
	MOVB	R3, ret+16(FP)
	RET

over64:	// the last 64 bytes, they may overlap with the blocks in front of them
	ADD	R0, R1, R4
	SUB	$64, R4, R4
	FMOVQ	(R4), F0
	FMOVQ	16(R4), F1
	FMOVQ	32(R4), F2
	FMOVQ	48(R4), F3
	WORD $0x6e3d7404 // uabd v4.16b, v0.16b, v29.16b
	WORD $0x6e3d7425 // uabd v5.16b, v1.16b, v29.16b
	WORD $0x6e3d7446 // uabd v6.16b, v2.16b, v29.16b
	WORD $0x6e3d7467 // uabd v7.16b, v3.16b, v29.16b
	VTBL	V4.B16, [V30.B16, V31.B16], V4.B16
	VTBL	V5.B16, [V30.B16, V31.B16], V5.B16
	VTBL	V6.B16, [V30.B16, V31.B16], V6.B16
	VTBL	V7.B16, [V30.B16, V31.B16], V7.B16
	VSUB	V4.B16, V0.B16, V0.B16
	VSUB	V5.B16, V1.B16, V1.B16
	VSUB	V6.B16, V2.B16, V2.B16
	VSUB	V7.B16, V3.B16, V3.B16
	VUMIN	V1.B16, V0.B16, V0.B16
	VUMIN	V3.B16, V2.B16, V2.B16
	VUMIN	V2.B16, V0.B16, V0.B16
	VORR	V0.B16, V0.B16, V28.B16
	PCALIGN	$32

loop:
	FLDPQ	(R0), (F0, F1)
	FLDPQ	32(R0), (F2, F3)
	ADD	$64, R0, R0
	WORD $0x6e3d7404 // uabd v4.16b, v0.16b, v29.16b
	WORD $0x6e3d7425 // uabd v5.16b, v1.16b, v29.16b
	WORD $0x6e3d7446 // uabd v6.16b, v2.16b, v29.16b
	WORD $0x6e3d7467 // uabd v7.16b, v3.16b, v29.16b
	VTBL	V4.B16, [V30.B16, V31.B16], V4.B16
	VTBL	V5.B16, [V30.B16, V31.B16], V5.B16
	VTBL	V6.B16, [V30.B16, V31.B16], V6.B16
	VTBL	V7.B16, [V30.B16, V31.B16], V7.B16
	VSUB	V4.B16, V0.B16, V0.B16
	VSUB	V5.B16, V1.B16, V1.B16
	VSUB	V6.B16, V2.B16, V2.B16
	VSUB	V7.B16, V3.B16, V3.B16
	VUMIN	V1.B16, V0.B16, V0.B16
	VUMIN	V3.B16, V2.B16, V2.B16
	VUMIN	V2.B16, V0.B16, V0.B16
	VUMIN	V0.B16, V28.B16, V28.B16
	CMP	R4, R0
	BLO	loop
	VORR	V28.B16, V28.B16, V0.B16
	WORD $0x6e31a800 // uminv b0, v0.16b
	FMOVS	F0, R3
	CMPW	$32, R3
	CSET	LO, R3
	MOVB	R3, ret+16(FP)
	RET
