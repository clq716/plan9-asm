// Copyright 2014 The Go Authors. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd.

#include "textflag.h"

// func memcpy(dst, src uintptr, n uintptr) (fault uintptr, sig int32)
//
// The signal handler sends a fault inside of this function to handleMemcpyFault,
// and the callers rely on this: if the access to address p faulted, everything
// before p-maxRegisterSize (16) has been copied. So no load goes beyond the 16
// bytes that the next store writes, and the addresses only increase. As in the
// original code no access is split across 8-byte words if both addresses are
// multiples of 8, which matters for Device memory.
//
// The frame has to stay the same as that of handleMemcpyFault.
TEXT ·memcpy(SB), NOSPLIT, $-8-36
	// Store 0 as the returned signal number. If we run to completion,
	// this is the value the caller will see; if a signal is received,
	// handleMemcpyFault will store a different value in this address.
	MOVW	$0, sig+32(FP)
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	n+16(FP), R2
	CMP	$16, R2
	BHI	over16

tail:	// at most 16 bytes with one predicated load and store
	WORD $0x25221fe0 // whilelo p0.b, xzr, x2
	WORD $0xa400a020 // ld1b {z0.b}, p0/z, [x1]
	WORD $0xe400e000 // st1b {z0.b}, p0, [x0]
	RET

over16:
	CMP	$1024, R2
	BLO	aligned
	ANDS	$15, R0, R3
	BEQ	aligned

	// A long copy: continue at the next multiple of 16 in dst.
	LDP	(R1), (R4, R5)
	STP	(R4, R5), (R0)
	SUB	R3, R1, R1
	SUB	R3, R0, R0
	ADD	R3, R2, R2
	ADD	$16, R1, R1
	ADD	$16, R0, R0
	SUB	$16, R2, R2

aligned:
	SUBS	$64, R2, R2
	BLO	last32
	PCALIGN	$64

loop:
	LDP	(R1), (R4, R5)
	STP	(R4, R5), (R0)
	LDP	16(R1), (R4, R5)
	STP	(R4, R5), 16(R0)
	LDP	32(R1), (R4, R5)
	STP	(R4, R5), 32(R0)
	LDP	48(R1), (R4, R5)
	STP	(R4, R5), 48(R0)
	ADD	$64, R1, R1
	ADD	$64, R0, R0
	SUBS	$64, R2, R2
	BHS	loop

last32:	// the low six bits of R2 still are the rest
	TBZ	$5, R2, last16
	LDP	(R1), (R4, R5)
	STP	(R4, R5), (R0)
	LDP	16(R1), (R4, R5)
	STP	(R4, R5), 16(R0)
	ADD	$32, R1, R1
	ADD	$32, R0, R0

last16:
	TBZ	$4, R2, last
	LDP	(R1), (R4, R5)
	STP	(R4, R5), (R0)
	ADD	$16, R1, R1
	ADD	$16, R0, R0

last:
	ANDS	$15, R2, R2
	BNE	tail
	RET
