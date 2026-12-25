// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func xorBytes(dst, a, b *byte, n int)
//
// Blocks of 64 bytes as in the original version, then the rest, which is at most
// 64 bytes, with one or two SVE vectors. Their predicate takes the place of a
// branch for every bit of the length. dst may be equal to a or b: every byte is
// written once, after it has been read.
//
// R0 dst, R1 a, R2 b, R3 n, R4 size of an SVE vector and position
TEXT ·xorBytes(SB), NOSPLIT|NOFRAME, $0-32
	MOVD	dst+0(FP), R0
	MOVD	a+8(FP), R1
	MOVD	b+16(FP), R2
	MOVD	n+24(FP), R3
	CMP	$64, R3
	BHI	long

short:	// at most 64 bytes
	WORD $0x04bf5024 // rdvl x4, #1
	WORD $0x25231fe0 // whilelo p0.b, xzr, x3
	WORD $0xa400a020 // ld1b {z0.b}, p0/z, [x1]
	WORD $0xa400a041 // ld1b {z1.b}, p0/z, [x2]
	WORD $0x04a13000 // eor z0.d, z0.d, z1.d
	WORD $0xe400e000 // st1b {z0.b}, p0, [x0]
	CMP	R4, R3
	BLS	done

more:
	WORD $0x25231c80 // whilelo p0.b, x4, x3
	WORD $0xa4044020 // ld1b {z0.b}, p0/z, [x1, x4]
	WORD $0xa4044041 // ld1b {z1.b}, p0/z, [x2, x4]
	WORD $0x04a13000 // eor z0.d, z0.d, z1.d
	WORD $0xe4044000 // st1b {z0.b}, p0, [x0, x4]
	WORD $0x0430e3e4 // incb x4
	CMP	R3, R4
	BLO	more

done:
	RET

long:
	SUB	$64, R3, R3
	PCALIGN	$32

loop:
	VLD1.P	32(R1), [V16.B16, V17.B16]
	VLD1.P	32(R2), [V20.B16, V21.B16]
	VLD1.P	32(R1), [V18.B16, V19.B16]
	VLD1.P	32(R2), [V22.B16, V23.B16]
	VEOR	V16.B16, V20.B16, V16.B16
	VEOR	V17.B16, V21.B16, V17.B16
	VEOR	V18.B16, V22.B16, V18.B16
	VEOR	V19.B16, V23.B16, V19.B16
	VST1.P	[V16.B16, V17.B16, V18.B16, V19.B16], 64(R0)
	SUBS	$64, R3, R3
	BHI	loop
	ADD	$64, R3, R3	// 1 to 64 bytes are left
	B	short
