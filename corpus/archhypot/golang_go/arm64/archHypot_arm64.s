// Origin: golang/go, src/math/hypot_amd64.s (BSD-3-Clause).

// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Adapted from src/math/hypot_amd64.s.

#include "textflag.h"

// func archHypot(p, q float64) float64
TEXT ·archHypot(SB), NOSPLIT, $0-24
	FMOVD	p+0(FP), F0
	FMOVD	q+8(FP), F1
	FMOVD	$1.0, F4
	FABSD	F0, F0
	FABSD	F1, F1
	// hypot = max * sqrt(1 + (min/max)**2), every operation rounded
	FMAXD	F1, F0, F2
	FMIND	F1, F0, F3
	FDIVD	F2, F3, F3
	FMULD	F3, F3, F3
	FADDD	F4, F3, F3
	FSQRTD	F3, F3
	FMULD	F3, F2, F3
	FCMPD	F3, F3
	BVS	special // 0/0, Inf/Inf or a NaN argument
	FMOVD	F3, ret+16(FP)
	RET

special:
	MOVD	$0x7FF0000000000000, R0 // +Inf
	FMOVD	F0, R1
	FMOVD	F1, R2
	CMP	R0, R1
	BEQ	done
	CMP	R0, R2
	BEQ	done
	MOVD	$0x7FF8000000000001, R0 // NaN
	ORR	R1, R2, R1
	CMP	$0, R1
	CSEL	EQ, ZR, R0, R0 // both arguments are zero

done:
	MOVD	R0, ret+16(FP)
	RET
