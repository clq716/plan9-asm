// Copyright 2014 The Go Authors. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd.

#include "textflag.h"

// func memclr(ptr uintptr, n uintptr, fast bool) (fault uintptr, sig int32)
//
// The signal handler sends a fault inside of this function to handleMemclrFault.
// If R5 is not zero, DC ZVA is in progress: everything before R3 has been
// written, R6 is the end of the range, and memclr starts again at R3 with fast
// set to false. Otherwise R5 has to be zero, and everything before
// p-maxRegisterSize (16) has been written if the access to address p faulted.
//
// So the addresses only increase, and one store covers at most 16 bytes. As in
// the original code all stores are aligned, which Device memory requires.
TEXT ·memclr(SB), NOSPLIT|NOFRAME, $0-36
	// Store 0 as the returned signal number. If we run to completion,
	// this is the value the caller will see; if a signal is received,
	// handleMemclrFault will store a different value in this address.
	MOVW	$0, sig+32(FP)
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1
	VEOR	V0.B16, V0.B16, V0.B16
	MOVD	ZR, R5
	CMP	$256, R1
	BHS	long

plain:
	CMP	$16, R1
	BLS	tail
	ANDS	$15, R0, R2
	BNE	head

aligned:
	CMP	$64, R1
	BHS	blocks

last32:	// less than 64 bytes, or only the low six bits of R1 count
	TBZ	$5, R1, last16
	STP	(ZR, ZR), (R0)
	STP	(ZR, ZR), 16(R0)
	ADD	$32, R0, R0

last16:
	TBZ	$4, R1, last
	STP	(ZR, ZR), (R0)
	ADD	$16, R0, R0

last:
	AND	$15, R1, R1

tail:	// at most 16 bytes, possibly none, with one predicated store
	WORD $0x25211fe0 // whilelo p0.b, xzr, x1
	WORD $0xe400e000 // st1b {z0.b}, p0, [x0]
	RET

head:	// up to the next multiple of 16
	MOVD	$16, R3
	SUB	R2, R3, R2
	WORD $0x25221fe0 // whilelo p0.b, xzr, x2
	WORD $0xe400e000 // st1b {z0.b}, p0, [x0]
	ADD	R2, R0, R0
	SUB	R2, R1, R1
	B	aligned

blocks:
	SUB	$64, R1, R1
	PCALIGN	$64

loop:
	STP	(ZR, ZR), (R0)
	STP	(ZR, ZR), 16(R0)
	STP	(ZR, ZR), 32(R0)
	STP	(ZR, ZR), 48(R0)
	ADD	$64, R0, R0
	SUBS	$64, R1, R1
	BHS	loop
	B	last32

long:
	MOVBU	fast+16(FP), R2
	CBZ	R2, lines
	MOVBU	·useZVA(SB), R2
	CBZ	R2, lines
	CMP	$(1<<20), R1
	BHI	lines		// DC ZVA is slower than stores outside of the L2 cache

	ADD	R0, R1, R6
	SUB	$64, R6, R7
	MOVD	R0, R3
	MOVD	$1, R5
	ANDS	$63, R0, ZR
	BEQ	zva
	STP	(ZR, ZR), (R0)
	STP	(ZR, ZR), 16(R0)
	STP	(ZR, ZR), 32(R0)
	STP	(ZR, ZR), 48(R0)
	ADD	$64, R0, R3
	AND	$~63, R3, R3
	PCALIGN	$16

zva:
	DC	ZVA, R3
	ADD	$64, R3, R3
	CMP	R7, R3
	BLS	zva
	MOVD	ZR, R5
	MOVD	R3, R0
	SUBS	R3, R6, R1
	BNE	plain
	RET

	// Write whole cache lines, so that memory that is not in the caches is
	// not read first.
lines:
	NEG	R0, R2
	ANDS	$63, R2, R2
	BEQ	aligned
	ANDS	$15, R2, R3
	BEQ	line16
	WORD $0x25231fe0 // whilelo p0.b, xzr, x3
	WORD $0xe400e000 // st1b {z0.b}, p0, [x0]
	ADD	R3, R0, R0
	SUB	R3, R1, R1

line16:
	TBZ	$4, R2, line32
	STP	(ZR, ZR), (R0)
	ADD	$16, R0, R0
	SUB	$16, R1, R1

line32:
	TBZ	$5, R2, aligned
	STP	(ZR, ZR), (R0)
	STP	(ZR, ZR), 16(R0)
	ADD	$32, R0, R0
	SUB	$32, R1, R1
	B	aligned
