// Copyright (c) 2011 The Snappy-Go Authors. All rights reserved.
// Copyright (c) 2019 Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func emitRepeat(dst []byte, offset int, length int) int
//
// R0 dst, R1 offset, R2 length, R3 bytes in front of the last code + 2
TEXT ·emitRepeat(SB), NOSPLIT, $0-48
	MOVWU length+32(FP), R2
	MOVD  dst_base+0(FP), R0
	MOVWU offset+24(FP), R1
	MOVD  $2, R3
	CMP   $264, R2
	BHS   long

short:	// 4 to 263 bytes: 2 or 3 bytes, chosen without a branch
	//  4..8:                    (length-4)<<2|1, 0
	//  9..11 and offset < 2048: offset>>8<<5|(length-4)<<2|1, offset
	//  others:                  5<<2|1, 0, length-8
	CMP   $8, R2
	UBFIZ $8, R1, $8, R4
	LSR   $8, R1, R5
	LSR   $11, R1, R6
	BFI   $5, R5, $3, R4
	LSL   $2, R2, R5
	CSEL  HI, R4, ZR, R4
	CCMP  HI, R6, $0, $4		// EQ: up to 8 bytes or offset < 2048
	SUB   $15, R5, R5
	CCMP  EQ, R2, $12, $2		// LO: 2 bytes are enough
	ORR   R5, R4, R4
	MOVD  $0x15, R5
	SUB   $8, R2, R2
	CSET  HS, R6
	CSEL  LO, R4, R5, R4
	ADD   R6, R3, R3
	ADD   R6, R0, R7
	MOVB  R2, 1(R7)		// the third byte, or a second byte that the next store replaces
	MOVD  R3, ret+40(FP)
	MOVH  R4, (R0)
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
	BLO   short
	B     long
