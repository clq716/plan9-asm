// Origin: golang/go, src/crypto/internal/fips140/sha256/sha256block_arm64.s (BSD-3-Clause).

// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Adapted from crypto/internal/fips140/sha256/sha256block_arm64.s of Go 1.26: the
// constants are local to this file, the length is truncated to whole blocks,
// an empty message returns at once, memory is accessed in register pairs and
// there are fewer moves between vector registers.

#include "textflag.h"

DATA k256<>+0(SB)/8, $0x71374491428a2f98
DATA k256<>+8(SB)/8, $0xe9b5dba5b5c0fbcf
DATA k256<>+16(SB)/8, $0x59f111f13956c25b
DATA k256<>+24(SB)/8, $0xab1c5ed5923f82a4
DATA k256<>+32(SB)/8, $0x12835b01d807aa98
DATA k256<>+40(SB)/8, $0x550c7dc3243185be
DATA k256<>+48(SB)/8, $0x80deb1fe72be5d74
DATA k256<>+56(SB)/8, $0xc19bf1749bdc06a7
DATA k256<>+64(SB)/8, $0xefbe4786e49b69c1
DATA k256<>+72(SB)/8, $0x240ca1cc0fc19dc6
DATA k256<>+80(SB)/8, $0x4a7484aa2de92c6f
DATA k256<>+88(SB)/8, $0x76f988da5cb0a9dc
DATA k256<>+96(SB)/8, $0xa831c66d983e5152
DATA k256<>+104(SB)/8, $0xbf597fc7b00327c8
DATA k256<>+112(SB)/8, $0xd5a79147c6e00bf3
DATA k256<>+120(SB)/8, $0x1429296706ca6351
DATA k256<>+128(SB)/8, $0x2e1b213827b70a85
DATA k256<>+136(SB)/8, $0x53380d134d2c6dfc
DATA k256<>+144(SB)/8, $0x766a0abb650a7354
DATA k256<>+152(SB)/8, $0x92722c8581c2c92e
DATA k256<>+160(SB)/8, $0xa81a664ba2bfe8a1
DATA k256<>+168(SB)/8, $0xc76c51a3c24b8b70
DATA k256<>+176(SB)/8, $0xd6990624d192e819
DATA k256<>+184(SB)/8, $0x106aa070f40e3585
DATA k256<>+192(SB)/8, $0x1e376c0819a4c116
DATA k256<>+200(SB)/8, $0x34b0bcb52748774c
DATA k256<>+208(SB)/8, $0x4ed8aa4a391c0cb3
DATA k256<>+216(SB)/8, $0x682e6ff35b9cca4f
DATA k256<>+224(SB)/8, $0x78a5636f748f82ee
DATA k256<>+232(SB)/8, $0x8cc7020884c87814
DATA k256<>+240(SB)/8, $0xa4506ceb90befffa
DATA k256<>+248(SB)/8, $0xc67178f2bef9a3f7
GLOBL k256<>(SB), RODATA|NOPTR, $256

#define ROUND4(k, w) \
	VADD	k.S4, w.S4, V9.S4 \
	VMOV	V2.B16, V8.B16 \
	SHA256H	V9.S4, V3, V2 \
	SHA256H2	V9.S4, V8, V3

#define SCHEDULE(w0, w1, w2, w3) \
	SHA256SU0	w1.S4, w0.S4 \
	SHA256SU1	w3.S4, w2.S4, w0.S4

// func block(dig *digest, p []byte)
TEXT ·block(SB), NOSPLIT, $0-32
	MOVD	p_len+16(FP), R3
	ANDS	$~63, R3, R3                    // whole blocks only
	BEQ	done
	MOVD	dig+0(FP), R0
	MOVD	p_base+8(FP), R1
	MOVD	$k256<>(SB), R2
	FLDPQ	(R0), (F2, F3)                  // abcd, efgh
	FLDPQ	(R2), (F16, F17)                // K0-K63 stay in V16-V31
	FLDPQ	32(R2), (F18, F19)
	FLDPQ	64(R2), (F20, F21)
	FLDPQ	96(R2), (F22, F23)
	FLDPQ	128(R2), (F24, F25)
	FLDPQ	160(R2), (F26, F27)
	FLDPQ	192(R2), (F28, F29)
	FLDPQ	224(R2), (F30, F31)

	PCALIGN	$32
loop:
	FLDPQ	(R1), (F4, F5)
	FLDPQ	32(R1), (F6, F7)
	ADD	$64, R1, R1
	SUBS	$64, R3, R3
	VMOV	V2.B16, V0.B16                  // state before this block
	VMOV	V3.B16, V1.B16
	VREV32	V4.B16, V4.B16                  // big-endian words
	VREV32	V5.B16, V5.B16
	VREV32	V6.B16, V6.B16
	VREV32	V7.B16, V7.B16

	ROUND4(V16, V4)
	SCHEDULE(V4, V5, V6, V7)
	ROUND4(V17, V5)
	SCHEDULE(V5, V6, V7, V4)
	ROUND4(V18, V6)
	SCHEDULE(V6, V7, V4, V5)
	ROUND4(V19, V7)
	SCHEDULE(V7, V4, V5, V6)
	ROUND4(V20, V4)
	SCHEDULE(V4, V5, V6, V7)
	ROUND4(V21, V5)
	SCHEDULE(V5, V6, V7, V4)
	ROUND4(V22, V6)
	SCHEDULE(V6, V7, V4, V5)
	ROUND4(V23, V7)
	SCHEDULE(V7, V4, V5, V6)
	ROUND4(V24, V4)
	SCHEDULE(V4, V5, V6, V7)
	ROUND4(V25, V5)
	SCHEDULE(V5, V6, V7, V4)
	ROUND4(V26, V6)
	SCHEDULE(V6, V7, V4, V5)
	ROUND4(V27, V7)
	SCHEDULE(V7, V4, V5, V6)
	ROUND4(V28, V4)
	ROUND4(V29, V5)
	ROUND4(V30, V6)
	ROUND4(V31, V7)

	VADD	V0.S4, V2.S4, V2.S4
	VADD	V1.S4, V3.S4, V3.S4
	BNE	loop

	FSTPQ	(F2, F3), (R0)
done:
	RET
