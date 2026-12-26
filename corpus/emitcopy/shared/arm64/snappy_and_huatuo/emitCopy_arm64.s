// Copyright 2016 The Snappy-Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func emitCopy(dst []byte, offset, length int) int
//
// R0 dst, R1 offset, R2 length, R3 bytes in front of the last code + 2
TEXT ·emitCopy(SB), NOSPLIT, $0-48
	MOVWU length+32(FP), R2
	MOVD  dst_base+0(FP), R0
	MOVWU offset+24(FP), R1
	MOVD  $2, R3
	CMP   $64, R2
	BHI   over64
last:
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

over64:	// 64 bytes with each code of 3 bytes as long as 4 are left
	MOVD  $0xfe, R4
	ORR   R1<<8, R4, R4
	CMP   $68, R2
	BLO   last60
loop:
	MOVW  R4, (R0)		// the fourth byte belongs to the next code
	SUB   $64, R2, R2
	ADD   $3, R0, R0
	ADD   $3, R3, R3
	CMP   $68, R2
	BHS   loop
	CMP   $64, R2
	BLS   last
last60:	// 60 of 65 to 67
	EOR   $0x10, R4, R4
	MOVW  R4, (R0)
	SUB   $60, R2, R2
	ADD   $3, R0, R0
	ADD   $3, R3, R3
	B     last
