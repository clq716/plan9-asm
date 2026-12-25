// Copyright (c) 2025 Minio Inc. All rights reserved.
// Use of this source code is governed by a license that can be
// found in the LICENSE file.

// Changed for this port (Kunpeng 920B): the fold constants and the final reduction
// are MinIO's; the loop folds with two EOR instead of EOR3 (on the 920B EOR3 competes
// with PMULL for the same pipe, EOR runs on any of four), and the eight lanes are
// combined in a tree instead of a chain.

//go:build !noasm && !appengine && !gccgo

#include "textflag.h"

// func updateAsm(crc uint64, p []byte) (checksum uint64)
TEXT ·updateAsm(SB), NOSPLIT, $0-40
	MOVD crc+0(FP), R0
	MOVD p_base+8(FP), R1
	MOVD p_len+16(FP), R2
	MOVD $crcConst<>(SB), R3
	MVN  R0, R0
	LSR  $7, R2, R2
	CBZ  R2, skip128

	FLDPQ (R1), (F0, F1)
	FLDPQ 32(R1), (F2, F3)
	FLDPQ 64(R1), (F4, F5)
	FLDPQ 96(R1), (F6, F7)
	FMOVD R0, F8
	VEOR  V8.B16, V0.B16, V0.B16
	SUBS  $1, R2, R2
	BEQ   tail128
	ADD   $0x70, R3, R4
	VLD1  (R4), [V8.D2]               // K_1087, K_1023

loop128:
	ADD   $128, R1
	FLDPQ 0(R1), (F16, F17)
	VPMULL V0.D1, V8.D1, V24.Q1
	VPMULL2 V0.D2, V8.D2, V0.Q1
	VEOR V16.B16, V24.B16, V24.B16
	VEOR V24.B16, V0.B16, V0.B16
	VPMULL V1.D1, V8.D1, V25.Q1
	VPMULL2 V1.D2, V8.D2, V1.Q1
	VEOR V17.B16, V25.B16, V25.B16
	VEOR V25.B16, V1.B16, V1.B16
	FLDPQ 32(R1), (F18, F19)
	VPMULL V2.D1, V8.D1, V26.Q1
	VPMULL2 V2.D2, V8.D2, V2.Q1
	VEOR V18.B16, V26.B16, V26.B16
	VEOR V26.B16, V2.B16, V2.B16
	VPMULL V3.D1, V8.D1, V27.Q1
	VPMULL2 V3.D2, V8.D2, V3.Q1
	VEOR V19.B16, V27.B16, V27.B16
	VEOR V27.B16, V3.B16, V3.B16
	FLDPQ 64(R1), (F20, F21)
	VPMULL V4.D1, V8.D1, V28.Q1
	VPMULL2 V4.D2, V8.D2, V4.Q1
	VEOR V20.B16, V28.B16, V28.B16
	VEOR V28.B16, V4.B16, V4.B16
	VPMULL V5.D1, V8.D1, V29.Q1
	VPMULL2 V5.D2, V8.D2, V5.Q1
	VEOR V21.B16, V29.B16, V29.B16
	VEOR V29.B16, V5.B16, V5.B16
	FLDPQ 96(R1), (F22, F23)
	VPMULL V6.D1, V8.D1, V30.Q1
	VPMULL2 V6.D2, V8.D2, V6.Q1
	VEOR V22.B16, V30.B16, V30.B16
	VEOR V30.B16, V6.B16, V6.B16
	VPMULL V7.D1, V8.D1, V31.Q1
	VPMULL2 V7.D2, V8.D2, V7.Q1
	VEOR V23.B16, V31.B16, V31.B16
	VEOR V31.B16, V7.B16, V7.B16
	SUBS  $1, R2, R2
	BNE   loop128

tail128:
	// lane i (i < 7) folded by x^(1023-128i) and x^(959-128i), all at once
	VLD1.P 64(R3), [V16.D2, V17.D2, V18.D2, V19.D2]
	VLD1   (R3), [V20.D2, V21.D2, V22.D2]
	SUB    $64, R3
	VPMULL V0.D1, V16.D1, V24.Q1
	VPMULL2 V0.D2, V16.D2, V0.Q1
	VPMULL V1.D1, V17.D1, V25.Q1
	VPMULL2 V1.D2, V17.D2, V1.Q1
	VPMULL V2.D1, V18.D1, V26.Q1
	VPMULL2 V2.D2, V18.D2, V2.Q1
	VPMULL V3.D1, V19.D1, V27.Q1
	VPMULL2 V3.D2, V19.D2, V3.Q1
	VPMULL V4.D1, V20.D1, V28.Q1
	VPMULL2 V4.D2, V20.D2, V4.Q1
	VPMULL V5.D1, V21.D1, V29.Q1
	VPMULL2 V5.D2, V21.D2, V5.Q1
	VPMULL V6.D1, V22.D1, V30.Q1
	VPMULL2 V6.D2, V22.D2, V6.Q1
	VEOR V24.B16, V0.B16, V0.B16
	VEOR V25.B16, V1.B16, V1.B16
	VEOR V26.B16, V2.B16, V2.B16
	VEOR V27.B16, V3.B16, V3.B16
	VEOR V28.B16, V4.B16, V4.B16
	VEOR V29.B16, V5.B16, V5.B16
	VEOR V30.B16, V6.B16, V6.B16
	VEOR V1.B16, V0.B16, V0.B16
	VEOR V3.B16, V2.B16, V2.B16
	VEOR V5.B16, V4.B16, V4.B16
	VEOR V7.B16, V6.B16, V6.B16
	VEOR V2.B16, V0.B16, V0.B16
	VEOR V6.B16, V4.B16, V4.B16
	VEOR V4.B16, V0.B16, V6.B16

	// 128 -> 64 bits and the Barrett reduction, as in MinIO's code
	FMOVD  104(R3), F5               // K_127
	FMOVD  128(R3), F4               // MU
	FMOVD  136(R3), F7               // POLY
	VPMULL V6.D1, V5.D1, V5.Q1
	VDUP   V6.D[1], V6.D2
	VEOR   V5.B8, V6.B8, V6.B8
	VPMULL V4.D1, V6.D1, V6.Q1
	FMOVD  F6, R4
	VPMULL V7.D1, V6.D1, V6.Q1
	VEOR   V6.B16, V5.B16, V6.B16
	VMOV   V6.D[1], R5
	EOR    R4, R5, R0

skip128:
	MVN  R0, R0
	MOVD R0, checksum+32(FP)
	RET

DATA crcConst<>+0x000(SB)/8, $0xd083dd594d96319d // K_959
DATA crcConst<>+0x008(SB)/8, $0x946588403d4adcbc // K_895
DATA crcConst<>+0x010(SB)/8, $0x3c255f5ebc414423 // K_831
DATA crcConst<>+0x018(SB)/8, $0x34f5a24e22d66e90 // K_767
DATA crcConst<>+0x020(SB)/8, $0x7b0ab10dd0f809fe // K_703
DATA crcConst<>+0x028(SB)/8, $0x03363823e6e791e5 // K_639
DATA crcConst<>+0x030(SB)/8, $0x0c32cdb31e18a84a // K_575
DATA crcConst<>+0x038(SB)/8, $0x62242240ace5045a // K_511
DATA crcConst<>+0x040(SB)/8, $0xbdd7ac0ee1a4a0f0 // K_447
DATA crcConst<>+0x048(SB)/8, $0xa3ffdc1fe8e82a8b // K_383
DATA crcConst<>+0x050(SB)/8, $0xb0bc2e589204f500 // K_319
DATA crcConst<>+0x058(SB)/8, $0xe1e0bb9d45d7a44c // K_255
DATA crcConst<>+0x060(SB)/8, $0xeadc41fd2ba3d420 // K_191
DATA crcConst<>+0x068(SB)/8, $0x21e9761e252621ac // K_127
DATA crcConst<>+0x070(SB)/8, $0xa1ca681e733f9c40 // K_1087
DATA crcConst<>+0x078(SB)/8, $0x5f852fb61e8d92dc // K_1023
DATA crcConst<>+0x080(SB)/8, $0x27ecfa329aef9f77 // MU
DATA crcConst<>+0x088(SB)/8, $0x34d926535897936b // POLY
GLOBL crcConst<>(SB), (NOPTR+RODATA), $144
