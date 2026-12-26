// Copyright (c) 2011 The Snappy-Go Authors. All rights reserved.
// Copyright (c) 2019 Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func emitLiteral(dst []byte, lit []byte) int
//
// R0 dst, R1 lit, R2 len(lit), R3 len(lit)-1, R6 where the literals go
TEXT ·emitLiteral(SB), NOSPLIT, $0-56
	MOVD lit_len+32(FP), R2
	MOVD dst_base+0(FP), R0
	MOVD lit_base+24(FP), R1
	SUBS $1, R2, R3
	BLO  empty
	WORD $0x25221fe0 // whilelo p0.b, xzr, x2
	CMP  $32, R2
	BHI  over32

	// 1 to 32 bytes: one tag byte and one vector, whatever the length is
	LSL  $2, R3, R4
	ADD  $1, R0, R6
	WORD $0xa400a020 // ld1b { z0.b }, p0/z, [x1]
	ADD  $1, R2, R5
	MOVB R4, (R0)
	MOVD R5, ret+48(FP)
	WORD $0x04bf5024 // rdvl x4, #1
	WORD $0xe400e0c0 // st1b { z0.b }, p0, [x6]
	CMP  R4, R2
	BHI  second
	RET

second:	// only with vectors of 128 bits
	WORD $0x25221c80 // whilelo p0.b, x4, x2
	WORD $0xa401a020 // ld1b { z0.b }, p0/z, [x1, #1, mul vl]
	WORD $0xe401e0c0 // st1b { z0.b }, p0, [x6, #1, mul vl]
	RET

empty:
	MOVD ZR, ret+48(FP)
	RET

over32:
	ADD  R1, R2, R7		// ends of source and destination
	CMP  $60, R3
	BHS  long
	LSL  $2, R3, R4
	ADD  $1, R0, R6
	ADD  $1, R2, R5
	MOVB R4, (R0)
	B    copy33to64

long:	// 61 bytes or more: tag 60<<2 and one length byte, 61<<2 and two, ...
	CMP  $256, R3
	BHS  tag3
	MOVD $0xf0, R4
	MOVB R3, 1(R0)
	MOVB R4, (R0)
	ADD  $2, R0, R6
	ADD  $2, R2, R5
	CMP  $64, R2
	BHI  copy

copy33to64:
	FMOVQ (R1), F0
	FMOVQ 16(R1), F1
	FMOVQ -32(R7), F2
	FMOVQ -16(R7), F3
	ADD  R6, R2, R8
	MOVD R5, ret+48(FP)
	FMOVQ F0, (R6)
	FMOVQ F1, 16(R6)
	FMOVQ F2, -32(R8)
	FMOVQ F3, -16(R8)
	RET

tag3:
	MOVD $0xf4, R4
	LSR  $16, R3, R8
	CBNZ R8, tag4
	MOVH R3, 1(R0)
	MOVB R4, (R0)
	ADD  $3, R0, R6
	ADD  $3, R2, R5

copy:	// more than 64 bytes from R1 to R6
	ADD  R6, R2, R8
	MOVD R5, ret+48(FP)
	SUBS $128, R2, R2
	BLO  tail
	CMP  $2048, R2
	BHS  align

copy128:
	FMOVQ (R1), F0
	FMOVQ 16(R1), F1
	FMOVQ 32(R1), F2
	FMOVQ 48(R1), F3
	FMOVQ 64(R1), F4
	FMOVQ 80(R1), F5
	FMOVQ 96(R1), F6
	FMOVQ 112(R1), F7
	ADD  $128, R1, R1
	FMOVQ F0, (R6)
	FMOVQ F1, 16(R6)
	FMOVQ F2, 32(R6)
	FMOVQ F3, 48(R6)
	FMOVQ F4, 64(R6)
	FMOVQ F5, 80(R6)
	FMOVQ F6, 96(R6)
	FMOVQ F7, 112(R6)
	ADD  $128, R6, R6
	SUBS $128, R2, R2
	BHS  copy128

tail:	// R2 + 128 bytes are left
	CMN  $64, R2
	BLE  last64
	FMOVQ (R1), F0
	FMOVQ 16(R1), F1
	FMOVQ 32(R1), F2
	FMOVQ 48(R1), F3
	FMOVQ F0, (R6)
	FMOVQ F1, 16(R6)
	FMOVQ F2, 32(R6)
	FMOVQ F3, 48(R6)

last64:	// overlaps what is there already
	FMOVQ -64(R7), F0
	FMOVQ -48(R7), F1
	FMOVQ -32(R7), F2
	FMOVQ -16(R7), F3
	FMOVQ F0, -64(R8)
	FMOVQ F1, -48(R8)
	FMOVQ F2, -32(R8)
	FMOVQ F3, -16(R8)
	RET

align:	// long copies are faster when the stores are aligned
	FMOVQ (R1), F0
	NEG  R6, R9
	AND  $15, R9, R9
	FMOVQ F0, (R6)
	ADD  R9, R1, R1
	ADD  R9, R6, R6
	SUB  R9, R2, R2
	B    copy128

tag4:
	MOVD $0xf8, R4
	LSR  $24, R3, R8
	CBNZ R8, tag5
	ORR  R3<<8, R4, R4
	MOVW R4, (R0)
	ADD  $4, R0, R6
	ADD  $4, R2, R5
	B    copy

tag5:
	MOVD $0xfc, R4
	MOVW R3, 1(R0)
	MOVB R4, (R0)
	ADD  $5, R0, R6
	ADD  $5, R2, R5
	B    copy
