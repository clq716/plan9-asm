#include "textflag.h"

// func maskAsm(b *byte, len int, key uint32) uint32
//
// XORs b with the repeated key and returns the key for the byte after b.
//
// Up to 64 bytes take one or two SVE vectors with a predicate, without branches
// on the single bits of the length. Longer messages are handled in blocks of 64
// bytes, the rest again with SVE. From 1024 bytes on the blocks are aligned: a
// message follows a header of 2 to 14 bytes, and loads and stores that cross a
// cache line are expensive.
//
// R0 b, R1 len, R2 key for the byte at R0, R4 size of an SVE vector and position
TEXT ·maskAsm(SB), NOSPLIT|NOFRAME, $0-28
	MOVD	b+0(FP), R0
	MOVD	len+8(FP), R1
	MOVWU	key+16(FP), R2
	LSL	$3, R1, R3
	RORW	R3, R2, R3
	MOVW	R3, ret+24(FP)
	CMP	$64, R1
	BHI	long

short:	// at most 64 bytes
	WORD $0x05a03840 // dup z0.s, w2
	WORD $0x04bf5024 // rdvl x4, #1
	WORD $0x25211fe0 // whilelo p0.b, xzr, x1
	WORD $0xa400a001 // ld1b {z1.b}, p0/z, [x0]
	WORD $0x04a03021 // eor z1.d, z1.d, z0.d
	WORD $0xe400e001 // st1b {z1.b}, p0, [x0]
	CMP	R4, R1
	BLS	done

more:
	WORD $0x25211c80 // whilelo p0.b, x4, x1
	WORD $0xa4044001 // ld1b {z1.b}, p0/z, [x0, x4]
	WORD $0x04a03021 // eor z1.d, z1.d, z0.d
	WORD $0xe4044001 // st1b {z1.b}, p0, [x0, x4]
	WORD $0x0430e3e4 // incb x4
	CMP	R1, R4
	BLO	more

done:
	RET

long:
	VDUP	R2, V0.S4
	CMP	$1024, R1
	BHS	align

blocks:
	SUB	$64, R1, R1
	PCALIGN	$32

loop:
	FLDPQ	(R0), (F16, F17)
	VEOR	V16.B16, V0.B16, V16.B16
	VEOR	V17.B16, V0.B16, V17.B16
	FMOVQ	F16, (R0)
	FMOVQ	F17, 16(R0)
	FLDPQ	32(R0), (F18, F19)
	VEOR	V18.B16, V0.B16, V18.B16
	VEOR	V19.B16, V0.B16, V19.B16
	FMOVQ	F18, 32(R0)
	FMOVQ	F19, 48(R0)
	ADD	$64, R0, R0
	SUBS	$64, R1, R1
	BHI	loop
	ADD	$64, R1, R1	// 1 to 64 bytes are left
	B	short

align:	// up to the next multiple of 64
	NEG	R0, R5
	ANDS	$63, R5, R5
	BEQ	blocks
	WORD $0x05a03842 // dup z2.s, w2
	MOVD	ZR, R4
	WORD $0x25251fe0 // whilelo p0.b, xzr, x5
head:
	WORD $0xa4044001 // ld1b {z1.b}, p0/z, [x0, x4]
	WORD $0x04a23021 // eor z1.d, z1.d, z2.d
	WORD $0xe4044001 // st1b {z1.b}, p0, [x0, x4]
	WORD $0x0430e3e4 // incb x4
	WORD $0x25251c80 // whilelo p0.b, x4, x5
	BNE	head
	ADD	R5, R0, R0
	SUB	R5, R1, R1
	LSL	$3, R5, R5
	RORW	R5, R2, R2
	VDUP	R2, V0.S4
	B	blocks
