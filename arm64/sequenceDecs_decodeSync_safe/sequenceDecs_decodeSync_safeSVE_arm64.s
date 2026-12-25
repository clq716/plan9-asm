// Origin: algorithm and error codes from klauspost/compress, zstd/seqdec_amd64.s (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.
//
// The algorithm and the error codes follow zstd/seqdec_amd64.s of that project.
// The bit handling and the copies were written for arm64, see below.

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
//
// Every copy has its exact length. The first vector of the literals and of the
// match is copied with a predicate, whatever the length is, which leaves one branch
// for each: "that was not all". WORDs are SVE, their text names the registers.

#define tab7     R3  // stream - 7
#define bitsLeft R4
#define ofE      R5  // current table entries
#define mlE      R6
#define llE      R7
#define ofTab    R8
#define mlTab    R9
#define llTab    R10
#define out      R11
#define iter     R12
#define lit      R13
#define base     R14 // start of the output
#define prev0    R15 // after "decoded" the offset of this sequence
#define prev1    R16
#define prev2    R17
#define ones     R19 // -1
#define vl       R20 // bytes per vector, at most 32
#define mid      R22 // careful path: bitsLeft after the offset and match length
#define sums     R23 // sum of the entries, low byte: state bits

// After "decoded"
#define ml       R0
#define tmp      R1
#define ll       R2
#define src      R21
#define tmp2     R22
#define litNext  R24
#define dst      R25 // start of the match in the output
#define outNext  R26

// func sequenceDecs_decodeSync_safeSVE(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int
TEXT ·sequenceDecs_decodeSync_safeSVE(SB), NOSPLIT, $40-32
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
	MOVD  104(R2), R21
	MOVD  112(R2), base
	MOVD  128(R2), R22
	MOVD  136(R2), out
	MOVD  144(R2), lit
	MOVD  200(R2), R24
	LDP   144(R0), (prev0, prev1)
	MOVD  160(R0), prev2
	ADD   lit, R21, R21
	ADD   base, R22, R22
	ADD   base, out, out
	MOVD  R21, litEnd-8(SP)
	MOVD  R22, outEnd-16(SP)
	MOVD  R24, window-24(SP)
	MOVD  $-1, ones
	MOVD  $32, tmp
	WORD $0x25211fe7 // whilelo p7.b, xzr, x1 (tmp); one vector
	WORD $0x25209cf4 // cntp x20, p7, p7.b (vl)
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
	CBZ   prev0, zero

checked:
	MOVD  litEnd-8(SP), tmp
	MOVD  outEnd-16(SP), tmp2
	ADD   ll, lit, litNext
	ADD   ll, out, dst
	ADD   ml, dst, outNext
	LSR   $17, ml, src
	CMP   tmp, litNext
	CCMP  LS, outNext, tmp2, $2
	CCMP  LS, src, $0, $2      // the limit is 0x20002, the slow path has a closer look
	BHI   slow

literals:
	WORD $0x25221fe0 // whilelo p0.b, xzr, x2 (ll)
	WORD $0xa400a1a0 // ld1b {z0.b}, p0/z, [x13] (lit)
	MOVD  window-24(SP), tmp2
	SUB   prev0, dst, src
	WORD $0xe400e160 // st1b {z0.b}, p0, [x11] (out)
	MOVD  litNext, lit
	CMP   vl, ll
	BHI   longLiterals

match:
	SUB   base, dst, tmp
	CMP   tmp, prev0
	CCMP  LS, prev0, tmp2, $2
	BHI   history              // also if the offset is invalid
	WORD $0x25201fe1 // whilelo p1.b, xzr, x0 (ml)

copy:
	WORD $0xa400a6a1 // ld1b {z1.b}, p1/z, [x21] (src)
	MOVD  outNext, out
	WORD $0xe400e721 // st1b {z1.b}, p1, [x25] (dst)
	CMP   vl, ml
	CCMP  LS, ml, prev0, $2
	BHI   longMatch

next:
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
	TBNZ  $63, mid, overread
	MOVD  mid, lastMid-32(SP) // for the last sequence
	MOVD  sums, lastSums-40(SP)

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

longLiterals:
	SUB vl, dst, tmp          // the last vector overlaps the one before
	SUB vl, lit, R24
	SUB ll, lit, R23
longLiteralsLoop:
	ADD vl, R23, R23
	ADD vl, out, out
	CMP tmp, out
	BHS longLiteralsLast
	WORD $0xa400bee0 // ld1b {z0.b}, p7/z, [x23]
	WORD $0xe400fd60 // st1b {z0.b}, p7, [x11] (out)
	B   longLiteralsLoop
longLiteralsLast:
	WORD $0xa400bf00 // ld1b {z0.b}, p7/z, [x24]
	WORD $0xe400fc20 // st1b {z0.b}, p7, [x1] (tmp)
	B   match

longMatch:
	CMP prev0, vl
	BHI pattern
	SUB vl, out, tmp
	SUB vl, src, R24
	ADD ml, R24, R24
longMatchLoop:
	ADD vl, src, src
	ADD vl, dst, dst
	CMP tmp, dst
	BHS longMatchLast
	WORD $0xa400bea1 // ld1b {z1.b}, p7/z, [x21] (src)
	WORD $0xe400ff21 // st1b {z1.b}, p7, [x25] (dst)
	B   longMatchLoop
longMatchLast:
	WORD $0xa400bf01 // ld1b {z1.b}, p7/z, [x24]
	WORD $0xe400fc21 // st1b {z1.b}, p7, [x1] (tmp)
	B   next

	// The offset is shorter than the match and than a vector: z1 begins with the
	// repeated bytes. Fill the vector with them and advance by a multiple of the
	// offset.
pattern:
	MOVD $modTable<>-32(SB), tmp
	ADD  prev0<<5, tmp, tmp
	WORD $0xa400bc22 // ld1b {z2.b}, p7/z, [x1] (tmp)
	UDIV prev0, vl, tmp
	MUL  prev0, tmp, tmp
	WORD $0x05223021 // tbl z1.b, {z1.b}, z2.b
patternLoop:
	WORD $0x25201fe1 // whilelo p1.b, xzr, x0 (ml)
	WORD $0xe400e721 // st1b {z1.b}, p1, [x25] (dst)
	ADD  tmp, dst, dst
	SUBS tmp, ml, ml
	BHI  patternLoop
	B    next

	// The match starts in the history, tmp bytes before its end.
history:
	MOVD ctx+16(FP), src
	MOVD 184(src), R24
	MOVD 176(src), src
	ADD  R24, src, src        // end of the history
	ADD  R24, tmp, R24
	CMP  R24, prev0
	CCMP LS, prev0, tmp2, $2
	BHI  tooFar
	SUB  tmp, prev0, tmp
	SUB  tmp, src, src
	WORD $0x25201fe1 // whilelo p1.b, xzr, x0 (ml)
	CMP  tmp, ml
	BLS  copy                 // all of it: ml <= tmp < offset
	SUB  tmp, ml, ml
historyLoop:
	WORD $0x25211fe1 // whilelo p1.b, xzr, x1 (tmp)
	WORD $0xa400a6a1 // ld1b {z1.b}, p1/z, [x21] (src)
	WORD $0xe400e721 // st1b {z1.b}, p1, [x25] (dst)
	ADD  vl, src, src
	ADD  vl, dst, dst
	SUBS vl, tmp, tmp
	BHI  historyLoop
	ADD  tmp, dst, dst
	MOVD base, src
	WORD $0x25201fe1 // whilelo p1.b, xzr, x0 (ml)
	B    copy

zero:
	// A previous offset that is selected by index 1 to 3 and gives 0 becomes 1.
	// Any other offset of 0 is only allowed without a match.
	CMP  $1, R1
	CCMP LS, R21, $0, $4
	BEQ  keep
	MOVD $1, prev0
	B    checked
keep:
	CBZ  ml, checked

	// The first of the errors 4, 2, 1 and 5 that applies, or none.
slow:
	MOVD ctx+16(FP), R23
	ADD  ll, lit, litNext
	ADD  ll, out, dst
	ADD  ml, dst, outNext
	MOVD litEnd-8(SP), tmp
	CMP  tmp, litNext
	BHI  tooManyLiterals
	SUB  $0x20000, ml, tmp
	CMP  $2, tmp
	BGT  tooLong
	CBNZ prev0, space
	CBNZ ml, noOffset
space:
	MOVD outEnd-16(SP), tmp
	CMP  tmp, outNext
	BLS  literals

	SUB  base, out, R21       // not enough space, the literals are not copied
	MOVD ll, 208(R23)
	MOVD ml, 216(R23)
	MOVD $5, R0
	B    finish
tooFar:
	MOVD ctx+16(FP), R23
	SUB  base, dst, R21       // the literals are copied
	MOVD lit, litNext
	MOVD prev0, 224(R23)
	MOVD $3, R0
	B    finish
tooManyLiterals:
	MOVD ll, 208(R23)
	MOVD $4, R0
	B    failed
tooLong:
	MOVD ml, 216(R23)
	MOVD $2, R0
	B    failed
noOffset:
	MOVD ml, 216(R23)
	MOVD $1, R0
	B    failed
overread:
	MOVD ctx+16(FP), R23
	MOVD lit, litNext
	MOVD out, outNext
	MOVD $6, R0
failed:
	MOVD 136(R23), R21        // ctx.outPosition is not updated
	B    finish

last:
	BEQ careful

	// Give back the bits of the unused states. The reader fields are those of the
	// original, which refills to the next byte boundary before the literal length.
	MOVD lastMid-32(SP), R0
	MOVD lastSums-40(SP), R23
	ADD  sums.UXTB, bitsLeft, bitsLeft
	ADD  $7, R0, R0
	LSR  $3, R0, R0
	SUBS $8, R0, R0
	CSEL MI, ZR, R0, R0       // cursor
	ADD  $7, tab7, tab7
	MOVD (tab7)(R0), R2
	MOVD br+8(FP), R1
	LSL  $3, R0, R21
	ADD  $64, R21, R21
	SUB  bitsLeft, R21, R21
	STP  (R2, R0), 24(R1)
	MOVB R21, 40(R1)
	MOVD ctx+16(FP), R23
	MOVD 144(R23), R1
	SUB  base, out, R21
	MOVD lit, litNext
	SUB  R1, lit, R1
	MOVD R1, 168(R23)
	MOVD ZR, R0

	// R0 result, R21 output position, litNext and outNext include the sequence
	// that was rejected.
finish:
	MOVD R0, ret+24(FP)
	MOVD s+0(FP), R1
	MOVD 136(R23), R2
	MOVD litEnd-8(SP), R22
	MOVD 256(R1), R25
	SUB  base, outNext, outNext
	SUB  R2, outNext, outNext
	SUB  litNext, R22, R22
	ADD  outNext, R25, R25
	MOVD iter, 96(R23)
	MOVD R22, 104(R23)
	MOVD R21, 136(R23)
	MOVD R25, 256(R1)
	STP  (prev0, prev1), 144(R1)
	MOVD prev2, 160(R1)
	RET

// Row m, for the offsets 1 to 31, holds the numbers i mod m.
DATA modTable<>+0(SB)/8, $0x0000000000000000
DATA modTable<>+8(SB)/8, $0x0000000000000000
DATA modTable<>+16(SB)/8, $0x0000000000000000
DATA modTable<>+24(SB)/8, $0x0000000000000000
DATA modTable<>+32(SB)/8, $0x0100010001000100
DATA modTable<>+40(SB)/8, $0x0100010001000100
DATA modTable<>+48(SB)/8, $0x0100010001000100
DATA modTable<>+56(SB)/8, $0x0100010001000100
DATA modTable<>+64(SB)/8, $0x0100020100020100
DATA modTable<>+72(SB)/8, $0x0002010002010002
DATA modTable<>+80(SB)/8, $0x0201000201000201
DATA modTable<>+88(SB)/8, $0x0100020100020100
DATA modTable<>+96(SB)/8, $0x0302010003020100
DATA modTable<>+104(SB)/8, $0x0302010003020100
DATA modTable<>+112(SB)/8, $0x0302010003020100
DATA modTable<>+120(SB)/8, $0x0302010003020100
DATA modTable<>+128(SB)/8, $0x0201000403020100
DATA modTable<>+136(SB)/8, $0x0004030201000403
DATA modTable<>+144(SB)/8, $0x0302010004030201
DATA modTable<>+152(SB)/8, $0x0100040302010004
DATA modTable<>+160(SB)/8, $0x0100050403020100
DATA modTable<>+168(SB)/8, $0x0302010005040302
DATA modTable<>+176(SB)/8, $0x0504030201000504
DATA modTable<>+184(SB)/8, $0x0100050403020100
DATA modTable<>+192(SB)/8, $0x0006050403020100
DATA modTable<>+200(SB)/8, $0x0100060504030201
DATA modTable<>+208(SB)/8, $0x0201000605040302
DATA modTable<>+216(SB)/8, $0x0302010006050403
DATA modTable<>+224(SB)/8, $0x0706050403020100
DATA modTable<>+232(SB)/8, $0x0706050403020100
DATA modTable<>+240(SB)/8, $0x0706050403020100
DATA modTable<>+248(SB)/8, $0x0706050403020100
DATA modTable<>+256(SB)/8, $0x0706050403020100
DATA modTable<>+264(SB)/8, $0x0605040302010008
DATA modTable<>+272(SB)/8, $0x0504030201000807
DATA modTable<>+280(SB)/8, $0x0403020100080706
DATA modTable<>+288(SB)/8, $0x0706050403020100
DATA modTable<>+296(SB)/8, $0x0504030201000908
DATA modTable<>+304(SB)/8, $0x0302010009080706
DATA modTable<>+312(SB)/8, $0x0100090807060504
DATA modTable<>+320(SB)/8, $0x0706050403020100
DATA modTable<>+328(SB)/8, $0x04030201000a0908
DATA modTable<>+336(SB)/8, $0x01000a0908070605
DATA modTable<>+344(SB)/8, $0x0908070605040302
DATA modTable<>+352(SB)/8, $0x0706050403020100
DATA modTable<>+360(SB)/8, $0x030201000b0a0908
DATA modTable<>+368(SB)/8, $0x0b0a090807060504
DATA modTable<>+376(SB)/8, $0x0706050403020100
DATA modTable<>+384(SB)/8, $0x0706050403020100
DATA modTable<>+392(SB)/8, $0x0201000c0b0a0908
DATA modTable<>+400(SB)/8, $0x0a09080706050403
DATA modTable<>+408(SB)/8, $0x0504030201000c0b
DATA modTable<>+416(SB)/8, $0x0706050403020100
DATA modTable<>+424(SB)/8, $0x01000d0c0b0a0908
DATA modTable<>+432(SB)/8, $0x0908070605040302
DATA modTable<>+440(SB)/8, $0x030201000d0c0b0a
DATA modTable<>+448(SB)/8, $0x0706050403020100
DATA modTable<>+456(SB)/8, $0x000e0d0c0b0a0908
DATA modTable<>+464(SB)/8, $0x0807060504030201
DATA modTable<>+472(SB)/8, $0x01000e0d0c0b0a09
DATA modTable<>+480(SB)/8, $0x0706050403020100
DATA modTable<>+488(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+496(SB)/8, $0x0706050403020100
DATA modTable<>+504(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+512(SB)/8, $0x0706050403020100
DATA modTable<>+520(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+528(SB)/8, $0x0605040302010010
DATA modTable<>+536(SB)/8, $0x0e0d0c0b0a090807
DATA modTable<>+544(SB)/8, $0x0706050403020100
DATA modTable<>+552(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+560(SB)/8, $0x0504030201001110
DATA modTable<>+568(SB)/8, $0x0d0c0b0a09080706
DATA modTable<>+576(SB)/8, $0x0706050403020100
DATA modTable<>+584(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+592(SB)/8, $0x0403020100121110
DATA modTable<>+600(SB)/8, $0x0c0b0a0908070605
DATA modTable<>+608(SB)/8, $0x0706050403020100
DATA modTable<>+616(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+624(SB)/8, $0x0302010013121110
DATA modTable<>+632(SB)/8, $0x0b0a090807060504
DATA modTable<>+640(SB)/8, $0x0706050403020100
DATA modTable<>+648(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+656(SB)/8, $0x0201001413121110
DATA modTable<>+664(SB)/8, $0x0a09080706050403
DATA modTable<>+672(SB)/8, $0x0706050403020100
DATA modTable<>+680(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+688(SB)/8, $0x0100151413121110
DATA modTable<>+696(SB)/8, $0x0908070605040302
DATA modTable<>+704(SB)/8, $0x0706050403020100
DATA modTable<>+712(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+720(SB)/8, $0x0016151413121110
DATA modTable<>+728(SB)/8, $0x0807060504030201
DATA modTable<>+736(SB)/8, $0x0706050403020100
DATA modTable<>+744(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+752(SB)/8, $0x1716151413121110
DATA modTable<>+760(SB)/8, $0x0706050403020100
DATA modTable<>+768(SB)/8, $0x0706050403020100
DATA modTable<>+776(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+784(SB)/8, $0x1716151413121110
DATA modTable<>+792(SB)/8, $0x0605040302010018
DATA modTable<>+800(SB)/8, $0x0706050403020100
DATA modTable<>+808(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+816(SB)/8, $0x1716151413121110
DATA modTable<>+824(SB)/8, $0x0504030201001918
DATA modTable<>+832(SB)/8, $0x0706050403020100
DATA modTable<>+840(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+848(SB)/8, $0x1716151413121110
DATA modTable<>+856(SB)/8, $0x04030201001a1918
DATA modTable<>+864(SB)/8, $0x0706050403020100
DATA modTable<>+872(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+880(SB)/8, $0x1716151413121110
DATA modTable<>+888(SB)/8, $0x030201001b1a1918
DATA modTable<>+896(SB)/8, $0x0706050403020100
DATA modTable<>+904(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+912(SB)/8, $0x1716151413121110
DATA modTable<>+920(SB)/8, $0x0201001c1b1a1918
DATA modTable<>+928(SB)/8, $0x0706050403020100
DATA modTable<>+936(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+944(SB)/8, $0x1716151413121110
DATA modTable<>+952(SB)/8, $0x01001d1c1b1a1918
DATA modTable<>+960(SB)/8, $0x0706050403020100
DATA modTable<>+968(SB)/8, $0x0f0e0d0c0b0a0908
DATA modTable<>+976(SB)/8, $0x1716151413121110
DATA modTable<>+984(SB)/8, $0x001e1d1c1b1a1918
GLOBL modTable<>(SB), RODATA|NOPTR, $992
