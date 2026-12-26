// Origin: golang/go, src/crypto/sha1/sha1block_arm64.s (BSD-3-Clause).

// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Adapted from crypto/sha1/sha1block_arm64.s of Go 1.26: the
// constants are local to this file, the length is truncated to whole blocks,
// an empty message returns at once, memory is accessed in register pairs and
// there are fewer moves between vector registers.

#include "textflag.h"

DATA k160<>+0(SB)/8, $0x5a8279995a827999
DATA k160<>+8(SB)/8, $0x5a8279995a827999
DATA k160<>+16(SB)/8, $0x6ed9eba16ed9eba1
DATA k160<>+24(SB)/8, $0x6ed9eba16ed9eba1
DATA k160<>+32(SB)/8, $0x8f1bbcdc8f1bbcdc
DATA k160<>+40(SB)/8, $0x8f1bbcdc8f1bbcdc
DATA k160<>+48(SB)/8, $0xca62c1d6ca62c1d6
DATA k160<>+56(SB)/8, $0xca62c1d6ca62c1d6
GLOBL k160<>(SB), RODATA|NOPTR, $64

#define ROUND4(op, k, w, e, next) \
	VADD	k.S4, w.S4, V16.S4 \
	SHA1H	V2, next \
	op	V16.S4, e, V2

#define SCHEDULE(w0, w1, w2, w3) \
	SHA1SU0	w2.S4, w1.S4, w0.S4 \
	SHA1SU1	w3.S4, w0.S4

// func block(dig *digest, p []byte)
TEXT ·block(SB), NOSPLIT, $0-32
	MOVD	p_len+16(FP), R3
	ANDS	$~63, R3, R3                    // whole blocks only
	BEQ	done
	MOVD	dig+0(FP), R0
	MOVD	p_base+8(FP), R1
	MOVD	$k160<>(SB), R2
	FMOVQ	(R0), F2                        // abcd
	FMOVS	16(R0), F1                      // e
	FLDPQ	(R2), (F21, F22)                // one round constant per register
	FLDPQ	32(R2), (F23, F24)

	PCALIGN	$32
loop:
	FLDPQ	(R1), (F4, F5)
	FLDPQ	32(R1), (F6, F7)
	ADD	$64, R1, R1
	SUBS	$64, R3, R3
	VMOV	V2.B16, V0.B16                  // state before this block
	VMOV	V1.B16, V20.B16
	VREV32	V4.B16, V4.B16                  // big-endian words
	VREV32	V5.B16, V5.B16
	VREV32	V6.B16, V6.B16
	VREV32	V7.B16, V7.B16

	ROUND4(SHA1C, V21, V4, V1, V3)
	SCHEDULE(V4, V5, V6, V7)
	ROUND4(SHA1C, V21, V5, V3, V1)
	SCHEDULE(V5, V6, V7, V4)
	ROUND4(SHA1C, V21, V6, V1, V3)
	SCHEDULE(V6, V7, V4, V5)
	ROUND4(SHA1C, V21, V7, V3, V1)
	SCHEDULE(V7, V4, V5, V6)
	ROUND4(SHA1C, V21, V4, V1, V3)
	SCHEDULE(V4, V5, V6, V7)
	ROUND4(SHA1P, V22, V5, V3, V1)
	SCHEDULE(V5, V6, V7, V4)
	ROUND4(SHA1P, V22, V6, V1, V3)
	SCHEDULE(V6, V7, V4, V5)
	ROUND4(SHA1P, V22, V7, V3, V1)
	SCHEDULE(V7, V4, V5, V6)
	ROUND4(SHA1P, V22, V4, V1, V3)
	SCHEDULE(V4, V5, V6, V7)
	ROUND4(SHA1P, V22, V5, V3, V1)
	SCHEDULE(V5, V6, V7, V4)
	ROUND4(SHA1M, V23, V6, V1, V3)
	SCHEDULE(V6, V7, V4, V5)
	ROUND4(SHA1M, V23, V7, V3, V1)
	SCHEDULE(V7, V4, V5, V6)
	ROUND4(SHA1M, V23, V4, V1, V3)
	SCHEDULE(V4, V5, V6, V7)
	ROUND4(SHA1M, V23, V5, V3, V1)
	SCHEDULE(V5, V6, V7, V4)
	ROUND4(SHA1M, V23, V6, V1, V3)
	SCHEDULE(V6, V7, V4, V5)
	ROUND4(SHA1P, V24, V7, V3, V1)
	SCHEDULE(V7, V4, V5, V6)
	ROUND4(SHA1P, V24, V4, V1, V3)
	ROUND4(SHA1P, V24, V5, V3, V1)
	ROUND4(SHA1P, V24, V6, V1, V3)
	ROUND4(SHA1P, V24, V7, V3, V1)

	VADD	V0.S4, V2.S4, V2.S4
	VADD	V20.S4, V1.S4, V1.S4
	BNE	loop

	FMOVQ	F2, (R0)
	FMOVS	F1, 16(R0)
done:
	RET
