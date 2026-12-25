// Origin: algorithm and error codes from klauspost/compress, zstd/seqdec_amd64.s (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.
//
// The contract follows zstd/seqdec_amd64.s of that project; the copies were
// written for this port.

//go:build arm64

#include "textflag.h"

// Every copy has its exact length. The first vector of the literals and of the
// match is copied with a predicate, whatever the length is, which leaves one branch
// for each: "that was not all". WORDs are SVE, their text names the registers.

#define seqs    R0
#define count   R1
#define base    R2  // start of the output
#define out     R3
#define lit     R4
#define window  R5
#define histLen R6
#define histEnd R7
#define vl      R8  // bytes per vector, at most 32
#define ll      R9
#define ml      R10
#define mo      R11
#define dst     R12 // start of the match in the output
#define src     R13
#define pos     R14 // dst - base
#define tmp     R15
#define last    R16
#define lastSrc R17

// func sequenceDecs_executeSimple_safeSVE(ctx *executeAsmContext) bool
TEXT ·sequenceDecs_executeSimple_safeSVE(SB), NOSPLIT, $0-9
	MOVD ctx+0(FP), R19
	MOVD 8(R19), count
	CBZ  count, empty
	MOVD (R19), seqs
	MOVD 24(R19), tmp
	MOVD 32(R19), base
	MOVD 56(R19), histEnd
	MOVD 64(R19), histLen
	MOVD 80(R19), lit
	MOVD 104(R19), out
	MOVD 120(R19), window
	SUB  tmp, count, count
	ADD  tmp<<1, tmp, tmp
	ADD  tmp<<3, seqs, seqs
	ADD  histLen, histEnd, histEnd
	ADD  base, out, out
	MOVD $32, tmp
	WORD $0x252f1fe7 // whilelo p7.b, xzr, x15 (tmp); one vector
	WORD $0x25209ce8 // cntp x8, p7, p7.b (vl)

	PCALIGN $64
loop:
	LDP.P 24(seqs), (ll, ml)
	MOVD  -8(seqs), mo
	WORD $0x25291fe0 // whilelo p0.b, xzr, x9 (ll)
	WORD $0xa400a080 // ld1b {z0.b}, p0/z, [x4] (lit)
	ADD   ll, lit, lit
	ADD   ll, out, dst
	WORD $0xe400e060 // st1b {z0.b}, p0, [x3] (out)
	CMP   vl, ll
	BHI   longLiterals

match:
	SUB  base, dst, pos
	SUB  mo, dst, src
	CMP  pos, mo
	CCMP LS, mo, window, $2
	BHI  history               // also if the offset is invalid
	WORD $0x252a1fe1 // whilelo p1.b, xzr, x10 (ml)

copy:
	WORD $0xa400a5a1 // ld1b {z1.b}, p1/z, [x13] (src)
	ADD  ml, dst, out
	WORD $0xe400e581 // st1b {z1.b}, p1, [x12] (dst)
	CMP  vl, ml
	CCMP LS, ml, mo, $2
	BHI  longMatch

next:
	SUBS $1, count, count
	BNE  loop

	MOVD $1, tmp
finish:
	MOVB tmp, ret+8(FP)
	MOVD 8(R19), tmp
	MOVD 80(R19), R20
	SUB  count, tmp, tmp
	SUB  base, out, out
	SUB  R20, lit, lit
	MOVD tmp, 24(R19)
	STP  (out, lit), 104(R19)
	RET

empty:
	MOVD $1, tmp
	MOVB tmp, ret+8(FP)
	RET

longLiterals:
	SUB vl, dst, last          // the last vector overlaps the one before
	SUB vl, lit, lastSrc
	SUB ll, lit, src
longLiteralsLoop:
	ADD vl, src, src
	ADD vl, out, out
	CMP last, out
	BHS longLiteralsLast
	WORD $0xa400bda0 // ld1b {z0.b}, p7/z, [x13] (src)
	WORD $0xe400fc60 // st1b {z0.b}, p7, [x3] (out)
	B   longLiteralsLoop
longLiteralsLast:
	WORD $0xa400be20 // ld1b {z0.b}, p7/z, [x17] (lastSrc)
	WORD $0xe400fe00 // st1b {z0.b}, p7, [x16] (last)
	B   match

longMatch:
	CMP mo, vl
	BHI pattern
	SUB vl, out, last
	SUB vl, src, lastSrc
	ADD ml, lastSrc, lastSrc
longMatchLoop:
	ADD vl, src, src
	ADD vl, dst, dst
	CMP last, dst
	BHS longMatchLast
	WORD $0xa400bda1 // ld1b {z1.b}, p7/z, [x13] (src)
	WORD $0xe400fd81 // st1b {z1.b}, p7, [x12] (dst)
	B   longMatchLoop
longMatchLast:
	WORD $0xa400be21 // ld1b {z1.b}, p7/z, [x17] (lastSrc)
	WORD $0xe400fe01 // st1b {z1.b}, p7, [x16] (last)
	B   next

	// The offset is shorter than the match and than a vector: z1 begins with the
	// repeated bytes. Fill the vector with them and advance by a multiple of the
	// offset. An offset of 0 changes nothing.
pattern:
	CBZ  mo, next
	MOVD $modTable<>-32(SB), tmp
	ADD  mo<<5, tmp, tmp
	WORD $0xa400bde2 // ld1b {z2.b}, p7/z, [x15] (tmp)
	UDIV mo, vl, last
	MUL  mo, last, last
	WORD $0x05223021 // tbl z1.b, {z1.b}, z2.b
patternLoop:
	WORD $0x252a1fe1 // whilelo p1.b, xzr, x10 (ml)
	WORD $0xe400e581 // st1b {z1.b}, p1, [x12] (dst)
	ADD  last, dst, dst
	SUBS last, ml, ml
	BHI  patternLoop
	B    next

	// The match starts in the history, tmp bytes before its end.
history:
	ADD  histLen, pos, tmp
	CMP  tmp, mo
	CCMP LS, mo, window, $2
	BHI  tooFar
	SUB  pos, mo, tmp
	SUB  tmp, histEnd, src
	WORD $0x252a1fe1 // whilelo p1.b, xzr, x10 (ml)
	CMP  tmp, ml
	BLS  copy                  // all of it: ml <= tmp < mo
	SUB  tmp, ml, ml
historyLoop:
	WORD $0x252f1fe1 // whilelo p1.b, xzr, x15 (tmp)
	WORD $0xa400a5a1 // ld1b {z1.b}, p1/z, [x13] (src)
	WORD $0xe400e581 // st1b {z1.b}, p1, [x12] (dst)
	ADD  vl, src, src
	ADD  vl, dst, dst
	SUBS vl, tmp, tmp
	BHI  historyLoop
	ADD  tmp, dst, dst
	MOVD base, src
	WORD $0x252a1fe1 // whilelo p1.b, xzr, x10 (ml)
	B    copy

tooFar:
	MOVD dst, out
	MOVD ZR, tmp
	B    finish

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
