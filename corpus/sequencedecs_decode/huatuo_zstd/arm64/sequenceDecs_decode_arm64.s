// Origin: algorithm and error codes from klauspost/compress, zstd/seqdec_amd64.s (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.
//
// The algorithm and the error codes follow zstd/seqdec_amd64.s of that project.
// The bit handling was redesigned for arm64, see below.

//go:build arm64

#include "textflag.h"

// The reader is one number, bitsLeft = 8*cursor + 64 - bitsRead: the unread bits
// are the low bitsLeft bits of the stream taken as one little endian integer. A
// window is 8 bytes loaded so that its last byte holds bit number bitsLeft; then at
// least 56 of its bits are unread. In reading order a sequence consists of
//
//	offset, match length, literal length (extra bits), next ll, ml, of state
//
// The fast path takes all of them from one window that is loaded before the table
// entries are known. If they need more than 56 bits, near the start of the stream
// and for the last sequence, the careful path uses a second window that starts with
// the literal length, as the original always does.
//
// Table entry: bits 0-7 state bits, 8-15 extra bits, 16-31 next state, 32-63 baseline.
// Fields are extracted by rotating them down and clearing the rest with ones<<bits.
// Variable shifts use the low 6 bits of the register, so the sums need no masking.

#define tab7     R3  // stream - 7
#define bitsLeft R4
#define ofE      R5  // current table entries
#define mlE      R6
#define llE      R7
#define ofTab    R8
#define mlTab    R9
#define llTab    R10
#define seqs     R11
#define iter     R12
#define litLeft  R13
#define mlSum    R14
#define prev0    R15
#define prev1    R16
#define prev2    R17
#define ones     R19 // -1
#define maxML    R20
#define mid      R22 // careful path: bitsLeft after the offset and match length
#define sums     R23 // sum of the entries, low byte: state bits

// func sequenceDecs_decode(s *sequenceDecs, br *bitReader, ctx *decodeAsmContext) int
TEXT ·sequenceDecs_decode(SB), NOSPLIT, $0-32
	MOVD  br+8(FP), R1
	MOVD  ctx+16(FP), R2
	MOVD  s+0(FP), R0
	MOVD  (R1), tab7
	MOVD  32(R1), R21
	MOVBU 40(R1), R22
	ADD   $24, R1, R23
	CMP   $0, R21
	CSEL  EQ, R23, tab7, tab7 // cursor 0: read br.value, the stream may be shorter than 8 bytes
	SUB   $7, tab7, tab7
	LSL   $3, R21, R21
	ADD   $64, R21, R21
	SUB   R22, R21, bitsLeft
	MOVD  (R2), llTab
	MOVD  24(R2), mlTab
	MOVD  48(R2), ofTab
	MOVD  72(R2), llE
	LDP   80(R2), (mlE, ofE)
	MOVD  96(R2), iter
	MOVD  104(R2), seqs
	MOVD  128(R2), litLeft
	LDP   144(R0), (prev0, prev1)
	MOVD  160(R0), prev2
	MOVD  $-1, ones
	MOVD  $0x20002, maxML
	MOVD  ZR, mlSum
	CBZ   iter, careful
	CMP   $56, bitsLeft
	BLT   careful

	PCALIGN $64
fast:
	LSR   $3, bitsLeft, R0
	ORR   $-8, bitsLeft, R1   // (bitsLeft&7) - 8: brings the first unread bit to bit 63
	MOVD  (tab7)(R0), R24
	ADD   mlE, ofE, R21
	ADD   llE, R21, sums
	ADD   sums>>8, sums, R2   // low byte: all bits of the sequence
	SUB   R2, R1, R1
	AND   $0xff, R2, R2
	CMP   $56, R2
	BHI   careful
	SUB   R2, bitsLeft, bitsLeft
	ADD   ofE, R1, R0
	ROR   R1, R24, R25
	ROR   R0, R24, R24

	// Next ml, of and ll state.
	LSL   mlE, ones, R26
	BIC   R26, R24, R24
	UBFX  $16, mlE, $16, R26
	ADD   R26, R24, R24
	LSL   ofE, ones, R26
	BIC   R26, R25, R26
	UBFX  $16, ofE, $16, R22
	ADD   R22, R26, R26
	LSR   R21, R25, R21
	LSL   llE, ones, R22
	BIC   R22, R21, R21
	ADDW  llE>>16, R21, R21

	// Literal length in R2.
	ROR   sums, R25, R25
	UBFX  $8, llE, $8, R22
	LSL   R22, ones, R2
	BIC   R2, R25, R2
	ADD   llE>>32, R2, R2
	MOVD  (llTab)(R21<<3), llE

	// Match length in R0.
	ROR   R22, R25, R25
	UBFX  $8, mlE, $8, R22
	LSL   R22, ones, R0
	BIC   R0, R25, R0
	ADD   mlE>>32, R0, R0
	MOVD  (mlTab)(R24<<3), mlE

	// Offset in R24, its number of extra bits in R1.
	ROR   R22, R25, R25
	UBFX  $8, ofE, $8, R1
	LSL   R1, ones, R21
	BIC   R21, R25, R24
	ADD   ofE>>32, R24, R24
	MOVD  (ofTab)(R26<<3), ofE

decoded:
	// With more than one extra bit the offset is new. Otherwise it is an index into
	// the previous offsets, plus one if there are no literals:
	//	0: prev0, order unchanged       2: prev2, moved to the front
	//	1: prev1, swapped with prev0    3: prev0-1, pushed like a new one
	CMP   $0, R2
	CINC  EQ, R24, R21
	SUB   $1, prev0, R25
	CMP   $2, R21
	CSEL  EQ, prev2, R25, R25
	CMP   $1, R1
	CSEL  HI, R24, R25, R25
	CCMP  LS, R21, $1, $2     // compare the index with 1, "higher" for a new offset
	CSEL  EQ, prev1, R25, R25
	CSEL  LO, prev0, R25, R25
	CSEL  HI, prev1, prev2, prev2
	CSEL  LO, prev1, prev0, prev1
	MOVD  R25, prev0
	STP.P (R2, R0), 24(seqs)
	MOVD  R25, -8(seqs)
	CBZ   R25, zero

checked:
	ADD   R0, mlSum, mlSum
	SUBS  R2, litLeft, litLeft
	CCMP  PL, R0, maxML, $2   // "higher" also if literals are missing
	BHI   bad
	SUBS  $1, iter, iter
	BLE   last
	CMP   $56, bitsLeft       // the window must not begin before the stream
	BGE   fast

careful:
	// Window 1 holds the offset and match length bits. Its byte index is clamped to
	// the start of the stream. Rotations instead of shifts keep the result of an
	// overread identical to the BMI2 version.
	TBNZ  $63, bitsLeft, overread
	MOVD  $7, R2
	LSR   $3, bitsLeft, R0
	CMP   $7, R0
	CSEL  LT, R2, R0, R0
	MOVD  (tab7)(R0), R24
	ADD   mlE, ofE, R21
	ADD   llE, R21, sums
	UBFX  $8, R21, $8, mid
	SUB   mid, bitsLeft, mid
	SUB   R0<<3, mid, R0
	SUB   $8, R0, R0
	ROR   R0, R24, R24
	UBFX  $8, mlE, $8, R1
	LSL   R1, ones, R0
	BIC   R0, R24, R0
	ADD   mlE>>32, R0, R0     // match length
	ROR   R1, R24, R24
	UBFX  $8, ofE, $8, R1
	LSL   R1, ones, R25
	BIC   R25, R24, R24
	ADD   ofE>>32, R24, R24   // offset
	TBNZ  $63, mid, overread_store

	// Window 2 holds the literal length and state bits. After the last sequence the
	// new states are loaded but not used.
	ASR   $3, mid, R26
	CMP   $7, R26
	CSEL  LT, R2, R26, R26
	MOVD  (tab7)(R26), R25
	UBFX  $8, llE, $8, R2
	SUB   R2, mid, bitsLeft
	SUB   sums.UXTB, bitsLeft, bitsLeft
	SUB   R26<<3, bitsLeft, R26
	SUB   $8, R26, R26
	ROR   R26, R25, R25
	LSL   R2, ones, R26
	ROR   sums, R25, R2
	BIC   R26, R2, R2
	ADD   llE>>32, R2, R2     // literal length
	LSR   R21, R25, R21
	LSL   llE, ones, R26
	BIC   R26, R21, R21
	ADDW  llE>>16, R21, R21
	MOVD  (llTab)(R21<<3), llE
	LSR   ofE, R25, R21
	LSL   mlE, ones, R26
	BIC   R26, R21, R21
	ADDW  mlE>>16, R21, R21
	MOVD  (mlTab)(R21<<3), mlE
	LSL   ofE, ones, R26
	BIC   R26, R25, R25
	ADDW  ofE>>16, R25, R25
	MOVD  (ofTab)(R25<<3), ofE
	B     decoded

zero:
	// A previous offset that is selected by index 1 to 3 and gives 0 becomes 1.
	// Any other offset of 0 is only allowed without a match.
	CMP   $1, R1
	CCMP  LS, R21, $0, $4
	BEQ   keep
	MOVD  $1, prev0
	MOVD  prev0, -8(seqs)
	B     checked
keep:
	CBZ   R0, checked
	ADD   R0, mlSum, mlSum
	SUBS  R2, litLeft, litLeft
bad:
	CMP   maxML, R0
	MOVD  $1, R0              // match length without offset
	CINC  HI, R0, R0          // 2: match length too big
	MOVD  $4, R1
	CMP   $0, litLeft
	CSEL  LT, R1, R0, R0      // 4: not enough literals
	B     finish

overread_store:
	STP   (R0, R24), 8(seqs)
overread:
	MOVD  $6, R0
	B     finish

last:
	BEQ   careful

	// Give back the bits of the unused states. The reader fields are those of the
	// original, which refills to the next byte boundary before the literal length.
	ADD   sums.UXTB, bitsLeft, bitsLeft
	ADD   $7, mid, R0
	LSR   $3, R0, R0
	SUBS  $8, R0, R0
	CSEL  MI, ZR, R0, R0      // cursor
	ADD   $7, tab7, tab7
	MOVD  (tab7)(R0), R2
	MOVD  br+8(FP), R1
	LSL   $3, R0, R21
	ADD   $64, R21, R21
	SUB   bitsLeft, R21, R21
	STP   (R2, R0), 24(R1)
	MOVB  R21, 40(R1)
	MOVD  s+0(FP), R0
	STP   (prev0, prev1), 144(R0)
	MOVD  prev2, 160(R0)
	MOVD  ZR, R0

finish:
	MOVD  R0, ret+24(FP)
	MOVD  ctx+16(FP), R2
	MOVD  s+0(FP), R0
	MOVD  128(R2), R21
	MOVD  256(R0), R22
	SUB   litLeft, R21, R21   // sum of the literal lengths
	ADD   mlSum, R21, R21
	ADD   R21, R22, R22
	MOVD  iter, 96(R2)
	MOVD  litLeft, 128(R2)
	MOVD  R22, 256(R0)
	RET
