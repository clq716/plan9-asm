// Origin: minio/crc64nvme, crc64_arm64.s (Apache-2.0).

// Copyright (c) 2025 Minio Inc. All rights reserved.
// Use of this source code is governed by a license that can be
// found in the LICENSE file.

// Adapted from updateAsm in github.com/minio/crc64nvme (Apache-2.0).

#include "textflag.h"

// Each pair (k1, k2) folds a 128-bit lane over a distance of d bits: the low
// half is multiplied by k1 = x^(d+63) and the high half by k2 = x^(d-1), both
// modulo the reflected polynomial.
DATA folds<>+0x00(SB)/8, $0xa1ca681e733f9c40 // 1024 bits
DATA folds<>+0x08(SB)/8, $0x5f852fb61e8d92dc
DATA folds<>+0x10(SB)/8, $0xd083dd594d96319d // 896
DATA folds<>+0x18(SB)/8, $0x946588403d4adcbc
DATA folds<>+0x20(SB)/8, $0x3c255f5ebc414423 // 768
DATA folds<>+0x28(SB)/8, $0x34f5a24e22d66e90
DATA folds<>+0x30(SB)/8, $0x7b0ab10dd0f809fe // 640
DATA folds<>+0x38(SB)/8, $0x03363823e6e791e5
DATA folds<>+0x40(SB)/8, $0x0c32cdb31e18a84a // 512
DATA folds<>+0x48(SB)/8, $0x62242240ace5045a
DATA folds<>+0x50(SB)/8, $0xbdd7ac0ee1a4a0f0 // 384
DATA folds<>+0x58(SB)/8, $0xa3ffdc1fe8e82a8b
DATA folds<>+0x60(SB)/8, $0xb0bc2e589204f500 // 256
DATA folds<>+0x68(SB)/8, $0xe1e0bb9d45d7a44c
DATA folds<>+0x70(SB)/8, $0xeadc41fd2ba3d420 // 128
DATA folds<>+0x78(SB)/8, $0x21e9761e252621ac
DATA folds<>+0x80(SB)/8, $0x27ecfa329aef9f77 // Barrett quotient
DATA folds<>+0x88(SB)/8, $0x34d926535897936b // polynomial
GLOBL folds<>(SB), (NOPTR+RODATA), $144

// LANE folds the lane x over 1024 bits onto the new data d. Two EOR instead of
// one EOR3, because EOR3 and PMULL share one pipeline.
#define LANE(x, d, t) \
	VPMULL  x.D1, V16.D1, t.Q1   \
	VPMULL2 x.D2, V16.D2, x.Q1   \
	VEOR    d.B16, t.B16, t.B16  \
	VEOR    t.B16, x.B16, x.B16

#define TAIL(x, k, t) \
	VPMULL  x.D1, k.D1, t.Q1 \
	VPMULL2 x.D2, k.D2, x.Q1 \
	VEOR    t.B16, x.B16, x.B16

// func updateAsm512(crc uint64, p []byte) (checksum uint64)
TEXT ·updateAsm512(SB), NOSPLIT, $0-40
	MOVD crc+0(FP), R0
	MOVD p_base+8(FP), R1
	MOVD p_len+16(FP), R2
	SUBS $128, R2, R2
	BLT  short
	MOVD $folds<>(SB), R3
	MVN  R0, R0

	FLDPQ (R1), (F0, F1)
	FLDPQ 32(R1), (F2, F3)
	FLDPQ 64(R1), (F4, F5)
	FLDPQ 96(R1), (F6, F7)
	FLDPQ (R3), (F16, F17)
	FMOVD R0, F20
	VEOR  V20.B16, V0.B16, V0.B16
	SUBS  $128, R2, R2
	BLT   tail

	PCALIGN $32
loop:
	ADD   $128, R1, R1
	FLDPQ (R1), (F24, F25)
	LANE(V0, V24, V20)
	LANE(V1, V25, V21)
	FLDPQ 32(R1), (F26, F27)
	LANE(V2, V26, V22)
	LANE(V3, V27, V23)
	FLDPQ 64(R1), (F24, F25)
	LANE(V4, V24, V20)
	LANE(V5, V25, V21)
	FLDPQ 96(R1), (F26, F27)
	LANE(V6, V26, V22)
	LANE(V7, V27, V23)
	SUBS  $128, R2, R2
	BGE   loop

tail:
	// Fold lanes 0-6 onto lane 7.
	FLDPQ   32(R3), (F18, F19)
	FLDPQ   64(R3), (F20, F21)
	FLDPQ   96(R3), (F22, F23)
	TAIL(V0, V17, V24)
	TAIL(V1, V18, V25)
	TAIL(V2, V19, V26)
	TAIL(V3, V20, V27)
	TAIL(V4, V21, V28)
	TAIL(V5, V22, V29)
	TAIL(V6, V23, V30)
	VEOR    V1.B16, V0.B16, V0.B16
	VEOR    V3.B16, V2.B16, V2.B16
	VEOR    V5.B16, V4.B16, V4.B16
	VEOR    V7.B16, V6.B16, V6.B16
	VEOR    V2.B16, V0.B16, V0.B16
	VEOR    V6.B16, V4.B16, V4.B16
	VEOR    V4.B16, V0.B16, V0.B16

	// 128 bits to 64: fold the low half onto the high half, then divide by the
	// polynomial with a Barrett reduction.
	FLDPQ  112(R3), (F16, F17)
	VDUP   V16.D[1], V16.D2
	VDUP   V17.D[1], V18.D2
	VDUP   V0.D[1], V1.D2
	VPMULL V0.D1, V16.D1, V2.Q1
	VEOR   V2.B8, V1.B8, V1.B8
	VPMULL V1.D1, V17.D1, V3.Q1 // quotient in the low half
	VPMULL V3.D1, V18.D1, V4.Q1
	VEOR   V2.B16, V4.B16, V4.B16
	FMOVD  F3, R4
	VMOV   V4.D[1], R5
	EOR    R4, R5, R0
	MVN    R0, R0

short:
	MOVD R0, checksum+32(FP)
	RET
