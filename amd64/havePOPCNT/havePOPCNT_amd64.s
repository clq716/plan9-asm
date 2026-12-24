// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build amd64,!appengine,!gccgo

#include "textflag.h"

// func havePOPCNT() bool
TEXT ·havePOPCNT(SB),4,$0
	MOVQ	$1, AX
	CPUID
	SHRQ	$23, CX
	ANDQ	$1, CX
	MOVB	CX, ret+0(FP)
	RET
