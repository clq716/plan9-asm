// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

TEXT ·polyInfinityNormSignedAVX2(SB), NOSPLIT, $0-12
	MOVQ a+0(FP), AX
	MOVL $32, CX

	VPXOR Y7, Y7, Y7

polyInfinityNormSignedLoop:
	VMOVDQU (AX), Y0
	VPABSD Y0, Y1
	VPMAXSD Y1, Y7, Y7

	ADDQ $32, AX
	DECQ CX
	JNZ polyInfinityNormSignedLoop

	VEXTRACTI128 $1, Y7, X0
	VPMAXSD X0, X7, X7
	VPSHUFD $0x4E, X7, X0
	VPMAXSD X0, X7, X7
	VPSHUFD $0xB1, X7, X0
	VPMAXSD X0, X7, X7
	VMOVD X7, AX        // 32-bit lane; store width must match the uint32 result
	MOVL AX, ret+8(FP)

	VZEROUPPER
	RET
