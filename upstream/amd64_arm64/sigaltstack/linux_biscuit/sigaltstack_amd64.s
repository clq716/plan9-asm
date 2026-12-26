// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for AMD64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_sigaltstack 	131

TEXT runtime·sigaltstack(SB),NOSPLIT,$-8
	MOVQ	runtime·hackmode(SB), DI
	TESTQ	DI, DI
	JZ	sas_skip
	JMP	·hack_sigaltstack(SB)
	INT	$3
sas_skip:
	MOVQ	new+0(FP), DI
	MOVQ	old+8(FP), SI
	MOVQ	$SYS_sigaltstack, AX
	SYSCALL
	CMPQ	AX, $0xfffffffffffff001
	JLS	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET
