// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.


#include "include/4b3c812cf116780f_go_tls.h"
#include "funcdata.h"
#include "textflag.h"

// uint Objscmp(Resobjs_t *a, Resobjs_t *b)
TEXT ·Objscmp(SB), NOSPLIT, $0-0x18
	XORL	R8, R8
	XORL	AX, AX
	XORL	DX, DX
	MOVQ	src+0(FP), SI
	MOVQ	dst+8(FP), DI
loop:
	MOVOU	(DI), X0
	MOVOU	(SI), X1
	PCMPGTL	X0, X1
	PMOVMSKB X1, AX
	TESTL	AX, AX
	JNZ	fail
cont:
	ADDQ	$16, SI
	ADDQ	$16, DI
	INCL	R8
	CMPL	R8, $6
	JEQ	done
	JMP	loop
fail:
	// convert to bitmask
	PEXTRD	$0, X1, R9
	ANDL	$1, R9

	PEXTRD	$1, X1, BX
	ANDL	$2, BX
	ORQ	BX, R9

	PEXTRD	$2, X1, BX
	ANDL	$4, BX
	ORQ	BX, R9

	PEXTRD	$3, X1, BX
	ANDL	$8, BX
	ORQ	BX, R9

	LEAQ	0(R8*4), CX
	SHLQ	CX, R9
	ORQ	R9, DX
	JMP	cont
done:
	MOVQ	DX, ret+0x10(FP)
	RET
