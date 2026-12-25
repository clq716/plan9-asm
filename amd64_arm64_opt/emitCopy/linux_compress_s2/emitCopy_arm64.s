// Copyright (c) 2011 The Snappy-Go Authors. All rights reserved.
// Copyright (c) 2019 Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func emitCopy(dst []byte, offset int, length int) int
//
// R0 dst, R1 offset, R2 length, R3 bytes in front of the last code + 2
TEXT ·emitCopy(SB), NOSPLIT, $0-48
	MOVWU length+32(FP), R2
	MOVD  dst_base+0(FP), R0
	MOVWU offset+24(FP), R1
	MOVD  $2, R3
	LSR   $16, R1, R4
	CMP   $64, R2
	BHI   over64
	CBNZ  R4, far

	// 4 to 64 bytes from an offset below 65536: 2 or 3 bytes, chosen without a branch
	//  length < 12 and offset < 2048: offset>>8<<5|(length-4)<<2|1, offset
	//  others:                        (length-1)<<2|2, offset, offset>>8
	LSR   $8, R1, R5
	LSL   $2, R2, R6
	LSR   $11, R1, R7
	UBFIZ $8, R1, $8, R4
	CMP   $12, R2
	SUB   $15, R6, R8
	CCMP  LO, R7, $0, $0		// EQ: 2 bytes are enough
	ORR   R5<<5, R8, R8
	ORR   R4, R8, R8
	SUB   $2, R6, R6
	CSET  NE, R7
	ORR   R1<<8, R6, R6
	ADD   R7, R0, R9
	CSEL  EQ, R8, R6, R6
	ADD   R7, R3, R3
	MOVB  R5, 1(R9)		// the third byte, or a second byte that the next store replaces
	MOVD  R3, ret+40(FP)
	MOVH  R6, (R0)
	RET

far:	// (length-1)<<2|3 and 4 bytes of offset
	LSL   $2, R2, R4
	SUB   $1, R4, R4
	MOVW  R1, 1(R0)
	MOVB  R4, (R0)
	ADD   $3, R3, R3
	MOVD  R3, ret+40(FP)
	RET

over64:
	CBNZ  R4, far64
	CMP   $2048, R1
	BHS   near60
	// 8 bytes with a code of 2 bytes, at least 57 are left for a repeat code with length bytes
	LSR   $8, R1, R4
	MOVB  R1, 1(R0)
	LSL   $5, R4, R4
	ADD   $17, R4, R4
	SUB   $8, R2, R2
	MOVB  R4, (R0)
	ADD   $2, R0, R0
	ADD   $2, R3, R3
	B     repeat3

near60:	// 60 bytes with a code of 3 bytes, at least 5 are left
	MOVD  $0xee, R4
	MOVH  R1, 1(R0)
	SUB   $60, R2, R2
	MOVB  R4, (R0)
	ADD   $3, R0, R0
	ADD   $3, R3, R3
	B     repeat

far64:	// 64 bytes with a code of 5 bytes
	MOVD  $0xff, R4
	MOVW  R1, 1(R0)
	SUBS  $64, R2, R2
	MOVB  R4, (R0)
	ADD   $5, R0, R0
	ADD   $5, R3, R3
	CMP   $4, R2
	BLO   far

repeat:	// the offset is not below 2048 here: 4..8 bytes take 2 bytes
	CMP   $8, R2
	BHI   repeat3
	LSL   $2, R2, R2
	SUB   $15, R2, R2
	MOVH  R2, (R0)
	MOVD  R3, ret+40(FP)
	RET

repeat3:
	CMP   $264, R2
	BHS   long
	MOVD  $0x15, R4
	SUB   $8, R2, R2
	ADD   $1, R3, R3
	MOVH  R4, (R0)
	MOVB  R2, 2(R0)
	MOVD  R3, ret+40(FP)
	RET

long:
	SUB   $260, R2, R2
	LSR   $16, R2, R4
	CBNZ  R4, long3
	MOVD  $0x19, R5
	ORR   R2<<16, R5, R5
	MOVW  R5, (R0)
	ADD   $2, R3, R3
	MOVD  R3, ret+40(FP)
	RET

long3:	// R2 + 260 = length
	SUB   $65280, R2, R2
	MOVD  $(16842751-65536), R4
	CMP   R4, R2
	BHS   longest
	MOVD  $0x1d, R5
	LSR   $16, R2, R4
	ORR   R2<<16, R5, R5
	MOVW  R5, (R0)
	MOVB  R4, 4(R0)
	ADD   $3, R3, R3
	MOVD  R3, ret+40(FP)
	RET

longest:	// one code for 16842751 bytes, at least 4 are left
	MOVD  $0xfffb001d, R5
	MOVD  $0xff, R6
	MOVW  R5, (R0)
	MOVB  R6, 4(R0)
	ADD   $5, R0, R0
	ADD   $5, R3, R3
	MOVD  $(16842751-65540), R4
	SUB   R4, R2, R2
	CMP   $264, R2
	BLO   repeat
	B     long
