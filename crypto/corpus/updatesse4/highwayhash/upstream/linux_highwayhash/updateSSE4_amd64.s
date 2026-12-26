// Copyright (c) 2017 Minio Inc. All rights reserved.
// Use of this source code is governed by a license that can be
// found in the LICENSE file.

// +build amd64 !gccgo !appengine !nacl

#include "textflag.h"

DATA ·asmZipperMerge<>+0x00(SB)/8, $0xf010e05020c03
DATA ·asmZipperMerge<>+0x08(SB)/8, $0x70806090d0a040b
GLOBL ·asmZipperMerge<>(SB), (NOPTR+RODATA), $16

#define v00 X0
#define v01 X1
#define v10 X2
#define v11 X3
#define m00 X4
#define m01 X5
#define m10 X6
#define m11 X7

#define t0 X8
#define t1 X9
#define t2 X10

#define UPDATE(msg0, msg1) \
	PADDQ   msg0, v10 \
	PADDQ   m00, v10  \
	PADDQ   msg1, v11 \
	PADDQ   m01, v11  \
	                  \
	MOVO    v00, t0   \
	MOVO    v01, t1   \
	PSRLQ   $32, t0   \
	PSRLQ   $32, t1   \
	PMULULQ v10, t0   \
	PMULULQ v11, t1   \
	PXOR    t0, m00   \
	PXOR    t1, m01   \
	                  \
	PADDQ   m10, v00  \
	PADDQ   m11, v01  \
	                  \
	MOVO    v10, t0   \
	MOVO    v11, t1   \
	PSRLQ   $32, t0   \
	PSRLQ   $32, t1   \
	PMULULQ v00, t0   \
	PMULULQ v01, t1   \
	PXOR    t0, m10   \
	PXOR    t1, m11   \
	                  \
	MOVO    v10, t0   \
	PSHUFB  t2, t0    \
	MOVO    v11, t1   \
	PSHUFB  t2, t1    \
	PADDQ   t0, v00   \
	PADDQ   t1, v01   \
	                  \
	MOVO    v00, t0   \
	PSHUFB  t2, t0    \
	MOVO    v01, t1   \
	PSHUFB  t2, t1    \
	PADDQ   t0, v10   \
	PADDQ   t1, v11

// func updateSSE4(state *[16]uint64, msg []byte)
TEXT ·updateSSE4(SB), NOSPLIT, $0-32
	MOVQ state+0(FP), AX
	MOVQ msg_base+8(FP), BX
	MOVQ msg_len+16(FP), CX

	CMPQ CX, $32
	JB   DONE

	MOVOU 0(AX), v00
	MOVOU 16(AX), v01
	MOVOU 32(AX), v10
	MOVOU 48(AX), v11
	MOVOU 64(AX), m00
	MOVOU 80(AX), m01
	MOVOU 96(AX), m10
	MOVOU 112(AX), m11

	MOVOU ·asmZipperMerge<>(SB), t2

LOOP:
	MOVOU 0(BX), t0
	MOVOU 16(BX), t1

	UPDATE(t0, t1)

	ADDQ $32, BX
	SUBQ $32, CX
	JA   LOOP

	MOVOU v00, 0(AX)
	MOVOU v01, 16(AX)
	MOVOU v10, 32(AX)
	MOVOU v11, 48(AX)
	MOVOU m00, 64(AX)
	MOVOU m01, 80(AX)
	MOVOU m10, 96(AX)
	MOVOU m11, 112(AX)

DONE:
	RET
