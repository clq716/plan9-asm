// Origin: golang/go, src/crypto/md5/md5block_arm64.s (BSD-3-Clause).

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Adapted from crypto/md5/md5block_arm64.s of Go 1.26. The digest is one dependency
// chain through b, so everything that does not depend on b is added to a first. In
// rounds 17-32 the two halves of the selection are added one after the other instead
// of being merged, which makes the chain one operation shorter.

#include "textflag.h"

// The chain from b to the new a is AND, EOR, ADD, ROR, ADD.
#define ROUND1(a, b, c, d, w, k, right) \
	MOVWU	w(R1), R8 \
	MOVD	$k, R9 \
	EORW	c, d, R10 \
	ADDW	R8, R9, R9 \
	ANDW	b, R10, R10 \
	ADDW	R9, a, a \
	EORW	d, R10, R10 \
	ADDW	R10, a, a \
	RORW	$right, a, a \
	ADDW	b, a, a

// AND, ADD, ROR, ADD; (b&d) and (c&^d) have no common bit.
#define ROUND2(a, b, c, d, w, k, right) \
	MOVWU	w(R1), R8 \
	MOVD	$k, R9 \
	BICW	d, c, R10 \
	ADDW	R8, R9, R9 \
	ADDW	R10, a, a \
	ANDW	b, d, R11 \
	ADDW	R9, a, a \
	ADDW	R11, a, a \
	RORW	$right, a, a \
	ADDW	b, a, a

// EOR, ADD, ROR, ADD
#define ROUND3(a, b, c, d, w, k, right) \
	MOVWU	w(R1), R8 \
	MOVD	$k, R9 \
	EORW	c, d, R10 \
	ADDW	R8, R9, R9 \
	EORW	b, R10, R10 \
	ADDW	R9, a, a \
	ADDW	R10, a, a \
	RORW	$right, a, a \
	ADDW	b, a, a

// ORN, EOR, ADD, ROR, ADD
#define ROUND4(a, b, c, d, w, k, right) \
	MOVWU	w(R1), R8 \
	MOVD	$k, R9 \
	ORNW	d, b, R10 \
	ADDW	R8, R9, R9 \
	EORW	c, R10, R10 \
	ADDW	R9, a, a \
	ADDW	R10, a, a \
	RORW	$right, a, a \
	ADDW	b, a, a

// func block(dig *digest, p []byte)
TEXT ·block(SB), NOSPLIT, $0-32
	MOVD	p_len+16(FP), R2
	ANDS	$~63, R2, R2                    // whole blocks only
	BEQ	done
	MOVD	dig+0(FP), R0
	MOVD	p_base+8(FP), R1
	LDPW	(R0), (R4, R5)
	LDPW	8(R0), (R6, R7)

	PCALIGN	$32
loop:
	MOVW	R4, R12                         // state before this block
	MOVW	R5, R13
	MOVW	R6, R14
	MOVW	R7, R15

	ROUND1(R4, R5, R6, R7, 0, 0xd76aa478, 25)
	ROUND1(R7, R4, R5, R6, 4, 0xe8c7b756, 20)
	ROUND1(R6, R7, R4, R5, 8, 0x242070db, 15)
	ROUND1(R5, R6, R7, R4, 12, 0xc1bdceee, 10)
	ROUND1(R4, R5, R6, R7, 16, 0xf57c0faf, 25)
	ROUND1(R7, R4, R5, R6, 20, 0x4787c62a, 20)
	ROUND1(R6, R7, R4, R5, 24, 0xa8304613, 15)
	ROUND1(R5, R6, R7, R4, 28, 0xfd469501, 10)
	ROUND1(R4, R5, R6, R7, 32, 0x698098d8, 25)
	ROUND1(R7, R4, R5, R6, 36, 0x8b44f7af, 20)
	ROUND1(R6, R7, R4, R5, 40, 0xffff5bb1, 15)
	ROUND1(R5, R6, R7, R4, 44, 0x895cd7be, 10)
	ROUND1(R4, R5, R6, R7, 48, 0x6b901122, 25)
	ROUND1(R7, R4, R5, R6, 52, 0xfd987193, 20)
	ROUND1(R6, R7, R4, R5, 56, 0xa679438e, 15)
	ROUND1(R5, R6, R7, R4, 60, 0x49b40821, 10)

	ROUND2(R4, R5, R6, R7, 4, 0xf61e2562, 27)
	ROUND2(R7, R4, R5, R6, 24, 0xc040b340, 23)
	ROUND2(R6, R7, R4, R5, 44, 0x265e5a51, 18)
	ROUND2(R5, R6, R7, R4, 0, 0xe9b6c7aa, 12)
	ROUND2(R4, R5, R6, R7, 20, 0xd62f105d, 27)
	ROUND2(R7, R4, R5, R6, 40, 0x02441453, 23)
	ROUND2(R6, R7, R4, R5, 60, 0xd8a1e681, 18)
	ROUND2(R5, R6, R7, R4, 16, 0xe7d3fbc8, 12)
	ROUND2(R4, R5, R6, R7, 36, 0x21e1cde6, 27)
	ROUND2(R7, R4, R5, R6, 56, 0xc33707d6, 23)
	ROUND2(R6, R7, R4, R5, 12, 0xf4d50d87, 18)
	ROUND2(R5, R6, R7, R4, 32, 0x455a14ed, 12)
	ROUND2(R4, R5, R6, R7, 52, 0xa9e3e905, 27)
	ROUND2(R7, R4, R5, R6, 8, 0xfcefa3f8, 23)
	ROUND2(R6, R7, R4, R5, 28, 0x676f02d9, 18)
	ROUND2(R5, R6, R7, R4, 48, 0x8d2a4c8a, 12)

	ROUND3(R4, R5, R6, R7, 20, 0xfffa3942, 28)
	ROUND3(R7, R4, R5, R6, 32, 0x8771f681, 21)
	ROUND3(R6, R7, R4, R5, 44, 0x6d9d6122, 16)
	ROUND3(R5, R6, R7, R4, 56, 0xfde5380c, 9)
	ROUND3(R4, R5, R6, R7, 4, 0xa4beea44, 28)
	ROUND3(R7, R4, R5, R6, 16, 0x4bdecfa9, 21)
	ROUND3(R6, R7, R4, R5, 28, 0xf6bb4b60, 16)
	ROUND3(R5, R6, R7, R4, 40, 0xbebfbc70, 9)
	ROUND3(R4, R5, R6, R7, 52, 0x289b7ec6, 28)
	ROUND3(R7, R4, R5, R6, 0, 0xeaa127fa, 21)
	ROUND3(R6, R7, R4, R5, 12, 0xd4ef3085, 16)
	ROUND3(R5, R6, R7, R4, 24, 0x04881d05, 9)
	ROUND3(R4, R5, R6, R7, 36, 0xd9d4d039, 28)
	ROUND3(R7, R4, R5, R6, 48, 0xe6db99e5, 21)
	ROUND3(R6, R7, R4, R5, 60, 0x1fa27cf8, 16)
	ROUND3(R5, R6, R7, R4, 8, 0xc4ac5665, 9)

	ROUND4(R4, R5, R6, R7, 0, 0xf4292244, 26)
	ROUND4(R7, R4, R5, R6, 28, 0x432aff97, 22)
	ROUND4(R6, R7, R4, R5, 56, 0xab9423a7, 17)
	ROUND4(R5, R6, R7, R4, 20, 0xfc93a039, 11)
	ROUND4(R4, R5, R6, R7, 48, 0x655b59c3, 26)
	ROUND4(R7, R4, R5, R6, 12, 0x8f0ccc92, 22)
	ROUND4(R6, R7, R4, R5, 40, 0xffeff47d, 17)
	ROUND4(R5, R6, R7, R4, 4, 0x85845dd1, 11)
	ROUND4(R4, R5, R6, R7, 32, 0x6fa87e4f, 26)
	ROUND4(R7, R4, R5, R6, 60, 0xfe2ce6e0, 22)
	ROUND4(R6, R7, R4, R5, 24, 0xa3014314, 17)
	ROUND4(R5, R6, R7, R4, 52, 0x4e0811a1, 11)
	ROUND4(R4, R5, R6, R7, 16, 0xf7537e82, 26)
	ROUND4(R7, R4, R5, R6, 44, 0xbd3af235, 22)
	ROUND4(R6, R7, R4, R5, 8, 0x2ad7d2bb, 17)
	ROUND4(R5, R6, R7, R4, 36, 0xeb86d391, 11)

	ADDW	R12, R4, R4
	ADDW	R13, R5, R5
	ADDW	R14, R6, R6
	ADDW	R15, R7, R7
	ADD	$64, R1, R1
	SUBS	$64, R2, R2
	BNE	loop

	STPW	(R4, R5), (R0)
	STPW	(R6, R7), 8(R0)
done:
	RET
